// Comando didax-admin é a CLI do operador Didax (SPEC-015 §4.6): escolas,
// importação de usuários e turmas, convites e status de usuário.
//
// Conecta direto no MongoDB (MONGO_URI, MONGO_DB). Não precisa de chave de IA
// nem de chave JWT.
package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/config"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Códigos de saída (CL-05).
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

const usage = `uso: didax-admin <comando> [opções]

Escolas
  school create   --id sch_x --name "Nome" --legal-name "Razão social" --cnpj 00.000.000/0000-00
                  --cep 00000-000 --street "Rua" --number 10 [--complement "Sala 2"]
                  --district "Bairro" --city "Cidade" --uf SP
                  --contact-name "Responsável" --contact-email r@escola.com --contact-phone "(11) 99999-0000"
  school list
  school suspend  --id sch_x
  school activate --id sch_x

Importação (turmas.csv e/ou usuarios.csv; formato em specs/015-onboarding-convite/spec.md §5)
  import --school sch_x --classes turmas.csv --users usuarios.csv
         [--dry-run] [--out convites.csv] [--base-url URL] [--invite-ttl 336h] [--reissue-pending]

Convites e usuários
  invite       --login <e-mail ou usuário> [--base-url URL] [--ttl 336h]
  user disable --login <e-mail ou usuário>
  user enable  --login <e-mail ou usuário>

Códigos BNCC gravados antes da checagem (F1-15)
  bncc audit [--catalog data/bncc.json]   lista grafia a corrigir e códigos fora do catálogo; não altera nada
  bncc fix   [--catalog data/bncc.json]   corrige só a grafia ("ef05ma03" vira "EF05MA03");
                                          código fora do catálogo nunca é removido, só listado

Operadores do backoffice (a senha é gerada e mostrada uma única vez)
  operator create  --email voce@didax.com.br --name "Seu Nome"
  operator disable --email voce@didax.com.br
  operator enable  --email voce@didax.com.br

Ambiente: MONGO_URI, MONGO_DB, APP_BASE_URL (padrão de --base-url).
`

// connector abre o serviço; os testes injetam um com repositório em memória.
type connector func(ctx context.Context) (*backoffice.Service, func(), error)

type cli struct {
	stdout, stderr io.Writer
	connect        connector
	sanitizer      sanitizerConnector
	now            func() time.Time
}

// skillSanitizer é o que o comando bncc precisa do armazenamento.
type skillSanitizer interface {
	SanitizeSkillCodes(ctx context.Context, cat ports.SkillCatalog, apply bool) ([]ports.SkillCodeFinding, error)
}

// sanitizerConnector abre o armazenamento do comando bncc; os testes injetam um falso.
type sanitizerConnector func(ctx context.Context) (skillSanitizer, func(), error)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c := cli{stdout: os.Stdout, stderr: os.Stderr, connect: connectMongo, sanitizer: connectSanitizer, now: time.Now}
	os.Exit(c.run(ctx, os.Args[1:]))
}

// usageError é erro de uso: código de saída 2 (CL-05).
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return usageError{fmt.Sprintf(format, args...)} }

func (c cli) run(ctx context.Context, args []string) int {
	err := c.dispatch(cliOperator(ctx), args)
	if err == nil {
		return exitOK
	}
	var ue usageError
	if errors.As(err, &ue) {
		fmt.Fprintln(c.stderr, "erro:", ue.msg)
		fmt.Fprint(c.stderr, usage)
		return exitUsage
	}
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(c.stderr, usage)
		return exitUsage
	}
	fmt.Fprintln(c.stderr, "erro:", err)
	return exitError
}

