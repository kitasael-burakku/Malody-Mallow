package tui

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"maly/internal/commandmeta"
	"maly/internal/config"
	"maly/internal/i18n"
	"maly/internal/ipc"
)

func conNames(items []conItem) []string {
	var out []string
	for _, it := range items {
		if it.line != "" {
			out = append(out, "~"+it.line)
		} else {
			out = append(out, it.entry.Name)
		}
	}
	return out
}

// TestPaletteRecientes: con la búsqueda vacía, lo último ejecutado va arriba,
// sin repetir y como mucho conRecentMax; al escribir, desaparece para no
// alterar el orden de la búsqueda.
func TestPaletteRecientes(t *testing.T) {
	m := newConModel()
	m.openConsole()
	m.conHistory = []string{"z0", "a1", "vol 40", "next", "  ", "vol 40", "b2", "next", "c3"}
	got := conNames(m.conBrowseItems())[:conRecentMax+1]
	want := []string{"~c3", "~next", "~b2", "~vol 40", "~a1", commandmeta.Console()[0].Name}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("recientes = %q, quería %q", got, want)
	}
	m.width, m.height = 100, 30
	if out := m.consoleView(); !strings.Contains(out, i18n.T("con.recent")) {
		t.Fatalf("falta la sección de recientes:\n%s", out)
	}
	conType(m, "vol")
	for _, it := range m.conItems() {
		if it.line != "" {
			t.Fatalf("un reciente se coló en la búsqueda: %q", it.line)
		}
	}
	// Elegir un reciente lo vuelve a ejecutar tal cual.
	sock, reqs := capturaReq(t)
	m.sock = sock
	m.conInput.SetValue("")
	m.conHistory = []string{"vol 40"}
	m.conHistIdx = 1
	conKey(m, tea.KeyDown)
	if got := esperaReq(t, conKey(m, tea.KeyEnter), reqs); got.Cmd != "vol" || got.Value != "40" {
		t.Fatalf("el reciente no se repitió: %+v", got)
	}
}

// TestPaletteOrdenYAlias: el orden es por nivel y luego por la tabla, igual
// en cada llamada; la descripción del otro idioma sirve de palabra clave.
func TestPaletteOrdenYAlias(t *testing.T) {
	old := i18n.Code()
	t.Cleanup(func() { i18n.Set(old) })
	i18n.Set("en")
	m := newConModel()
	m.openConsole()
	m.conInput.SetValue("pl")
	first := conNames(m.conItems())
	for i := 0; i < 5; i++ {
		if got := conNames(m.conItems()); !reflect.DeepEqual(got, first) {
			t.Fatalf("orden no determinista: %q vs %q", got, first)
		}
	}
	if !reflect.DeepEqual(first[:3], []string{"play", "playnext", "playlist"}) {
		t.Fatalf("prefijos fuera de orden: %q", first)
	}
	// «pl pl»: cada palabra empieza una palabra del nombre.
	m.conInput.SetValue("pl pl")
	if got := conNames(m.conItems()); len(got) == 0 || got[0] != "playlist play" {
		t.Fatalf("pl pl = %q", got)
	}
	// Con la interfaz en inglés, la descripción española encuentra next.
	m.conInput.SetValue("siguiente")
	if got := conNames(m.conItems()); len(got) == 0 || got[0] != "next" {
		t.Fatalf("siguiente = %q", got)
	}
}

// TestPaletteDifusaResaltada: la subsecuencia encuentra el comando y marca
// exactamente las letras que coincidieron.
func TestPaletteDifusaResaltada(t *testing.T) {
	m := newConModel()
	m.openConsole()
	m.conInput.SetValue("plpl")
	items := m.conItems()
	if len(items) == 0 || items[0].entry.Name != "playlist play" {
		t.Fatalf("plpl = %q", conNames(items))
	}
	name := items[0].entry.Name
	var marked string
	for _, h := range items[0].hits {
		marked += string(name[h])
	}
	if marked != "plpl" || items[0].hits[0] != 0 || items[0].hits[2] != len("playlist ") {
		t.Fatalf("resaltado = %v (%q)", items[0].hits, marked)
	}
	// Una letra suelta no es difusa, y la subsecuencia tiene que abrir palabra.
	for _, tc := range []struct {
		query string
		ok    bool
	}{{"p", false}, {"ys", false}, {"pp", true}, {"lp", false}, {"py", true}} {
		if _, _, ok := conFuzzy("playlist play", tc.query); ok != tc.ok {
			t.Errorf("conFuzzy(%q) = %v, quería %v", tc.query, ok, tc.ok)
		}
	}
}

