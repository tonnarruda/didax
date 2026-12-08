// Package omr lê folhas de resposta do Didax (SPEC-021): acha o QR, as 4
// marcas de canto, corrige a perspectiva e mede o preenchimento de cada bolha.
// Go puro: sem OpenCV nem cgo. O pacote não sabe de prova, aluno nem nota;
// recebe a geometria da folha (Template, em mm) e devolve o que viu.
package omr

import "errors"

// Point é uma coordenada: em mm no Template, em pixels na imagem.
type Point struct{ X, Y float64 }

// Bubble é uma bolha da folha. Item é o índice da questão na prova e Option a
// alternativa (0 = A, ou 0 = V e 1 = F).
type Bubble struct {
	Item, Option int
	Center       Point   // mm
	R            float64 // raio em mm
}

// Template é a geometria de uma folha impressa, em mm, com a origem no canto
// superior esquerdo da página em pé.
type Template struct {
	Width, Height float64
	// Markers são os centros das marcas de canto: superior esquerdo,
	// superior direito, inferior direito, inferior esquerdo.
	Markers    [4]Point
	MarkerSize float64 // lado do quadrado, mm
	// QRCenter e QRSize decidem a orientação da foto (o QR fica num canto só).
	QRCenter Point
	QRSize   float64
	Bubbles  []Bubble
}

// State é o resultado da leitura de uma questão (SPEC-021 SC-15).
type State string

const (
	StateRecognized State = "recognized"
	StateBlank      State = "blank"
	StateMultiple   State = "multiple"
	StateAmbiguous  State = "ambiguous"
	StateUnreadable State = "unreadable"
)

// ItemResult é a leitura de uma questão.
type ItemResult struct {
	Item int
	// Choice é a alternativa marcada em StateRecognized; -1 nos outros estados.
	Choice int
	State  State
	// Fills é o preenchimento medido de cada alternativa, de 0 (papel) a 1
	// (tinta da marca de canto), na ordem das opções.
	Fills []float64
	// Confidence vai de 0 a 1: distância das medidas aos limites de decisão.
	Confidence float64
}

// Result é a leitura da folha.
type Result struct {
	Items []ItemResult // na ordem dos itens do Template
	// Sharpness é a variância do laplaciano na folha alinhada; Blurry diz se
	// ficou abaixo do limite (SC-16).
	Sharpness float64
	Blurry    bool
	// Normalized é a folha retificada em tons de cinza, JPEG (SC-17).
	Normalized []byte
}

// Scan é a imagem carregada e o QR achado nela.
type Scan struct {
	// QR é o texto do QR; vazio se não foi achado.
	QR string
}

var (
	// ErrUnsupportedImage: formato que o pacote não decodifica (HEIC, etc.).
	ErrUnsupportedImage = errors.New("omr: formato de imagem não suportado")
	// ErrNoQR: QR não encontrado ou ilegível.
	ErrNoQR = errors.New("omr: QR Code não encontrado")
	// ErrNoMarkers: as 4 marcas de canto não foram encontradas.
	ErrNoMarkers = errors.New("omr: marcas de canto não encontradas")
)