func (c cli) dispatch(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return usagef("informe um comando")
	}
	switch args[0] {
	case "school":
		if len(args) < 2 {
			return usagef("school precisa de um subcomando: create, list, suspend, activate")
		}
		switch args[1] {
		case "create":
			return c.schoolCreate(ctx, args[2:])
		case "list":
			return c.schoolList(ctx, args[2:])
		case "suspend":
			return c.schoolStatus(ctx, args[2:], school.StatusSuspended)
		case "activate":
			return c.schoolStatus(ctx, args[2:], school.StatusActive)
		}
		return usagef("subcomando de school desconhecido: %q", args[1])
	case "import":
		return c.importCmd(ctx, args[1:])
	case "invite":
		return c.inviteCmd(ctx, args[1:])
	case "user":
		if len(args) < 2 {
			return usagef("user precisa de um subcomando: disable, enable")
		}
		switch args[1] {
		case "disable":
			return c.userStatus(ctx, args[2:], domainid.StatusDisabled)
		case "enable":
			return c.userStatus(ctx, args[2:], domainid.StatusActive)
		}
		return usagef("subcomando de user desconhecido: %q", args[1])
	case "operator":
		if len(args) < 2 {
			return usagef("operator precisa de um subcomando: create, disable, enable")
		}
		switch args[1] {
		case "create":
			return c.operatorCreate(ctx, args[2:])
		case "disable":
			return c.operatorStatus(ctx, args[2:], operator.StatusDisabled)
		case "enable":
			return c.operatorStatus(ctx, args[2:], operator.StatusActive)
		}
		return usagef("subcomando de operator desconhecido: %q", args[1])
	case "bncc":
		if len(args) < 2 {
			return usagef("bncc exige um subcomando (audit ou fix)")
		}
		switch args[1] {
		case "audit":
			return c.bnccSanitize(ctx, args[2:], false)
		case "fix":
			return c.bnccSanitize(ctx, args[2:], true)
		}
		return usagef("subcomando de bncc desconhecido: %q", args[1])
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, usage)
		return nil
	}
	return usagef("comando desconhecido: %q", args[0])
}

func newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usagef("%s: %v", fs.Name(), err)
	}
	if fs.NArg() > 0 {
		return usagef("%s: argumento inesperado %q", fs.Name(), fs.Arg(0))
	}
	return nil
}

func (c cli) withService(ctx context.Context, fn func(*backoffice.Service) error) error {
	svc, closeFn, err := c.connect(ctx)
	if err != nil {
		return err
	}
	defer closeFn()
	return fn(svc)
}

// cliOperator identifica a CLI na auditoria pelo usuário do sistema.
func cliOperator(ctx context.Context) context.Context {
	who := strings.TrimSpace(os.Getenv("USER"))
	if who == "" {
		who = "desconhecido"
	}
	return backoffice.WithOperator(ctx, backoffice.OperatorRef{ID: "cli:" + who, Email: "cli:" + who})
}

func (c cli) operatorCreate(ctx context.Context, args []string) error {
	fs := newFlags("operator create")
	email := fs.String("email", "", "e-mail do operador")
	name := fs.String("name", "", "nome do operador")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *email == "" || *name == "" {
		return usagef("operator create exige --email e --name")
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		o, password, err := svc.CreateOperator(ctx, *email, *name)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "operador criado: %s (%s)\n", o.Email, o.Name)
		fmt.Fprintf(c.stdout, "senha: %s\n", password)
		fmt.Fprintln(c.stdout, "aviso: a senha não será mostrada de novo. Guarde num gerenciador de senhas.")
		return nil
	})
}

func (c cli) operatorStatus(ctx context.Context, args []string, status operator.Status) error {
	fs := newFlags("operator")
	email := fs.String("email", "", "e-mail do operador")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *email == "" {
		return usagef("informe --email")
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		o, err := svc.SetOperatorStatus(ctx, *email, status)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "operador %s agora está %s\n", o.Email, o.Status)
		return nil
	})
}

// ------------------------------------------------------------------ escolas --

func (c cli) schoolCreate(ctx context.Context, args []string) error {
	fs := newFlags("school create")
	id := fs.String("id", "", "ID da escola (sch_...)")
	var p school.Profile
	fs.StringVar(&p.Name, "name", "", "nome da escola")
	fs.StringVar(&p.LegalName, "legal-name", "", "razão social")
	fs.StringVar(&p.CNPJ, "cnpj", "", "CNPJ")
	fs.StringVar(&p.Address.CEP, "cep", "", "CEP")
	fs.StringVar(&p.Address.Street, "street", "", "logradouro")
	fs.StringVar(&p.Address.Number, "number", "", "número")
	fs.StringVar(&p.Address.Complement, "complement", "", "complemento (opcional)")
	fs.StringVar(&p.Address.District, "district", "", "bairro")
	fs.StringVar(&p.Address.City, "city", "", "cidade")
	fs.StringVar(&p.Address.UF, "uf", "", "UF")
	fs.StringVar(&p.Contact.Name, "contact-name", "", "nome do responsável")
	fs.StringVar(&p.Contact.Email, "contact-email", "", "e-mail do responsável")
	fs.StringVar(&p.Contact.Phone, "contact-phone", "", "telefone do responsável")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *id == "" || p.Name == "" {
		return usagef("school create exige --id, --name e o cadastro completo (veja a ajuda)")
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		sc, err := svc.CreateSchool(ctx, *id, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "escola criada: %s (%s, CNPJ %s)\n", sc.ID, sc.Name, school.FormatCNPJ(sc.CNPJ))
		return nil
	})
}