// TestPaletteResaltadoVisible: la fila pinta las coincidencias subrayadas,
// también dentro de la banda de la elegida.
func TestPaletteResaltadoVisible(t *testing.T) {
	m := newConModel()
	m.openConsole()
	it := conItem{entry: commandmeta.Entry{Name: "playlist play"}, hits: []int{0, 9}}
	for _, chosen := range []bool{false, true} {
		row := m.conItemRow(it, 60, 20, 0, true, chosen)
		want := m.st.accent.Bold(true).Underline(true).Render("p")
		if chosen {
			want = m.st.selected.Underline(true).Render("p")
		}
		if !strings.Contains(row, want) {
			t.Fatalf("chosen=%v: sin subrayado en %q", chosen, row)
		}
		if !strings.Contains(ansi.Strip(row), "playlist play") {
			t.Fatalf("el texto cambió: %q", ansi.Strip(row))
		}
	}
}

// TestPaletteNoDisponible: elegir algo que el demonio rechazaría con certeza
// explica el motivo y no envía nada; escrito entero sí llega al demonio.
func TestPaletteNoDisponible(t *testing.T) {
	sock, reqs := capturaReq(t)
	m := newConModel()
	m.sock = sock
	m.status = &ipc.Status{QueueLen: 0}
	m.openConsole()
	m.width, m.height = 100, 30
	conType(m, "nex")
	view := m.consoleView()
	if !strings.Contains(view, i18n.Tf("con.enter_off", i18n.T("con.queue_empty"))) {
		t.Fatalf("la fila no dice por qué:\n%s", view)
	}
	if conKey(m, tea.KeyEnter) != nil || len(m.conHistory) != 0 {
		t.Fatal("una acción no disponible se ejecutó")
	}
	if !strings.Contains(strings.Join(m.conLines, "\n"), i18n.T("con.queue_empty")) {
		t.Fatalf("Enter no explicó el motivo: %q", m.conLines)
	}
	m.conInput.SetValue("next")
	if got := esperaReq(t, conKey(m, tea.KeyEnter), reqs); got.Cmd != "next" {
		t.Fatal(got)
	}
	// Cada regla, contra el estado que la apaga y el que la enciende.
	for _, tc := range []struct {
		name    string
		off, on ipc.Status
		reason  string
	}{
		{"pause", ipc.Status{}, ipc.Status{Track: &ipc.TrackInfo{}}, "con.off_track"},
		{"seek", ipc.Status{}, ipc.Status{Track: &ipc.TrackInfo{}}, "con.off_track"},
		{"clear", ipc.Status{}, ipc.Status{QueueLen: 2}, "con.queue_empty"},
		{"playlist save", ipc.Status{}, ipc.Status{QueueLen: 1}, "con.queue_empty"},
		{"undo", ipc.Status{}, ipc.Status{UndoToken: "t"}, "con.off_undo"},
		{"toggle", ipc.Status{}, ipc.Status{}, ""}, // sin pista reanuda la sesión
	} {
		m.status = &tc.off
		if got := m.conUnavailable(tc.name); got != tc.reason {
			t.Errorf("%s apagado: %q, quería %q", tc.name, got, tc.reason)
		}
		m.status = &tc.on
		if got := m.conUnavailable(tc.name); got != "" {
			t.Errorf("%s encendido: %q", tc.name, got)
		}
	}
	m.status = nil
	if got := m.conUnavailable("next"); got != "" {
		t.Fatalf("sin estado se adivinó: %q", got)
	}
}

