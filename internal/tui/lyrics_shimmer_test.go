package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"maly/internal/config"
	"maly/internal/i18n"
	"maly/internal/ipc"
	"maly/internal/media"
)

// conColor fuerza un perfil con color: fuera de una TTY lipgloss elige Ascii
// y el shimmer (correctamente) se apaga.
func conColor(t testing.TB, p termenv.Profile) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(p)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
}

// shimmerModel: pista sonando con letras sincronizadas en la capa ctrl+t.
func shimmerModel(t testing.TB) *Model {
	conColor(t, termenv.TrueColor)
	m := newLayoutTestModel(120, 36)
	m.cfg.Lyrics.Shimmer = true
	m.status.Track.Path = "/m/a.flac"
	m.status.Position = 12
	m.npTrack = "/m/a.flac"
	m.npSynced = true
	m.npLyrics = []media.LyricLine{{At: 0, Text: "primera"}, {At: 10, Text: "君の名は 👨‍👩‍👧 café"}, {At: 30, Text: "otra"}}
	m.overlay = ovNow
	return m
}

// TestShimmerTextoIntacto: la onda solo cambia colores. El texto pintado es
// idéntico, mide lo mismo y ningún grafema (emoji con ZWJ, acento
// combinante, ideograma ancho) queda partido entre dos colores.
func TestShimmerTextoIntacto(t *testing.T) {
	m := shimmerModel(t)
	for _, text := range []string{"Hola mundo", "君の名は。夜空に", "👨‍👩‍👧 familia 🇯🇵", "café au lait", "x", ""} {
		for _, c := range []float64{-0.2, 0, 0.13, 0.5, 0.77, 1, 1.2} {
			got := m.shimmerLine(text, c)
			if ansi.Strip(got) != text || lipgloss.Width(got) != lipgloss.Width(text) {
				t.Fatalf("%q c=%v: cambió el texto o el ancho: %q", text, c, ansi.Strip(got))
			}
			for _, g := range []string{"👨‍👩‍👧", "🇯🇵", "é"} {
				if strings.Contains(text, g) && !strings.Contains(got, g) {
					t.Fatalf("%q c=%v: grafema %q partido: %q", text, c, g, got)
				}
			}
		}
	}
}

// TestShimmerOnda: el centro brilla más que los bordes; fuera del texto, la
// línea es exactamente la de siempre (accent en negrita, una sola pieza).
func TestShimmerOnda(t *testing.T) {
	m := shimmerModel(t)
	text := "abcdefghijklmnopqrst"
	ramp := m.shimmerStyles()
	if got := m.shimmerLine(text, -1); got != ramp[0].Render(text) {
		t.Fatalf("sin onda no es la línea base: %q", got)
	}
	if ramp[0].GetForeground() != lipgloss.Color(m.st.theme.Accent) {
		t.Fatalf("el escalón 0 no es el accent: %v", ramp[0].GetForeground())
	}
	// 20 letras: la «j» (índice 9) tiene su centro en 9.5/20.
	got := m.shimmerLine(text, 9.5/20)
	if !strings.Contains(got, ramp[shimmerSteps].Render("j")) {
		t.Fatalf("el centro no alcanza el máximo: %q", got)
	}
	open0 := strings.Split(ramp[0].Render("X"), "X")[0]
	if !strings.HasPrefix(got, open0+"abcdefg") || !strings.HasSuffix(got, ramp[0].Render("mnopqrst")) {
		t.Fatalf("los bordes no quedaron en la base: %q", got)
	}
	if lvl := shimmerLevel(0.5, 0.5); lvl != 1 {
		t.Fatalf("centro = %v", lvl)
	}
	if shimmerLevel(0.5+shimmerBand/2, 0.5) != 0 || shimmerLevel(0.5-shimmerBand, 0.5) != 0 {
		t.Fatal("la campana no se apaga a media banda")
	}
	// Un tema nuevo reconstruye la rampa; el mismo, no.
	key := m.shimRamp.key
	m.shimmerStyles()
	if m.shimRamp.key != key {
		t.Fatal("rampa reconstruida sin cambio de tema")
	}
	m.st.theme.Accent = "#ff0000"
	if m.shimmerStyles()[0].GetForeground() != lipgloss.Color("#ff0000") {
		t.Fatal("el cambio de tema no llegó a la onda")
	}
}