func (c cli) schoolList(ctx context.Context, args []string) error {
	if err := parse(newFlags("school list"), args); err != nil {
		return err
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		list, err := svc.ListSchools(ctx)
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(c.stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNOME\tSTATUS\tCRIADA EM")
		for _, sc := range list {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", sc.ID, sc.Name, sc.Status, sc.CreatedAt.Format("2006-01-02"))
		}
		return tw.Flush()
	})
}

func (c cli) schoolStatus(ctx context.Context, args []string, status school.Status) error {
	fs := newFlags("school " + string(status))
	id := fs.String("id", "", "ID da escola")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *id == "" {
		return usagef("informe --id")
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		sc, err := svc.SetSchoolStatus(ctx, *id, status)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "escola %s agora está %s\n", sc.ID, sc.Status)
		if status == school.StatusSuspended {
			fmt.Fprintln(c.stdout, "aviso: sessões já abertas continuam válidas por até 15 minutos.")
		}
		return nil
	})
}

// --------------------------------------------------------------- importação --

func (c cli) importCmd(ctx context.Context, args []string) error {
	fs := newFlags("import")
	schoolID := fs.String("school", "", "ID da escola")
	classesPath := fs.String("classes", "", "caminho de turmas.csv")
	usersPath := fs.String("users", "", "caminho de usuarios.csv")
	dryRun := fs.Bool("dry-run", false, "só valida e mostra o que seria feito")
	out := fs.String("out", "", "arquivo de saída com os convites")
	baseURL := fs.String("base-url", os.Getenv("APP_BASE_URL"), "URL pública do app")
	ttl := fs.Duration("invite-ttl", domainid.InviteTTLDefault, "validade dos convites")
	reissue := fs.Bool("reissue-pending", false, "emite convite novo para quem continua pendente")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *schoolID == "" {
		return usagef("import exige --school")
	}
	if *classesPath == "" && *usersPath == "" {
		return usagef("import exige --classes e/ou --users")
	}
	base := ""
	if !*dryRun {
		var err error
		if base, err = normalizeBaseURL(*baseURL); err != nil {
			return err
		}
	}

	in := backoffice.ImportInput{SchoolID: *schoolID, DryRun: *dryRun, InviteTTL: *ttl, ReissuePending: *reissue}
	var parseErrs []backoffice.RowError
	if *classesPath != "" {
		rows, errs, err := readFile(*classesPath, backoffice.ParseClassesCSV)
		if err != nil {
			return err
		}
		in.Classes, parseErrs = rows, append(parseErrs, errs...)
	}
	if *usersPath != "" {
		rows, errs, err := readFile(*usersPath, backoffice.ParseUsersCSV)
		if err != nil {
			return err
		}
		in.Users, parseErrs = rows, append(parseErrs, errs...)
	}
	if len(parseErrs) > 0 {
		printErrors(c.stderr, parseErrs)
		return fmt.Errorf("arquivos inválidos: nada foi gravado")
	}

	// O arquivo de saída é aberto antes de importar: se não der para gravá-lo,
	// nada é importado e nenhum link se perde (IM-13).
	var outFile *os.File
	var outPath string
	if !*dryRun {
		outPath = *out
		if outPath == "" {
			outPath = fmt.Sprintf("convites-%s-%s.csv", *schoolID, c.now().Format("20060102-150405"))
		}
		f, err := openPrivate(outPath)
		if err != nil {
			return err
		}
		outFile = f
		defer f.Close()
	}

	return c.withService(ctx, func(svc *backoffice.Service) error {
		rep, err := svc.Import(ctx, in)
		if outFile != nil && (rep == nil || len(rep.Users) == 0) {
			_ = outFile.Close()
			_ = os.Remove(outPath)
			outFile = nil
		}
		if rep != nil && rep.HasErrors() {
			printErrors(c.stderr, rep.Errors)
			return fmt.Errorf("%d erro(s) de validação: nada foi gravado", len(rep.Errors))
		}
		if outFile != nil {
			if werr := writeInvites(outFile, base, rep.Users); werr != nil {
				return errors.Join(err, fmt.Errorf("gravar %s: %w (os usuários pendentes recebem link novo ao reimportar com --reissue-pending)", outPath, werr))
			}
			fmt.Fprintf(c.stdout, "convites gravados em %s (permissão 0600)\n", outPath)
			fmt.Fprintln(c.stdout, "aviso: cada link dá acesso à conta. Entregue só ao dono e não compartilhe o arquivo.")
		}
		if err != nil {
			return fmt.Errorf("importação interrompida (rode de novo para completar; é seguro): %w", err)
		}
		printSummary(c.stdout, rep)
		return nil
	})
}

