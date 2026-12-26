// Comando leitura-benchmark valida o motor da Fluência Leitora com gravações
// marcadas por especialistas (docs/DIDAX-FL-VAL-001-protocolo-gravacoes.md).
// Não acessa o banco.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/stt"
	"github.com/tonnarruda/didax/backend/internal/app/readingbench"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const usage = `uso: leitura-benchmark <comando> [opções] <pasta do lote>

  preparar    -avaliadores ana,bia   cria as planilhas em branco (não sobrescreve)
  concordar                          mede a concordância entre os dois avaliadores
  consenso                           cria a marcação final com o que falta decidir
  transcrever -saida modelo.json     transcreve com o provedor da produção (STT_API_KEY, STT_BASE_URL, STT_MODEL)
  avaliar     -modelos a.json,b.json -saida relatorio.md
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	raters := fs.String("avaliadores", "", "dois nomes curtos, separados por vírgula")
	models := fs.String("modelos", "", "saídas dos modelos, separadas por vírgula")
	output := fs.String("saida", "", "arquivo de saída")
	external := fs.Bool("permitir-envio-externo", false, "confirma que há autorização (V01) para enviar as vozes a outro serviço")
	price := fs.Float64("usd-minuto", 0, "preço do provedor por minuto de áudio")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(usage)
	}
	d, err := readingbench.Load(fs.Arg(0))
	if err != nil {
		return err
	}
	switch args[0] {
	case "preparar":
		names := strings.Split(*raters, ",")
		if len(names) != 2 || names[0] == names[1] {
			return errors.New("informe dois avaliadores: -avaliadores ana,bia")
		}
		n, err := d.Prepare(names)
		fmt.Printf("%d planilhas criadas.\n", n)
		return err
	case "concordar", "consenso":
		a, b, err := d.TwoRaters()
		if err != nil {
			return err
		}
		ra, errA := d.Readings(a)
		rb, errB := d.Readings(b)
		if err := errors.Join(errA, errB); err != nil {
			return err
		}
		if args[0] == "concordar" {
			return write(*output, d.Compare(a, b, ra, rb).Markdown())
		}
		n, open, err := d.Consensus(a, b, ra, rb)
		if err != nil {
			return err
		}
		if n == 0 {
			fmt.Println("As planilhas finais já existiam e não foram alteradas.")
			return nil
		}
		fmt.Printf("Planilhas finais criadas: %d. Pontos para decidir: %d.\n", n, open)
		return nil
	case "transcrever":
		if *output == "" {
			return errors.New("informe -saida")
		}
		return transcribe(ctx, d, *output, *price, *external)
	case "avaliar":
		if *models == "" {
			return errors.New("informe -modelos")
		}
		truth, err := d.Readings(readingbench.FinalRater)
		if err != nil {
			return err
		}
		var runs []*readingbench.Run
		for _, p := range strings.Split(*models, ",") {
			r, err := readingbench.LoadRun(p)
			if err != nil {
				return err
			}
			runs = append(runs, r)
		}
		rep, err := d.Evaluate(truth, runs, literacy.DefaultConfidencePolicy)
		if err != nil {
			return err
		}
		return write(*output, rep.Markdown())
	}
	return errors.New(usage)
}

func write(path, text string) error {
	if path == "" {
		fmt.Print(text)
		return nil
	}
	return os.WriteFile(path, []byte(text), 0o600)
}

// isLocal diz se o provedor roda nesta máquina.
func isLocal(base string) bool {
	u, err := url.Parse(base)
	return err == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1")
}

func transcribe(ctx context.Context, d *readingbench.Dataset, output string, price float64, external bool) error {
	base := os.Getenv("STT_BASE_URL")
	if !isLocal(base) && !external {
		return errors.New("este provedor recebe a voz das crianças fora desta máquina: só siga com a autorização da V01, usando -permitir-envio-externo")
	}
	if os.Getenv("STT_API_KEY") == "" {
		return errors.New("defina STT_API_KEY")
	}
	provider := stt.NewOpenAICompatible(base, os.Getenv("STT_API_KEY"), os.Getenv("STT_MODEL"))
	run := transcribeAll(ctx, d, provider, provider.Model)
	if err := ctx.Err(); err != nil {
		return err
	}
	run.USDPerMinute = price
	raw, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	failed := 0
	for _, r := range run.Recordings {
		if r.Status != readingbench.StatusCompleted {
			failed++
		}
	}
	fmt.Printf("%d gravações, %d falharam.\n", len(run.Recordings), failed)
	return os.WriteFile(output, raw, 0o600)
}

var contentTypes = map[string]string{".webm": "audio/webm", ".ogg": "audio/ogg", ".m4a": "audio/mp4", ".mp4": "audio/mp4", ".mp3": "audio/mpeg", ".wav": "audio/wav"}

func transcribeAll(ctx context.Context, d *readingbench.Dataset, p ports.SpeechRecognitionProvider, model string) *readingbench.Run {
	run := &readingbench.Run{Model: model}
	for _, rec := range d.Recordings {
		out := readingbench.Recognition{ID: rec.ID, Status: "failed", Words: []readingbench.Word{}}
		audio, err := os.ReadFile(filepath.Join(d.Dir, rec.Audio))
		if err == nil {
			started := time.Now()
			var got ports.SpeechRecognition
			got, err = p.RecognizeSpeech(ctx, audio, contentTypes[strings.ToLower(filepath.Ext(rec.Audio))], "pt")
			out.ProcessingSeconds = time.Since(started).Seconds()
			if err == nil {
				out.Status, out.AudioSeconds = readingbench.StatusCompleted, got.Duration
				for _, w := range got.Words {
					out.Words = append(out.Words, readingbench.Word(w))
				}
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", rec.ID, err)
		}
		run.Recordings = append(run.Recordings, out)
		if ctx.Err() != nil {
			break
		}
	}
	return run
}