// TestShimmerFaseYCuadros: la onda cruza de izquierda a derecha durante la
// pasada, descansa en la pausa, y en la pausa no se gastan cuadros.
func TestShimmerFaseYCuadros(t *testing.T) {
	sweep := 2400 * time.Millisecond
	period := sweep + shimmerPause
	base := time.Unix(0, 0).Add(100 * period) // inicio exacto de una pasada
	prev := -1.0
	for el := time.Duration(0); el < sweep; el += 100 * time.Millisecond {
		c, ok := shimmerCenter(base.Add(el), sweep)
		if !ok || c <= prev {
			t.Fatalf("t=%v: centro %v (antes %v) ok=%v", el, c, prev, ok)
		}
		prev = c
	}
	if c, _ := shimmerCenter(base, sweep); c > 0 {
		t.Fatalf("no entra por la izquierda: %v", c)
	}
	if _, ok := shimmerCenter(base.Add(sweep+time.Millisecond), sweep); ok {
		t.Fatal("hay onda durante la pausa")
	}
	for _, tc := range []struct {
		at   time.Duration
		want time.Duration
	}{
		{0, 50 * time.Millisecond},
		{sweep - 20*time.Millisecond, 20 * time.Millisecond}, // cuadro final: línea limpia
		{sweep, shimmerPause},                                // pausa: un solo salto
		{sweep + 300*time.Millisecond, shimmerPause - 300*time.Millisecond},
	} {
		if got := shimmerDelay(base.Add(tc.at), sweep, 20); got != tc.want {
			t.Errorf("delay en %v = %v, quería %v", tc.at, got, tc.want)
		}
	}
}

// TestShimmerReloj: el reloj existe solo con onda útil a la vista y muere
// solo en cuanto deja de tenerla; nunca hay dos en vuelo.
func TestShimmerReloj(t *testing.T) {
	m := shimmerModel(t)
	if !m.shimmerRunning() {
		t.Fatal("con todo a favor el reloj no corre")
	}
	if m.armShimmerTick() == nil || m.armShimmerTick() != nil {
		t.Fatal("el reloj no se armó una sola vez")
	}
	for name, spoil := range map[string]func(*Model){
		"apagado":                   func(m *Model) { m.cfg.Lyrics.Shimmer = false },
		"pausa":                     func(m *Model) { m.status.Paused = true },
		"sin sincronía":             func(m *Model) { m.npSynced = false },
		"sin letras":                func(m *Model) { m.npLyrics = nil },
		"otra pista":                func(m *Model) { m.npTrack = "/m/b.flac" },
		"antes de la primera línea": func(m *Model) { m.npLyrics[0].At = 20; m.npLyrics[1].At = 25 },
		"tapada por la paleta":      func(m *Model) { m.overlay = ovConsole },
		"tapada por la ayuda":       func(m *Model) { m.showHelp = true },
		"sin color":                 func(m *Model) { lipgloss.SetColorProfile(termenv.Ascii) },
	} {
		t.Run(name, func(t *testing.T) {
			m := shimmerModel(t)
			m.shimmerTicking = true
			spoil(m)
			if m.shimmerRunning() {
				t.Fatal("el reloj seguiría vivo")
			}
			if _, cmd := m.Update(shimmerTickMsg(time.Now())); cmd != nil || m.shimmerTicking {
				t.Fatal("el reloj no se autocanceló")
			}
			if m.armShimmerTick() != nil {
				t.Fatal("se rearmó sin motivo")
			}
		})
	}
	// En el panel de letras de la tercera columna también corre.
	m = shimmerModel(t)
	m.overlay = ovNone
	if m.layoutOf().lyrH > 0 && !m.shimmerRunning() {
		t.Fatal("el panel de letras visible no anima")
	}
}

