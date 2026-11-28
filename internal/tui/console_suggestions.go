package tui

import (
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"

	"maly/internal/commandmeta"
	"maly/internal/i18n"
	"maly/internal/library"
)

// La paleta tiene UNA regla por tecla, y el pie la dice:
//
//   - ↑/↓ (y Tab/Shift+Tab) mueven la selección; sin lista, o recorriendo el
//     historial, ↑/↓ recorren el historial. Ctrl+↑/↓ siempre son historial.
//   - Enter hace lo que anuncia la línea bajo la lista (conAction): ejecuta
//     lo que está listo, completa lo que pide argumentos y explica lo que no
//     está disponible. Lo escrito entero se ejecuta tal cual, como en la CLI.
//   - Esc borra el texto y, con la entrada vacía, cierra.
//
// Al escribir, el primer resultado queda elegido; con la búsqueda vacía no
// hay nada elegido hasta pulsar ↓, así un Enter vacío nunca repite nada.

// conRecentMax acota la sección de recientes del catálogo.
const conRecentMax = 5

// conItem es una fila elegible: una entrada del catálogo o una línea reciente.
type conItem struct {
	entry  commandmeta.Entry
	line   string // reciente: la línea completa; "" = entrada del catálogo
	hits   []int  // runas del nombre que coincidieron con la búsqueda
	reason string // clave i18n de por qué no está disponible; "" = disponible
}

// usage es lo que se escribe: la línea reciente o el uso del comando.
func (it conItem) usage() string {
	if it.line != "" {
		return it.line
	}
	return it.entry.Usage()
}

// conCommandText quita solo el prefijo opcional, nunca interpreta argumentos.
func conCommandText(line string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimLeft(line, " \t"), "maly "))
}

// conNeedsArgs: el comando no hace nada útil sin argumentos. Los opcionales
// se escriben entre corchetes en los dos idiomas ("[on|off]", "[<ruta>]").
func conNeedsArgs(e commandmeta.Entry) bool {
	return e.ArgsKey != "" && !strings.HasPrefix(i18n.T(e.ArgsKey), "[")
}

// conLookup busca solo en lo que la paleta ofrece (sin las entradas CLIOnly).
func conLookup(name string) (commandmeta.Entry, bool) {
	for _, e := range commandmeta.Console() {
		if e.Name == name {
			return e, true
		}
	}
	return commandmeta.Entry{}, false
}

// conLineEntry es el comando de una línea escrita: la coincidencia más larga
// distingue «playlist delete» de «playlist».
func conLineEntry(line string) (commandmeta.Entry, bool) {
	line = conCommandText(line)
	var best commandmeta.Entry
	for _, e := range commandmeta.Console() {
		if (line == e.Name || strings.HasPrefix(line, e.Name+" ")) && len(e.Name) > len(best.Name) {
			best = e
		}
	}
	return best, best.Name != ""
}

// conBrowsing: paleta recién abierta, sin salida ni texto. Es el único
// estado en que las sugerencias ocupan la caja entera como catálogo por
// categorías; al escribir pasan a ser una lista corta encima de la salida.
func (m *Model) conBrowsing() bool {
	return m.conPlConfirm == "" && len(m.conLines) == 0 && conCommandText(m.conInput.Value()) == ""
}

// conItems es la lista elegible para la entrada actual. No consulta DB,
// demonio ni red: se recalcula en cada tecla sobre un catálogo de ~55 filas.
func (m *Model) conItems() []conItem {
	if m.conPlConfirm != "" {
		return nil
	}
	raw := strings.TrimPrefix(strings.TrimLeft(m.conInput.Value(), " \t"), "maly ")
	query := library.Fold(strings.TrimSpace(raw))
	if query == "" {
		return m.conBrowseItems()
	}
	// «playlist␠»: el comando ya está escrito. Un padre enseña sus
	// subcomandos (y a sí mismo si sus argumentos son opcionales, como viz);
	// cualquier otro pasa a argumentos y la lista se aparta.
	if e, ok := conLookup(query); ok && strings.HasSuffix(raw, " ") {
		var out []conItem
		if !conNeedsArgs(e) && len(commandmeta.Subcommands(e.Name)) > 0 {
			out = append(out, m.conEntryItem(e, nil))
		}
		for _, sub := range commandmeta.Console() {
			if strings.HasPrefix(sub.Name, e.Name+" ") {
				out = append(out, m.conEntryItem(sub, nil))
			}
		}
		return out
	}
	return m.conSearch(query)
}

