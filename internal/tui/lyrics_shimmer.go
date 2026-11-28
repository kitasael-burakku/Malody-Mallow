package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/rivo/uniseg"

	"maly/internal/config"
)

// Brillo opcional de la línea vigente ([lyrics] shimmer): una onda que la
// recorre de izquierda a derecha, en negrita y sin mover una sola celda — el
// texto pintado es idéntico al de siempre, solo cambia el color de cada
// grafema. No es la marquesina descartada (docs/decisions/no-hacer.md): el
// texto no se desplaza, y nace apagado.
//
// Es un reloj PROPIO, a diferencia de la «respiración» de la línea, que viaja
// en los pushes de estado (~4 por segundo, demasiado poco para una onda). Por
// eso sigue el patrón de logoTicking: se arma solo si shimmerRunning y muere
// solo en cuanto deja de serlo (pausa, letras fuera de pantalla, pista sin
// sincronía, NO_COLOR). Durante la pausa entre pasadas no hay cuadros vacíos:
// se agenda un único tick al inicio de la siguiente.

const (
	shimmerPause = 800 * time.Millisecond // reposo entre dos pasadas
	shimmerBand  = 0.25                   // ancho de la onda, fracción del texto
	shimmerSteps = 16                     // escalones de la rampa cacheada
)

type shimmerTickMsg time.Time

// shimmerNow es el reloj de la fase. Variable solo para que los tests fijen
// el instante: la onda depende del reloj de pared y, sin esto, un test
// caería en la pausa entre pasadas una de cada cuatro veces.
var shimmerNow = time.Now

// shimmerRamp cachea los estilos de la onda: se reconstruye solo si cambia
// el tema o la intensidad, no en cada cuadro.
type shimmerRamp struct {
	key    string
	styles [shimmerSteps + 1]lipgloss.Style
}

// shimmerSweep es la duración de una pasada, ya validada por config.Load.
func (m *Model) shimmerSweep() time.Duration {
	return time.Duration(m.cfg.Lyrics.ShimmerSweep * float64(time.Second))
}

// shimmerEnabled: el usuario lo pidió y el terminal puede pintarlo. Sin
// color (NO_COLOR, terminal tonto) la línea se queda en su negrita estática.
func (m *Model) shimmerEnabled() bool {
	return m.cfg.Lyrics.Shimmer && m.shimmerSweep() > 0 && lipgloss.ColorProfile() != termenv.Ascii
}

// lyricsOnScreen: las letras se están dibujando ahora mismo, en la capa
// ctrl+t o en el panel de la tercera columna.
func (m *Model) lyricsOnScreen() bool {
	if m.width < minWidth || m.height < minHeight || m.showHelp {
		return false
	}
	if m.activeOverlay() == ovNow {
		return true
	}
	return m.npColumnVisible() && m.layoutOf().lyrH > 0
}

// shimmerRunning decide si el reloj debe seguir vivo: hay una línea vigente
// sincronizada, a la vista y con música sonando.
func (m *Model) shimmerRunning() bool {
	if !m.shimmerEnabled() || !m.playingNow() || !m.npSynced || len(m.npLyrics) == 0 ||
		m.npTrack != m.currentTrackPath() || !m.lyricsOnScreen() {
		return false
	}
	return activeLyric(m.npLyrics, m.status.Position) >= 0
}

// shimmerCenter es el centro de la onda en el instante t, en fracción del
// ancho del texto: entra por la izquierda (-band/2) y sale por la derecha
// (1+band/2). ok = false durante la pausa entre pasadas. La fase sale del
// reloj de pared: no depende de la posición de reproducción, así que la
// sincronía LRC no se entera de que existe.
func shimmerCenter(t time.Time, sweep time.Duration) (float64, bool) {
	if sweep <= 0 {
		return 0, false
	}
	period := sweep + shimmerPause
	el := time.Duration(t.UnixNano() % int64(period))
	if el >= sweep {
		return 0, false
	}
	p := float64(el) / float64(sweep)
	return -shimmerBand/2 + p*(1+shimmerBand), true
}

// shimmerDelay es la espera hasta el próximo cuadro: 1/fps durante la
// pasada, un cuadro justo al terminarla (deja la línea limpia) y, en la
// pausa, directo al inicio de la siguiente.
func shimmerDelay(now time.Time, sweep time.Duration, fps int) time.Duration {
	period := sweep + shimmerPause
	el := time.Duration(now.UnixNano() % int64(period))
	if el >= sweep {
		return period - el
	}
	frame := time.Second / time.Duration(max(fps, 1))
	return min(frame, sweep-el)
}

// shimmerLevel es la campana coseno de la onda en x: 1 en el centro, 0 a
// media banda o más lejos. Suave en los dos bordes, sin saltos de brillo.
func shimmerLevel(x, center float64) float64 {
	half := shimmerBand / 2
	d := math.Abs(x - center)
	if d >= half {
		return 0
	}
	return (1 + math.Cos(math.Pi*d/half)) / 2
}