// TestPaletteTeclaEfectiva: la tecla a la derecha sale del mapa efectivo, no
// de los defaults; cada acción del catálogo existe en [keys].
func TestPaletteTeclaEfectiva(t *testing.T) {
	defaults := config.DefaultKeys()
	for _, e := range commandmeta.Console() {
		for _, a := range e.Keys {
			if _, ok := defaults[a]; !ok {
				t.Errorf("%s: acción %q no existe en [keys]", e.Name, a)
			}
		}
	}
	m := newConModel()
	m.keys = config.DefaultKeys()
	m.keys["next"] = "ctrl+right"
	m.openConsole()
	m.width, m.height = 120, 34
	conType(m, "next")
	if out := m.consoleView(); !strings.Contains(out, "ctrl+right") {
		t.Fatalf("no muestra la tecla personalizada:\n%s", out)
	}
	e, _ := commandmeta.Lookup("toggle")
	if got := m.conKeysLabel(e); got != i18n.T("help.space") {
		t.Fatalf("espacio invisible: %q", got)
	}
	e, _ = commandmeta.Lookup("vol")
	if got := m.conKeysLabel(e); got != "-/+" {
		t.Fatalf("par de teclas: %q", got)
	}
}

// TestPaletteComandoEscrito: «playlist␠» enseña solo sus subcomandos y
// «vol␠» aparta la lista (sin bucle de Enter que vuelva a completar).
func TestPaletteComandoEscrito(t *testing.T) {
	m := newConModel()
	m.openConsole()
	m.conInput.SetValue("playlist ")
	for _, it := range m.conItems() {
		if !strings.HasPrefix(it.entry.Name, "playlist ") {
			t.Fatalf("«playlist » ofrece %q", it.entry.Name)
		}
	}
	if len(m.conItems()) != len(commandmeta.Subcommands("playlist")) {
		t.Fatalf("faltan subcomandos: %q", conNames(m.conItems()))
	}
	m.conInput.SetValue("vol ")
	if len(m.conItems()) != 0 {
		t.Fatalf("«vol » sigue con lista: %q", conNames(m.conItems()))
	}
	if act, _, _ := m.conAction(); act != conActTyped {
		t.Fatalf("Enter sobre «vol » no ejecuta lo escrito: %v", act)
	}
}

// TestPaletteIndicadores: si la lista no cabe, se dice cuántas quedan por
// arriba y por abajo, y la elegida sigue visible.
func TestPaletteIndicadores(t *testing.T) {
	old := i18n.Code()
	t.Cleanup(func() { i18n.Set(old) })
	i18n.Set("es")
	m := newConModel()
	m.openConsole()
	m.width, m.height = 80, 24
	more := func(arrow, out string) bool { return regexp.MustCompile(arrow + ` \d+ `).MatchString(out) }
	out := ansi.Strip(m.consoleView())
	if !more("↓", out) || more("↑", out) {
		t.Fatalf("al inicio solo cabe el indicador de abajo:\n%s", out)
	}
	for conChosen(m) != "playlist show" {
		conKey(m, tea.KeyDown)
	}
	out = ansi.Strip(m.consoleView())
	if !more("↑", out) || !more("↓", out) {
		t.Fatalf("faltan los indicadores en medio de la lista:\n%s", out)
	}
	for _, want := range []string{conMark + "playlist show", i18n.T("cmd.group.playlists")} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en medio de la lista:\n%s", want, out)
		}
	}
	for conChosen(m) != "exit" {
		conKey(m, tea.KeyDown)
	}
	if out = ansi.Strip(m.consoleView()); more("↓", out) {
		t.Fatalf("al final sobra el indicador de abajo:\n%s", out)
	}
	// conWindow: la ventana contiene siempre el objetivo y nunca pasa del presupuesto.
	for total := 1; total < 30; total++ {
		for budget := 1; budget < 12; budget++ {
			for target := 0; target < total; target++ {
				s, e := conWindow(total, target, budget)
				rows := e - s
				if s > 0 && budget >= 3 {
					rows++
				}
				if e < total && budget >= 3 {
					rows++
				}
				if target < s || target >= e || rows > budget || s < 0 || e > total {
					t.Fatalf("conWindow(%d,%d,%d) = %d,%d", total, target, budget, s, e)
				}
			}
		}
	}
}
