package tui

// conUnavailable dice si elegir name de la lista no tendría efecto ahora
// mismo, y por qué (clave i18n; "" = disponible). Solo se apaga lo que el
// demonio rechazaría con certeza: toggle sin pista NO está, porque reanuda la
// sesión guardada, y stop sin pista es inocuo. Sin estado (demonio aún sin
// contestar o caído) no se adivina nada: todo queda disponible y el demonio
// responde con su propio mensaje.
//
// Es una guarda de la LISTA, no del despacho: un comando escrito entero sigue
// llegando al demonio tal cual, igual que desde la CLI.
func (m *Model) conUnavailable(name string) string {
	if name == "cls" {
		if len(m.conLines) == 0 {
			return "con.off_output"
		}
		return ""
	}
	s := m.status
	if s == nil {
		return ""
	}
	switch name {
	case "pause", "seek":
		if s.Track == nil {
			return "con.off_track"
		}
	case "next", "prev", "jump", "move", "remove", "clear", "playlist save":
		if s.QueueLen == 0 {
			return "con.queue_empty"
		}
	case "undo":
		if s.UndoToken == "" {
			return "con.off_undo"
		}
	}
	return ""
}