// shimmerMinDist es la distancia RGB mínima para que el texto del tema sirva
// de color de la onda. Por debajo, la onda no se ve: con accent #ffffff y
// text #e2e8fd (un tema real del dueño) el pico a 0.35 era #f5f7fe sobre
// #ffffff. Con el tema de fábrica la distancia es ~102.
const shimmerMinDist = 60

// shimmerTarget elige hacia qué color brilla la onda: el que fije
// shimmer_color; si no, el texto del tema (ir hacia Text y no hacia blanco
// respeta el tema: en uno claro, Text es oscuro y la onda sube el contraste
// en vez de quemar la línea); y si el texto casi no se distingue del accent,
// el color VIVO del tema que más contraste con él (los de la barra de
// progreso o el de la pista sonando). Dim solo como último recurso, en un
// tema monocromo: es el más lejano de un accent blanco, pero oscurecer la
// línea es una sombra que pasa, no un brillo. Siempre un color del tema o
// del usuario, nunca uno inventado.
func shimmerTarget(th config.Theme, override string) string {
	if override != "" {
		return override
	}
	if colorDist(th.Accent, th.Text) >= shimmerMinDist {
		return th.Text
	}
	best, bestD := th.Text, colorDist(th.Accent, th.Text)
	for _, c := range []string{th.ProgressLow, th.ProgressHigh, th.Playing} {
		if d := colorDist(th.Accent, c); config.ValidHex(c) && d > bestD {
			best, bestD = c, d
		}
	}
	if bestD < shimmerMinDist && config.ValidHex(th.Dim) {
		return th.Dim
	}
	return best
}

// colorDist es la distancia euclídea en RGB (0..~441).
func colorDist(a, b string) float64 {
	x, y := parseHex(a), parseHex(b)
	var s float64
	for i := range x {
		d := float64(x[i] - y[i])
		s += d * d
	}
	return math.Sqrt(s)
}

// shimmerStyles devuelve la rampa del tema actual: del accent (escalón 0, la
// línea de siempre) hacia shimmerTarget según la intensidad.
func (m *Model) shimmerStyles() *[shimmerSteps + 1]lipgloss.Style {
	th := m.st.theme
	inten := m.cfg.Lyrics.ShimmerIntensity
	target := shimmerTarget(th, m.cfg.Lyrics.ShimmerColor)
	key := fmt.Sprintf("%s|%s|%g", th.Accent, target, inten)
	if m.shimRamp.key != key {
		m.shimRamp.key = key
		for i := range m.shimRamp.styles {
			t := float64(i) / shimmerSteps * inten // escalón 0 = el accent exacto
			m.shimRamp.styles[i] = lipgloss.NewStyle().
				Foreground(lipgloss.Color(blendHex(th.Accent, target, t))).Bold(true)
		}
	}
	return &m.shimRamp.styles
}

// shimmerLine pinta text con la onda centrada en center. Recorre GRAFEMAS
// (uniseg), no runas ni bytes: un emoji con ZWJ o una letra con su acento
// combinante no se parten en dos colores, y cada grafema se posiciona por el
// centro de sus celdas, así que un ideograma ancho pesa lo que ocupa. Las
// runs consecutivas del mismo escalón se pintan juntas. Concatenadas dan
// exactamente text: el ancho no cambia y center() alinea igual que siempre.
func (m *Model) shimmerLine(text string, center float64) string {
	ramp := m.shimmerStyles()
	total := uniseg.StringWidth(text)
	if total == 0 {
		return ramp[0].Render(text)
	}
	var out, run strings.Builder
	step, col := -1, 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		w := g.Width()
		x := (float64(col) + float64(w)/2) / float64(total)
		s := int(math.Round(shimmerLevel(x, center) * shimmerSteps))
		if s != step && run.Len() > 0 {
			out.WriteString(ramp[step].Render(run.String()))
			run.Reset()
		}
		step = s
		run.WriteString(g.Str())
		col += w
	}
	if run.Len() > 0 {
		out.WriteString(ramp[step].Render(run.String()))
	}
	return out.String()
}

// armShimmerTick rearma el reloj si toca; shimmerTicking impide duplicarlo.
func (m *Model) armShimmerTick() tea.Cmd {
	if m.shimmerTicking || !m.shimmerRunning() {
		return nil
	}
	m.shimmerTicking = true
	return m.shimmerTickCmd()
}

func (m *Model) shimmerTickCmd() tea.Cmd {
	d := shimmerDelay(shimmerNow(), m.shimmerSweep(), m.cfg.Lyrics.ShimmerFPS)
	return tea.Tick(d, func(t time.Time) tea.Msg { return shimmerTickMsg(t) })
}
