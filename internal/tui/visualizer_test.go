package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"maly/internal/config"
	"maly/internal/viz"
)

// Con todas las bandas a la misma altura, la salida debe contener barras
// igual de anchas con TODOS los huecos de una celda: repartir el sobrante
// entre algunos huecos agrupaba las barras de forma irregular a pantalla
// completa. Lo que sobra queda centrado en los bordes, y es menos que una
// barra más su hueco. La resolución no se regala: se usa el ancho mínimo con
// el que caben las barras, nunca más de 96.
func TestVizBarrasUniformes(t *testing.T) {
	for _, w := range []int{1, 2, 4, 5, 40, 80, 130, 144, 240, 270, 287, 288, 289, 320, 383, 384, 400, 574, 1000} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			m := newLayoutTestModel(w, 28)
			m.vizBars = make([]float64, 96)
			for i := range m.vizBars {
				m.vizBars[i] = 1
			}
			row := ansi.Strip(m.vizLines(w, 4, m.layoutOf().viz)[0])
			if ansi.StringWidth(row) != w {
				t.Fatalf("la franja no ocupa exactamente %d columnas: %q", w, row)
			}
			inner := strings.Trim(row, " ")
			left := len(row) - len(strings.TrimLeft(row, " "))
			right := len(row) - len(strings.TrimRight(row, " "))
			if strings.Contains(inner, "  ") {
				t.Fatalf("hay huecos de más de una columna: %q", row)
			}
			bars := strings.Fields(inner)
			if len(bars) < 1 || len(bars) > 96 {
				t.Fatalf("%d barras, fuera de [1, 96]: %q", len(bars), row)
			}
			barW := len([]rune(bars[0]))
			for _, bar := range bars {
				if len([]rune(bar)) != barW {
					t.Fatalf("barras de anchos distintos: %q", row)
				}
			}
			if right-left > 1 || left > right || left+right > barW {
				t.Fatalf("sobrante mal repartido (izq %d, der %d, barra %d): %q", left, right, barW, row)
			}
			if w >= 5 && barW > 2 && (w+1)/barW <= 96 {
				t.Fatalf("barras de %d celdas cuando caben de %d: %q", barW, barW-1, row)
			}
		})
	}
}

// Un pico debe aparecer en un solo grupo, sin perderse en los límites del
// agrupado. Los extremos representan los graves y agudos, no un recorte.
func TestVizAgrupaTodoElEspectro(t *testing.T) {
	for _, n := range []int{1, 13, 48, 80, 96} {
		for peak := 0; peak < 96; peak++ {
			bands := make([]float64, 96)
			bands[peak] = 0.75
			levels := vizLevels(bands, n)
			count := 0
			for i, level := range levels {
				if level == 0 {
					continue
				}
				count++
				if level != 0.75 || peak < i*96/n || peak >= (i+1)*96/n {
					t.Fatalf("n=%d pico=%d: grupo %d alterado o fuera de frecuencia: %v", n, peak, i, levels)
				}
			}
			if count != 1 {
				t.Fatalf("n=%d: se perdió o duplicó el pico %d: %v", n, peak, levels)
			}
		}
	}
	for _, level := range vizLevels(nil, 48) {
		if level != 0 {
			t.Fatal("sin señal no debe haber energía inventada")
		}
	}
}

// La franja y Ctrl+T tienen anchos diferentes. Comprobar las vistas completas
// caza una llamada que pase el ancho exterior al interior, o deje los agudos
// fuera de pantalla aunque el helper de agrupado sea correcto.
func TestVizAgudosVisiblesEnAmbasVistas(t *testing.T) {
	for _, style := range []string{config.VisualizerBars, config.VisualizerContinuous} {
		for _, w := range []int{40, 80, 130, 240, 400} {
			m := newLayoutTestModel(w, 30)
			m.cfg.Visualizer.Style = style
			m.vizOn = true
			m.vizBars = make([]float64, 96)
			m.vizBars[95] = 1
			lay := m.layoutOf()
			main := strings.Split(ansi.Strip(m.View()), "\n")
			now := strings.Split(ansi.Strip(m.npView()), "\n")
			for name, row := range map[string]string{
				"franja": main[lay.bannerH+lay.topH+lay.vizH-1],
				"ctrl+t": string([]rune(now[len(now)-2])[1 : w-1]),
			} {
				trimmed := strings.TrimRight(row, " ")
				margin := len(row) - len(trimmed)
				if !strings.HasPrefix(row, " ") || !strings.HasSuffix(trimmed, "█") || margin > 2 || len(strings.Fields(row)) != 1 {
					t.Fatalf("ancho %d, %s: el último grupo no queda solo a la derecha: %q", w, name, row)
				}
			}
		}
	}
}