// openPrivate abre o arquivo de convites com permissão 0600, inclusive quando
// ele já existia com permissão mais aberta.
func openPrivate(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", path, err)
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("restringir permissão de %s: %w", path, err)
	}
	return f, nil
}

func readFile[T any](path string, parse func(io.Reader) ([]T, []backoffice.RowError)) ([]T, []backoffice.RowError, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("abrir %s: %w", path, err)
	}
	defer f.Close()
	rows, errs := parse(f)
	return rows, errs, nil
}

func printErrors(w io.Writer, errs []backoffice.RowError) {
	for _, e := range errs {
		fmt.Fprintln(w, "  -", e.String())
	}
}

func printSummary(w io.Writer, rep *backoffice.ImportReport) {
	if rep.DryRun {
		fmt.Fprintln(w, "simulação (--dry-run): nada foi gravado")
	}
	count := map[string]int{}
	for _, u := range rep.Users {
		count[u.Outcome]++
	}
	classCount := map[string]int{}
	for _, cl := range rep.Classes {
		classCount[cl.Outcome]++
	}
	fmt.Fprintf(w, "escola %s\n", rep.SchoolID)
	fmt.Fprintf(w, "  usuários: %s\n", formatCounts(count))
	fmt.Fprintf(w, "  turmas:   %s\n", formatCounts(classCount))
	if !rep.DryRun {
		invites := 0
		for _, u := range rep.Users {
			if u.InviteToken != "" {
				invites++
			}
		}
		fmt.Fprintf(w, "  matrículas novas: %d\n", rep.Enrollments)
		fmt.Fprintf(w, "  convites emitidos: %d\n", invites)
	}
}

func formatCounts(m map[string]int) string {
	if len(m) == 0 {
		return "nenhum"
	}
	var parts []string
	for _, k := range []string{backoffice.OutcomeCreated, backoffice.OutcomeClassNew, backoffice.OutcomeUpdated, backoffice.OutcomeExisting, backoffice.OutcomeWouldAdd, "seria criada", backoffice.OutcomeWouldUpd} {
		if m[k] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", m[k], k))
		}
	}
	return strings.Join(parts, ", ")
}

// writeInvites grava a saída da importação (IM-13): ";" e BOM para abrir no
// Excel em português.
func writeInvites(f *os.File, base string, users []backoffice.UserResult) error {
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Comma = ';'
	_ = w.Write([]string{"linha", "papel", "nome", "login", "situacao", "link_convite", "expira_em", "usuario"})
	for _, u := range users {
		link, exp := "", ""
		if u.InviteToken != "" {
			link = inviteLink(base, u.InviteToken)
			exp = u.InviteExpiresAt.Local().Format("2006-01-02 15:04")
		}
		_ = w.Write([]string{fmt.Sprint(u.Line), string(u.Role), u.Name, u.Login, u.Outcome, link, exp, u.Username})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return f.Close()
}

// ----------------------------------------------------------------- convites --

func (c cli) inviteCmd(ctx context.Context, args []string) error {
	fs := newFlags("invite")
	login := fs.String("login", "", "e-mail ou usuário")
	baseURL := fs.String("base-url", os.Getenv("APP_BASE_URL"), "URL pública do app")
	ttl := fs.Duration("ttl", domainid.InviteTTLDefault, "validade do convite")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *login == "" {
		return usagef("invite exige --login")
	}
	base, err := normalizeBaseURL(*baseURL)
	if err != nil {
		return err
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		inv, err := svc.IssueInvite(ctx, *login, *ttl)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "convite para %s (%s), válido até %s\n", inv.User.Name, inv.User.Login(), inv.ExpiresAt.Local().Format("2006-01-02 15:04"))
		fmt.Fprintln(c.stdout, inviteLink(base, inv.Token))
		fmt.Fprintln(c.stdout, "os convites anteriores deste usuário foram revogados.")
		return nil
	})
}

func (c cli) userStatus(ctx context.Context, args []string, status domainid.Status) error {
	fs := newFlags("user")
	login := fs.String("login", "", "e-mail ou usuário")
	if err := parse(fs, args); err != nil {
		return err
	}
	if *login == "" {
		return usagef("informe --login")
	}
	return c.withService(ctx, func(svc *backoffice.Service) error {
		u, err := svc.SetUserStatus(ctx, *login, status)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.stdout, "usuário %s agora está %s\n", u.Login(), u.Status)
		if u.Status == domainid.StatusPending {
			fmt.Fprintln(c.stdout, "o usuário ainda não definiu a senha: gere um convite com `didax-admin invite`.")
		}
		return nil
	})
}