func (m *Model) conEntryItem(e commandmeta.Entry, hits []int) conItem {
	return conItem{entry: e, hits: hits, reason: m.conUnavailable(e.Name)}
}

// conBrowseItems: recientes (de la más nueva a la más vieja, sin repetir)
// y debajo el catálogo entero en el orden de la tabla.
func (m *Model) conBrowseItems() []conItem {
	var out []conItem
	seen := map[string]bool{}
	for i := len(m.conHistory) - 1; i >= 0 && len(out) < conRecentMax; i-- {
		line := strings.TrimSpace(m.conHistory[i])
		if line == "" || seen[line] {
			continue
		}
		seen[line] = true
		it := conItem{line: line}
		if e, ok := conLineEntry(line); ok {
			it.entry, it.reason = e, m.conUnavailable(e.Name)
		}
		out = append(out, it)
	}
	for _, e := range commandmeta.Console() {
		out = append(out, m.conEntryItem(e, nil))
	}
	return out
}

// conSearch ordena por (nivel, desempate, posición en la tabla), así que el
// resultado es determinista. Niveles: 0 nombre exacto · 1 prefijo del nombre
// · 2 cada palabra empieza una palabra del nombre, en orden («pl pl» →
// playlist play) · 3 todas las palabras están en la descripción, en
// cualquiera de los dos idiomas (es el «alias» sin inventar datos:
// «siguiente» encuentra next con la interfaz en inglés) · 4 subsecuencia
// difusa del nombre que empieza en una palabra.
func (m *Model) conSearch(query string) []conItem {
	type ranked struct {
		item       conItem
		tier, sub  int
		tableOrder int
	}
	words := strings.Fields(query)
	first := words[0]
	_, command := commandmeta.Lookup(first)
	argsStarted := command && len(words) > 1
	var found []ranked
	for idx, e := range commandmeta.Console() {
		name := e.Name
		r := ranked{tableOrder: idx}
		switch {
		case name == query:
			r.tier, r.item = 0, m.conEntryItem(e, conRange(0, len(query)))
		case strings.HasPrefix(name, query):
			r.tier, r.item = 1, m.conEntryItem(e, conRange(0, len(query)))
		case argsStarted:
			// Si empezó un comando real con argumentos, solo caben sus
			// subcomandos (por prefijo, arriba): el resto es texto libre.
			continue
		default:
			if hits, ok := conWordPrefixes(name, words); ok {
				r.tier, r.item = 2, m.conEntryItem(e, hits)
				break
			}
			if sub, ok := conDescMatch(e, query, words); ok {
				r.tier, r.sub, r.item = 3, sub, m.conEntryItem(e, conWordHits(name, words))
				break
			}
			if score, hits, ok := conFuzzy(name, query); ok {
				r.tier, r.sub, r.item = 4, -score, m.conEntryItem(e, hits)
				break
			}
			continue
		}
		found = append(found, r)
	}
	sort.SliceStable(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.sub != b.sub {
			return a.sub < b.sub
		}
		return a.tableOrder < b.tableOrder
	})
	out := make([]conItem, len(found))
	for i, r := range found {
		out[i] = r.item
	}
	return out
}