// TestShimmerEnLasLetras: la línea vigente lleva la onda en mitad de una
// pasada y queda en su negrita de siempre en pausa o sin color, con el mismo
// texto y la misma alineación en los tres casos.
func TestShimmerEnLasLetras(t *testing.T) {
	m := shimmerModel(t)
	plain := func(m *Model) []string {
		var out []string
		for _, l := range m.npLyricsLines(60, 7) {
			out = append(out, ansi.Strip(l))
		}
		return out
	}
	// Fijar el reloj en mitad de una pasada: la vigente lleva la onda.
	sweep := m.shimmerSweep()
	mid := time.Unix(0, 0).Add(100*(sweep+shimmerPause) + sweep/2)
	oldNow := shimmerNow
	shimmerNow = func() time.Time { return mid }
	t.Cleanup(func() { shimmerNow = oldNow })
	ref := plain(m)
	wave := strings.Join(m.npLyricsLines(60, 7), "\n")
	c, _ := shimmerCenter(mid, sweep)
	if !strings.Contains(wave, m.shimmerLine("君の名は 👨‍👩‍👧 café", c)) {
		t.Fatalf("la vigente no lleva la onda en mitad de la pasada:\n%q", wave)
	}
	// Entre pasadas (y con la onda activa) descansa en el accent liso, sin
	// la respiración de cuando la onda está apagada.
	shimmerNow = func() time.Time { return mid.Add(sweep/2 + shimmerPause/2) }
	if got := m.activeLyricStyle().GetForeground(); got != lipgloss.Color(m.st.theme.Accent) {
		t.Fatalf("con la onda activa, la vigente respira: %v", got)
	}
	m.status.Paused = true
	paused := m.npLyricsLines(60, 7)
	if strings.Join(plain(m), "\n") != strings.Join(ref, "\n") {
		t.Fatal("la pausa movió el texto")
	}
	active := ""
	for _, l := range paused {
		if strings.Contains(ansi.Strip(l), "café") {
			active = l
		}
	}
	if active == "" || !strings.Contains(active, m.st.accent.Bold(true).Render(strings.TrimSpace(ansi.Strip(active)))) {
		t.Fatalf("en pausa la vigente no es la negrita lisa: %q", active)
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	m.status.Paused = false
	if m.shimmerEnabled() || strings.Join(plain(m), "\n") != strings.Join(ref, "\n") {
		t.Fatal("sin color cambió el texto o siguió la onda")
	}
	_ = ipc.Status{}
}

func BenchmarkShimmerLine(b *testing.B) {
	m := shimmerModel(b)
	text := "君の名は 👨‍👩‍👧 una línea de letra bastante larga, como las reales"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		m.shimmerLine(text, float64(i%100)/100)
	}
}

// TestConsoleShimmerPersiste: `shimmer` alterna, `shimmer on|off` fija; las
// dos cosas se aplican en vivo y quedan en [lyrics], sin tocar el resto del
// archivo. Un config anterior a [lyrics] recibe la sección.
func TestConsoleShimmerPersiste(t *testing.T) {
	old := i18n.Code()
	t.Cleanup(func() { i18n.Set(old) })
	i18n.Set("es")
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "maly", "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	viejo := "music_dir = \"~/Música\"\n\n[theme]\naccent = \"#ffffff\"\n"
	if err := os.WriteFile(path, []byte(viejo), 0o600); err != nil {
		t.Fatal(err)
	}
	m := shimmerModel(t)
	m.cfg.Lyrics.Shimmer = false
	for _, tc := range []struct {
		line string
		want bool
		msg  string
	}{
		{"shimmer", true, "con.shimmer_on"},
		{"shimmer", false, "con.shimmer_off"},
		{"shimmer on", true, "con.shimmer_on"},
		{"shimmer on", true, "con.shimmer_on"},
		{"shimmer off", false, "con.shimmer_off"},
	} {
		m.execConsole(tc.line)
		cfg, err := config.Load()
		if err != nil || cfg.Lyrics.Shimmer != tc.want || m.cfg.Lyrics.Shimmer != tc.want {
			t.Fatalf("%q: disco=%v vivo=%v quería %v (%v)", tc.line, cfg.Lyrics.Shimmer, m.cfg.Lyrics.Shimmer, tc.want, err)
		}
		if got := ansi.Strip(m.conLines[len(m.conLines)-1]); got != i18n.T(tc.msg) {
			t.Fatalf("%q: confirmación %q", tc.line, got)
		}
	}
	data, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(data), viejo) || !strings.Contains(string(data), "[lyrics]\nshimmer = false") {
		t.Fatalf("se tocó el resto del archivo o falta la sección:\n%s", data)
	}
	for _, bad := range []string{"shimmer si", "shimmer on off"} {
		m.execConsole(bad)
		after, _ := os.ReadFile(path)
		if string(after) != string(data) || m.cfg.Lyrics.Shimmer {
			t.Fatalf("%q cambió el estado", bad)
		}
		if got := ansi.Strip(m.conLines[len(m.conLines)-1]); got != i18n.T("con.shimmer_usage") {
			t.Fatalf("%q sin indicación de uso: %q", bad, got)
		}
	}
	// Encenderlo con las letras a la vista arma el reloj; sin color, avisa.
	m.overlay = ovNow
	m.shimmerTicking = false // el del bucle de arriba ya habría muerto solo
	if _, cmd := m.execConsole("shimmer on"); cmd == nil || !m.shimmerTicking {
		t.Fatal("encender con letras a la vista no armó el reloj")
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	m.execConsole("shimmer on")
	if got := ansi.Strip(m.conLines[len(m.conLines)-1]); got != i18n.T("con.shimmer_nocolor") {
		t.Fatalf("sin color no avisó: %q", got)
	}
}