// El número de bandas del capturador permanece estable al redimensionar:
// cambiar las columnas no debe reiniciar ni truncar la caída suavizada.
func TestVizResizeConservaCaida(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // New no puede lanzar un capturador real.
	m := newLayoutTestModel(240, 30)
	m.vizOn = true
	m.viz = viz.New(0.5, "auto")
	defer m.viz.Close()
	m.Update(vizTickMsg(time.Now()))
	before := append([]float64(nil), m.vizBars...)
	if len(before) != 96 {
		t.Fatalf("%d bandas de análisis, quería 96", len(before))
	}
	m.status.Paused = true
	m.width = 40
	m.Update(vizTickMsg(time.Now()))
	if len(m.vizBars) != len(before) {
		t.Fatalf("redimensionar cambió el número de bandas: %d → %d", len(before), len(m.vizBars))
	}
	for i, v := range m.vizBars {
		if v != before[i]*0.5 {
			t.Fatalf("banda %d perdió su caída al redimensionar: %v → %v", i, before[i], v)
		}
	}
}

// Con color, las celdas llenas son espacios con fondo: el fondo ocupa la
// celda exacta con cualquier fuente, y el glifo █ no (Iosevka en kitty partía
// cada barra de dos celdas en dos barras finas). La punta parcial conserva su
// glifo. Sin color, el fondo sería invisible y vuelve el █.
func TestVizCeldasLlenasPorFondo(t *testing.T) {
	const w, h = 40, 4
	for _, style := range []string{config.VisualizerBars, config.VisualizerContinuous} {
		t.Run(style, func(t *testing.T) {
			conColor(t, termenv.TrueColor)
			m := newLayoutTestModel(w, 28)
			m.cfg.Visualizer.Style = style
			m.vizBars = make([]float64, 96)
			for i := range m.vizBars {
				m.vizBars[i] = 0.6 // 2 filas llenas y una punta ▃ sobre 4
			}
			lay := computeVizLayout(w, style)
			rows := m.vizLines(w, h, lay)
			for r, row := range rows {
				plain := ansi.Strip(row)
				if strings.ContainsRune(plain, '█') {
					t.Fatalf("fila %d dibuja █ en vez de fondo: %q", r, plain)
				}
				if got := ansi.StringWidth(row); got != w {
					t.Fatalf("fila %d mide %d columnas, quería %d", r, got, w)
				}
			}
			for _, r := range []int{2, 3} {
				if !strings.Contains(rows[r], "48;2;") {
					t.Fatalf("fila llena %d sin color de fondo: %q", r, rows[r])
				}
			}
			if !strings.ContainsRune(ansi.Strip(rows[1]), '▃') {
				t.Fatalf("la punta perdió su glifo parcial: %q", ansi.Strip(rows[1]))
			}
			if strings.Contains(rows[1], "48;2;") || strings.TrimSpace(ansi.Strip(rows[0])) != "" {
				t.Fatalf("fondo o glifo fuera de las filas llenas: %q", rows[:2])
			}

			conColor(t, termenv.Ascii)
			for r, row := range m.vizLines(w, h, lay)[2:] {
				if !strings.ContainsRune(row, '█') || strings.Contains(row, "48;") {
					t.Fatalf("sin color, la fila llena %d debe usar █: %q", r+2, row)
				}
			}
		})
	}
}