func conRange(from, to int) []int {
	out := make([]int, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

// conWordPrefixes: cada palabra de la búsqueda empieza una palabra del
// nombre, en orden y sin repetir palabra. Los nombres son ASCII.
func conWordPrefixes(name string, words []string) ([]int, bool) {
	var hits []int
	pos := 0
	nameWords := strings.Fields(name)
	offsets := make([]int, len(nameWords))
	off := 0
	for i, w := range nameWords {
		offsets[i] = strings.Index(name[off:], w) + off
		off = offsets[i] + len(w)
	}
	for _, w := range words {
		ok := false
		for ; pos < len(nameWords); pos++ {
			if strings.HasPrefix(nameWords[pos], w) {
				hits = append(hits, conRange(offsets[pos], offsets[pos]+len(w))...)
				pos++
				ok = true
				break
			}
		}
		if !ok {
			return nil, false
		}
	}
	return hits, true
}

// conDescMatch busca todas las palabras en la descripción en/es. El
// desempate prefiere la descripción en el idioma actual que EMPIEZA por la
// búsqueda, luego la que la contiene entera.
func conDescMatch(e commandmeta.Entry, query string, words []string) (int, bool) {
	cur := library.Fold(i18n.T(e.DescKey))
	hay := e.Name + " " + library.Fold(i18n.TL("en", e.DescKey)) + " " + library.Fold(i18n.TL("es", e.DescKey))
	for _, w := range words {
		if !strings.Contains(hay, w) {
			return 0, false
		}
	}
	switch {
	case strings.HasPrefix(cur, query):
		return 0, true
	case strings.Contains(cur, query):
		return 1, true
	}
	return 2, true
}

// conWordHits resalta las palabras de la búsqueda que aparecen en el nombre.
func conWordHits(name string, words []string) []int {
	var hits []int
	for _, w := range words {
		if i := strings.Index(name, w); i >= 0 {
			hits = append(hits, conRange(i, i+len(w))...)
		}
	}
	return hits
}

// conFuzzy reutiliza el buscador difuso del selector (sahilm/fuzzy) sobre la
// búsqueda sin espacios. Exige dos letras y que la primera abra una palabra:
// sin eso, «e» o «ay» casarían con medio catálogo.
func conFuzzy(name, query string) (int, []int, bool) {
	q := strings.ReplaceAll(query, " ", "")
	if len([]rune(q)) < 2 {
		return 0, nil, false
	}
	matches := fuzzy.Find(q, []string{name})
	if len(matches) == 0 || len(matches[0].MatchedIndexes) == 0 {
		return 0, nil, false
	}
	at := matches[0].MatchedIndexes[0]
	if at != 0 && name[at-1] != ' ' {
		return 0, nil, false
	}
	return matches[0].Score, matches[0].MatchedIndexes, true
}

// conCursor es la fila elegida de una lista de n items, o -1. La selección
// guardada solo vale para el texto con el que se eligió: escribir (o que un
// test cambie la entrada) vuelve a la elección por defecto sin que cada
// camino de edición tenga que acordarse de limpiarla.
func (m *Model) conCursor(n int) int {
	if n == 0 {
		return -1
	}
	if m.conSelOn && m.conSelFor == m.conInput.Value() {
		return min(max(m.conSel, 0), n-1)
	}
	if conCommandText(m.conInput.Value()) == "" {
		return -1
	}
	return 0
}

// conMoved: la selección actual la eligió el usuario con las flechas.
func (m *Model) conMoved() bool {
	return m.conSelOn && m.conSelFor == m.conInput.Value()
}

// conMove mueve la selección sin dar la vuelta. Devuelve false si no hay
// lista que mover (o ↑ sin nada elegido), para que ↑/↓ caigan al historial.
func (m *Model) conMove(delta int) bool {
	items := m.conItems()
	cur := m.conCursor(len(items))
	if len(items) == 0 || (cur < 0 && delta < 0) {
		return false
	}
	next := cur + delta
	if cur < 0 {
		next = 0
	}
	if next < 0 {
		if conCommandText(m.conInput.Value()) == "" {
			m.conSelOn = false // en el catálogo, ↑ desde la primera suelta la selección
			return true
		}
		next = 0
	}
	m.conSel, m.conSelFor, m.conSelOn = min(next, len(items)-1), m.conInput.Value(), true
	return true
}

// conAct es lo que hará Enter; la misma decisión dibuja la línea que lo anuncia.
type conAct int

const (
	conActTyped conAct = iota // ejecutar lo escrito
	conActRun                 // ejecutar la línea de la selección
	conActFill                // completar la entrada con la selección
	conActOff                 // no disponible: explicar y no hacer nada
)

// conAction decide Enter. text es la línea a ejecutar o rellenar, o la clave
// del motivo si no está disponible.
func (m *Model) conAction() (conAct, string, conItem) {
	items := m.conItems()
	cur := m.conCursor(len(items))
	if cur < 0 {
		return conActTyped, "", conItem{}
	}
	it := items[cur]
	if it.line != "" {
		switch {
		case it.reason != "":
			return conActOff, it.reason, it
		case it.entry.Confirm:
			return conActFill, it.line, it
		}
		return conActRun, it.line, it
	}
	e := it.entry
	raw := strings.TrimLeft(m.conInput.Value(), " \t")
	typed := !m.conMoved() && conCommandText(raw) == e.Name && !strings.HasSuffix(raw, " ")
	switch {
	case typed && !conNeedsArgs(e):
		// Escrito entero: se ejecuta tal cual, como desde la CLI, aunque la
		// lista lo marque no disponible — el demonio da su propio mensaje.
		return conActTyped, e.Name, it
	case it.reason != "":
		return conActOff, it.reason, it
	case conNeedsArgs(e):
		return conActFill, e.Name + " ", it
	case e.Confirm:
		return conActFill, e.Name, it
	}
	return conActRun, e.Name, it
}

// conFill deja text en la entrada (conservando el prefijo «maly ») para que
// el usuario lo complete o lo confirme con otro Enter.
func (m *Model) conFill(text string) {
	if strings.HasPrefix(strings.TrimLeft(m.conInput.Value(), " \t"), "maly ") {
		text = "maly " + text
	}
	m.conInput.SetValue(text)
	m.conInput.CursorEnd()
	m.conSelOn = false
	m.conHistIdx = len(m.conHistory)
}

// conContext muestra la gramática durante la edición, incluso si una comilla
// todavía está abierta. La coincidencia más larga distingue playlist delete.
func (m *Model) conContext() (commandmeta.Entry, bool) {
	return conLineEntry(m.conInput.Value())
}

// conRow es una fila de la ventana de sugerencias: cabecera (head != "") o
// item (índice en conItems).
type conRow struct {
	head string
	item int
}

// conWindow elige qué filas caben en budget dejando visible target. Si no
// cabe todo, reserva una fila arriba y/o abajo para el indicador «↑/↓ N».
func conWindow(total, target, budget int) (start, end int) {
	if total <= budget {
		return 0, total
	}
	if budget < 3 { // sin sitio para indicadores
		start = max(0, min(target-budget+1, total-budget))
		return start, start + budget
	}
	if target < budget-1 {
		return 0, budget - 1
	}
	if target >= total-(budget-1) {
		return total - (budget - 1), total
	}
	return target + 1 - (budget - 2), target + 1
}

// conSuggestionLines dibuja como mucho budget filas y devuelve también la
// etiqueta del borde (cuántos resultados, o cuál está elegido).
func (m *Model) conSuggestionLines(width, budget int) ([]string, string) {
	if m.conPlConfirm != "" || budget <= 0 {
		return nil, ""
	}
	items := m.conItems()
	cur := m.conCursor(len(items))
	browse := conCommandText(m.conInput.Value()) == ""
	if len(items) == 0 || (browse && len(m.conLines) > 0 && cur < 0) {
		if e, ok := m.conContext(); ok {
			return []string{m.st.dim.Render(conFit(e.Usage(), width))}, ""
		}
		if !browse && len(items) == 0 {
			return styledLines(i18n.T("con.no_matches"), width, min(2, budget), m.st.dim), i18n.Tf("con.count", 0)
		}
		return nil, ""
	}
	label := i18n.Tf("con.count", len(items))
	if len(items) == 1 {
		label = i18n.T("con.count_one")
	}
	if cur >= 0 {
		label = i18n.Tf("con.pos", cur+1, len(items))
	}
	usageW, wide := conColumns(width)
	keyW := m.conKeyColumn()
	// Bajo la lista: la descripción entera si en su fila no cabe, y qué hará
	// Enter. Nunca se repite lo que ya se lee completo: una fila no
	// disponible ya dice su motivo, así que abajo va lo que el comando HACE.
	// La cola nunca deja la lista con menos de dos filas: Enter + separador
	// van primero y la descripción se lleva lo que sobre (hasta dos filas).
	var tail []string
	if room := budget - 2; cur >= 0 && room >= 2 {
		descRows := min(2, room-2)
		it := items[cur]
		desc := m.conItemDesc(it)
		col := usageW
		if browse {
			col = m.conGroupColumnOf(it, usageW)
		}
		_, descW, _ := m.conRowLayout(it, width, col, keyW, wide)
		switch {
		case it.reason != "" && it.entry.DescKey != "":
			tail = styledLines(i18n.T(it.entry.DescKey), width, descRows, m.st.dim)
			if descW == 0 { // compacto: el motivo no se ve en la fila
				tail = append(tail, m.conEnterLine(width))
			}
		case desc != "" && lipgloss.Width(desc) > descW:
			tail = styledLines(desc, width, descRows, m.st.text)
			fallthrough
		default:
			tail = append(tail, m.conEnterLine(width))
		}
		budget -= len(tail) + 1
		tail = append([]string{""}, tail...)
	}
	var rows []conRow
	group := ""
	for i, it := range items {
		if browse {
			g := it.entry.Group
			if it.line != "" {
				g = "con.recent"
			}
			if g != group {
				group = g
				rows = append(rows, conRow{head: g, item: -1})
			}
		}
		rows = append(rows, conRow{item: i})
	}
	target := 0
	for j, r := range rows {
		if r.item == max(0, cur) {
			target = j
			break
		}
	}
	start, end := conWindow(len(rows), target, budget)
	// Sin sitio para el indicador, la categoría de la primera fila visible
	// se mantiene arriba igualmente: gasta una fila, pero orienta.
	sticky := ""
	if browse && budget == 2 && start > 0 && rows[start].head == "" {
		start = max(0, target-(budget-2))
		end = start + budget - 1
		if rows[start].head == "" {
			sticky = m.conGroupOf(items[rows[start].item])
		}
	}
	countItems := func(rs []conRow) int {
		n := 0
		for _, r := range rs {
			if r.head == "" {
				n++
			}
		}
		return n
	}
	var lines []string
	if sticky != "" {
		lines = append(lines, m.conHeading(sticky, width))
	}
	if start > 0 && budget >= 3 {
		more := i18n.Tf("con.more_up", countItems(rows[:start]))
		if r := rows[start]; browse && r.head == "" {
			// La categoría de la primera fila visible sigue a la vista.
			lines = append(lines, m.conHeadingRight(m.conGroupOf(items[r.item]), more, width))
		} else {
			lines = append(lines, m.st.dim.Render(padTo("  "+more, width)))
		}
	}
	for j := start; j < end; j++ {
		r := rows[j]
		if r.head != "" {
			if j == end-1 {
				break // una categoría sin ninguna entrada debajo
			}
			lines = append(lines, m.conHeading(r.head, width))
			continue
		}
		it := items[r.item]
		col := usageW
		if browse {
			col = m.conGroupColumnOf(it, usageW)
		}
		lines = append(lines, m.conItemRow(it, width, col, keyW, wide, r.item == cur))
	}
	if end < len(rows) && budget >= 3 {
		lines = append(lines, m.st.dim.Render(padTo("  "+i18n.Tf("con.more_down", countItems(rows[end:])), width)))
	}
	return append(lines, tail...), label
}

// conGroupOf es la cabecera bajo la que se ve un item en el catálogo.
func (m *Model) conGroupOf(it conItem) string {
	if it.line != "" {
		return "con.recent"
	}
	return it.entry.Group
}

// conGroupColumnOf es la columna de uso bajo su cabecera: los recientes se
// alinean entre sí, el resto con su categoría.
func (m *Model) conGroupColumnOf(it conItem, usageW int) int {
	if it.line == "" {
		return conGroupColumn(it.entry.Group, usageW)
	}
	w := 0
	for _, r := range m.conBrowseItems() {
		if r.line == "" {
			break
		}
		w = max(w, lipgloss.Width(r.line))
	}
	return min(w, usageW)
}

// conItemDesc es lo que se lee junto al uso: la descripción, o el motivo si
// no está disponible.
func (m *Model) conItemDesc(it conItem) string {
	if it.reason != "" {
		return i18n.Tf("con.enter_off", i18n.T(it.reason))
	}
	if it.entry.DescKey == "" {
		return ""
	}
	return i18n.T(it.entry.DescKey)
}

// conEnterLine anuncia qué hará Enter con la selección.
func (m *Model) conEnterLine(w int) string {
	act, text, it := m.conAction()
	switch act {
	case conActOff:
		return m.st.dim.Render(conFit(i18n.Tf("con.enter_off", i18n.T(text)), w))
	case conActFill:
		shown := text
		if it.line == "" && conNeedsArgs(it.entry) {
			shown = it.entry.Usage()
		}
		return m.conEnterHint(i18n.Tf("con.enter_fill", shown), w)
	}
	if text == "" {
		text = conCommandText(m.conInput.Value())
	}
	return m.conEnterHint(i18n.Tf("con.enter_run", text), w)
}

// conEnterHint pinta «enter» como tecla y el resto atenuado, en una fila.
func (m *Model) conEnterHint(s string, w int) string {
	s = conFit(s, w)
	key, rest, _ := strings.Cut(s, " ")
	out := m.st.accent.Bold(true).Render(key)
	if rest != "" {
		out += " " + m.st.dim.Render(rest)
	}
	return out
}