func TestConsoleShimmerFalloDeGuardado(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.WriteFile(filepath.Join(dir, "maly"), []byte("bloqueado"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := shimmerModel(t)
	m.cfg.Lyrics.Shimmer = false
	m.execConsole("shimmer on")
	if m.cfg.Lyrics.Shimmer || len(m.conLines) == 0 {
		t.Fatal("un fallo al guardar no debe aplicar el cambio ni ocultar el error")
	}
}

// TestShimmerVisibleEnCualquierTema: con accent #ffffff y text #e2e8fd (el
// tema real del dueño) la onda iba hacia el texto y su pico, #f5f7fe, no se
// distinguía de la línea. El color de la onda tiene que contrastar siempre.
func TestShimmerVisibleEnCualquierTema(t *testing.T) {
	dueño := config.Theme{
		Accent: "#ffffff", Text: "#e2e8fd", Dim: "#6c7086", Playing: "#a6e3a1",
		ProgressLow: "#89b4fa", ProgressHigh: "#a6e3a1",
	}
	fabrica := config.Default().Theme
	mono := config.Theme{Accent: "#ffffff", Text: "#fafafa", Dim: "#777777",
		Playing: "#f0f0f0", ProgressLow: "#ffffff", ProgressHigh: "#ffffff"}
	for _, tc := range []struct {
		name     string
		th       config.Theme
		override string
		want     string
	}{
		{"fábrica: hacia el texto, como siempre", fabrica, "", fabrica.Text},
		{"accent blanco: el azul de su barra", dueño, "", "#89b4fa"},
		{"monocromo: dim como último recurso", mono, "", "#777777"},
		{"shimmer_color manda", dueño, "#ff8800", "#ff8800"},
	} {
		got := shimmerTarget(tc.th, tc.override)
		if got != tc.want {
			t.Errorf("%s: %s, quería %s", tc.name, got, tc.want)
		}
		// El pico a la intensidad por defecto se separa de la línea base.
		peak := blendHex(tc.th.Accent, got, config.Default().Lyrics.ShimmerIntensity)
		if d := colorDist(tc.th.Accent, peak); d < 20 {
			t.Errorf("%s: pico %s a %.0f del accent: no se vería", tc.name, peak, d)
		}
	}
	// La rampa del modelo usa el elegido y se reconstruye si cambia.
	m := shimmerModel(t)
	m.st.theme = dueño
	if got := m.shimmerStyles()[shimmerSteps].GetForeground(); got == lipgloss.Color("#ffffff") || got == lipgloss.Color(blendHex("#ffffff", "#e2e8fd", m.cfg.Lyrics.ShimmerIntensity)) {
		t.Fatalf("la rampa sigue yendo hacia el texto: %v", got)
	}
	m.cfg.Lyrics.ShimmerColor = "#ff0000"
	want := lipgloss.Color(blendHex("#ffffff", "#ff0000", m.cfg.Lyrics.ShimmerIntensity))
	if got := m.shimmerStyles()[shimmerSteps].GetForeground(); got != want {
		t.Fatalf("shimmer_color no llegó a la rampa: %v", got)
	}
}
