package tui

import (
	"math"
	"testing"
)

// TestNewLogoArt fija el contrato del arte configurable: sin arte se cae al
// MALODY de fábrica (6 líneas), con arte propio las dimensiones lo siguen, y
// todas las filas quedan paddeadas al ancho máximo.
func TestNewLogoArt(t *testing.T) {
	l := newLogo(nil, nil)
	if got := l.artH(); got != 6 {
		t.Errorf("artH de fábrica = %d, quería 6", got)
	}

	l = newLogo(nil, []string{"ab", "abcd", "a"})
	if len(l.cells) != 3 || l.width != 4 {
		t.Fatalf("arte custom: %d líneas ancho %d, quería 3 y 4", len(l.cells), l.width)
	}
	if got, want := l.artH(), 3; got != want {
		t.Errorf("artH custom = %d, quería %d", got, want)
	}
	if got, want := l.artW(), 4; got != want {
		t.Errorf("artW custom = %d, quería %d", got, want)
	}
	for i, row := range l.cells {
		if len(row) != l.width {
			t.Errorf("fila %d sin padding: %d runas, quería %d", i, len(row), l.width)
		}
	}
}

// TestLogoEnergiaNoFinita: una energía NaN (la suma de barras envenenadas)
// acumulaba NaN en energy y phase, y rampIdx indexaba el gradiente con
// int(NaN) = mínimo de int64: pánico al dibujar la barra de título.
func TestLogoEnergiaNoFinita(t *testing.T) {
	for _, e := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		l := newLogo([]string{"#ffffff", "#2c3541"}, nil)
		l.tick(0.5)
		l.tick(e)
		if math.IsNaN(l.energy) || math.IsNaN(l.phase) || math.IsInf(l.phase, 0) {
			t.Fatalf("energía %v envenenó la onda: energy=%v phase=%v", e, l.energy, l.phase)
		}
		l.titleLine(40) // no debe entrar en pánico
	}
	// Barrera del índice, aunque la fase llegue rota por otro camino.
	l := newLogo([]string{"#ffffff", "#2c3541"}, nil)
	for _, p := range []float64{math.NaN(), math.Inf(1)} {
		l.phase, l.energy = p, p
		for c, i := range l.rampIdx(40) {
			if i < 0 || i >= logoSteps {
				t.Fatalf("fase %v: índice %d fuera de rango en la columna %d", p, i, c)
			}
		}
	}
}