// normalizeBaseURL exige URL http(s) absoluta para montar o link (CL-03).
func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return "", usagef("informe --base-url (ou APP_BASE_URL) com a URL pública do app")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", usagef("--base-url inválida: %q (ex.: https://app.didax.com.br)", raw)
	}
	return raw, nil
}

// inviteLink põe o token no fragmento: o navegador não o envia ao servidor (IV-09).
func inviteLink(base, token string) string {
	return base + "/convite#token=" + token
}

// -------------------------------------------------------------------- Mongo --

func connectMongo(ctx context.Context) (*backoffice.Service, func(), error) {
	repo, closeFn, err := openRepo(ctx)
	if err != nil {
		return nil, nil, err
	}
	return newService(repo), closeFn, nil
}

func connectSanitizer(ctx context.Context) (skillSanitizer, func(), error) {
	return openRepo(ctx)
}

func openRepo(ctx context.Context) (*mongoadapter.Repo, func(), error) {
	_ = config.LoadDotEnv(".env", "../.env")
	uri := strings.TrimSpace(os.Getenv("MONGO_URI"))
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	dbName := strings.TrimSpace(os.Getenv("MONGO_DB"))
	if dbName == "" {
		dbName = "didax"
	}
	connectCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client, db, err := mongoadapter.Connect(connectCtx, uri, dbName)
	if err != nil {
		return nil, nil, err
	}
	repo := mongoadapter.NewRepo(db)
	if err := repo.EnsureIndexes(connectCtx); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, err
	}
	closeFn := func() { _ = client.Disconnect(context.Background()) }
	return repo, closeFn, nil
}

// repository é o que a CLI precisa do armazenamento (Mongo em produção,
// memrepo nos testes).
type repository interface {
	ports.UserDirectory
	ports.SessionStore
	ports.InviteStore
	ports.SchoolRepository
	ports.ClassRepository
	ports.OperatorRepository
	ports.AuditLog
}

func newService(repo repository) *backoffice.Service {
	clock := sys.NewClock()
	ids := sys.NewIDGen()
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Hasher: appidentity.NewHasher(0), Clock: clock, IDs: ids,
	})
	return backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Identity: idsvc, Clock: clock, IDs: ids,
		Operators: repo, Audit: repo, Sessions: repo,
		Auth: &backoffice.OperatorAuth{Hasher: appidentity.NewHasher(0)},
	})
}

// --------------------------------------------------------------------- bncc --

// bnccSanitize lista (audit) ou corrige a grafia (fix) dos códigos BNCC
// gravados antes da checagem de F1-15. Código fora do catálogo só é listado.
func (c cli) bnccSanitize(ctx context.Context, args []string, apply bool) error {
	name := "bncc audit"
	if apply {
		name = "bncc fix"
	}
	fs := newFlags(name)
	path := fs.String("catalog", "", "caminho do bncc.json (padrão: data/bncc.json ou backend/data/bncc.json)")
	if err := parse(fs, args); err != nil {
		return err
	}
	paths := bncc.DefaultPaths
	if *path != "" {
		paths = []string{*path}
	}
	cat, _, err := bncc.LoadFirst(paths...)
	if err != nil {
		return err
	}
	if cat.Len() == 0 {
		return errors.New("catálogo BNCC vazio: nada seria reconhecido")
	}
	store, closeFn, err := c.sanitizer(ctx)
	if err != nil {
		return err
	}
	defer closeFn()
	findings, err := store.SanitizeSkillCodes(ctx, cat, apply)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(c.stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ESCOLA\tTIPO\tID\tQUESTÃO\tANTES\tDEPOIS\tFORA DO CATÁLOGO")
	var changed, unknown int
	for _, f := range findings {
		item := "-"
		if f.Item >= 0 {
			item = fmt.Sprint(f.Item + 1)
		}
		after := "-"
		if f.Changed {
			after = strings.Join(f.After, ", ")
			changed++
		}
		if len(f.Unknown) > 0 {
			unknown++
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", f.TenantID, f.Kind, f.ID, item,
			strings.Join(f.Before, ", "), after, strings.Join(f.Unknown, ", "))
	}
	_ = tw.Flush()
	verb := "a corrigir (rode bncc fix)"
	if apply {
		verb = "corrigidos"
	}
	fmt.Fprintf(c.stdout, "\n%d registro(s) com grafia %s; %d com código fora do catálogo (não alterados: decidir à mão).\n", changed, verb, unknown)
	return nil
}
