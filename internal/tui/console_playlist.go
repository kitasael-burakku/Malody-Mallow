package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"maly/internal/config"
	"maly/internal/i18n"
	"maly/internal/ipc"
	"maly/internal/library"
	"maly/internal/playlist"
	"maly/internal/safetext"
)

// conPlaylist espeja `maly playlist` dentro de la consola: misma gramática y
// mensajes que la CLI (cmd/maly/playlist.go). Opera directo sobre SQLite
// salvo `play` y `save`, que necesitan al demonio; toda mutación pide recargar el árbol
// vía conMsg.reload (las playlists cuelgan de él).
func (m *Model) conPlaylist(args []string) (tea.Model, tea.Cmd) {
	if len(args) == 0 {
		m.conErr(i18n.T("pl.usage"))
		return m, nil
	}
	sub, args := args[0], args[1:]
	st := m.st

	switch sub {
	case "save":
		name, sock, dbPath := strings.Join(args, " "), m.sock, config.DBPath()
		return m, func() tea.Msg {
			n, err := playlist.SaveQueue(sock, dbPath, name)
			if err != nil {
				lines := strings.Split(err.Error(), "\n")
				for i := range lines {
					lines[i] = st.errSt.Render(lines[i])
				}
				return conMsg{lines: lines}
			}
			return conMsg{lines: []string{st.playing.Render(i18n.Tf("pl.queue_saved", safetext.Clean(name), n))}, reload: true}
		}

	case "play":
		if len(args) == 0 {
			m.conErr(i18n.T("pl.usage_play"))
			return m, nil
		}
		return m, m.conReq(ipc.Request{Cmd: "playlist_play", Value: strings.Join(args, " ")})

	case "list":
		return m, m.conLib(false, func(lib *library.Library) ([]string, error) {
			lists, err := lib.Playlists()
			if err != nil {
				return nil, err
			}
			if len(lists) == 0 {
				return []string{st.dim.Render(i18n.T("pl.none"))}, nil
			}
			out := make([]string, 0, len(lists))
			for _, p := range lists {
				out = append(out, st.text.Render(fmt.Sprintf("%s  (%d)", p.Name, p.Tracks)))
			}
			return out, nil
		})

	case "show":
		if len(args) == 0 {
			m.conErr(i18n.T("pl.usage_show"))
			return m, nil
		}
		name := strings.Join(args, " ")
		return m, m.conLib(false, func(lib *library.Library) ([]string, error) {
			tracks, err := lib.PlaylistTracks(name)
			if err != nil {
				return nil, err
			}
			if len(tracks) == 0 {
				return []string{st.dim.Render(i18n.Tf("d.pl_empty", name))}, nil
			}
			out := make([]string, 0, len(tracks))
			for i, t := range tracks {
				out = append(out, st.text.Render(fmt.Sprintf("%3d. %s", i+1, t)))
			}
			return out, nil
		})

	case "create":
		if len(args) == 0 {
			m.conErr(i18n.T("pl.usage_create"))
			return m, nil
		}
		name := strings.Join(args, " ")
		return m, m.conLib(true, func(lib *library.Library) ([]string, error) {
			if err := lib.CreatePlaylist(name); err != nil {
				return nil, err
			}
			return []string{st.playing.Render(i18n.Tf("pl.created", name))}, nil
		})

	case "delete":
		if len(args) == 0 {
			m.conErr(i18n.T("pl.usage_delete"))
			return m, nil
		}
		// No borra: arma la confirmación y la resuelve la línea siguiente
		// (ver la guarda al principio de execConsole). C15/T26 le puso
		// confirmación a este borrado en la CLI y en el panel ctrl+l; la
		// consola quedó sin ella hasta A-04.
		name := strings.Join(args, " ")
		m.conPlConfirm = name
		m.conPrint(m.st.dim.Render(i18n.Tf("pl.delete_confirm_console", name)))
		return m, nil

	case "add":
		if len(args) < 2 {
			m.conErr(i18n.T("pl.usage_add"))
			return m, nil
		}
		// Una consulta por argumento, como la CLI (las comillas las respeta
		// splitArgs, que hace aquí de shell).
		name := args[0]
		queries := args[1:]
		return m, m.conLib(true, func(lib *library.Library) ([]string, error) {
			tracks, missed, err := lib.SearchEach(queries)
			if err != nil {
				return nil, err
			}
			if len(tracks) == 0 {
				return nil, ipc.PlaylistNoTracks(missed)
			}
			ids := make([]int64, len(tracks))
			for i, t := range tracks {
				ids[i] = t.ID
			}
			added, dup, err := lib.AddToPlaylist(name, ids)
			if err != nil {
				// Espejo del `playlist add` de la CLI: el remedio va en la
				// MISMA línea, que acá el error se pinta dentro del panel
				// (hallazgo C26).
				if errors.Is(err, library.ErrPlaylistNotFound) {
					return nil, fmt.Errorf("%w — %s", err, i18n.Tf("pl.add_nf_hint", name))
				}
				return nil, err
			}
			return []string{st.playing.Render(ipc.WithNoMatch("", ipc.PlaylistAdded(added, dup, name), missed))}, nil
		})

	case "remove":
		// La posición es el último argumento; lo demás es el nombre (que
		// puede llevar espacios), como muestra `playlist show <nombre>`.
		if len(args) < 2 {
			m.conErr(i18n.T("pl.usage_remove"))
			return m, nil
		}
		pos, convErr := strconv.Atoi(args[len(args)-1])
		if convErr != nil || pos < 1 {
			m.conErr(i18n.T("pl.usage_remove"))
			return m, nil
		}
		name := strings.Join(args[:len(args)-1], " ")
		return m, m.conLib(true, func(lib *library.Library) ([]string, error) {
			t, err := lib.RemoveFromPlaylist(name, pos)
			if err != nil {
				return nil, err
			}
			return []string{st.playing.Render(i18n.Tf("pl.removed", t, name))}, nil
		})

	case "export":
		if len(args) < 1 || len(args) > 2 {
			m.conErr(i18n.T("pl.usage_export"))
			return m, nil
		}
		name := args[0]
		file := name + ".m3u"
		if len(args) == 2 {
			file = config.ExpandTilde(args[1])
		}
		return m, m.conLib(false, func(lib *library.Library) ([]string, error) {
			// Sin stdin para preguntar dentro de la TUI: un archivo existente
			// no se pisa, como la rama sin terminal de la CLI.
			if _, err := os.Stat(file); err == nil {
				return nil, errors.New(i18n.Tf("pl.export_exists", file))
			}
			n, err := lib.ExportM3U(name, file)
			if err != nil {
				return nil, err
			}
			return []string{st.playing.Render(i18n.Tf("pl.exported", n, name, file))}, nil
		})

	case "import":
		if len(args) < 1 || len(args) > 2 {
			m.conErr(i18n.T("pl.usage_import"))
			return m, nil
		}
		file := config.ExpandTilde(args[0])
		name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
		if len(args) == 2 {
			name = args[1]
		}
		return m, m.conLib(true, func(lib *library.Library) ([]string, error) {
			added, skipped, err := lib.ImportM3U(file, name)
			out := make([]string, 0, len(skipped)+1)
			for _, s := range skipped {
				out = append(out, st.dim.Render(i18n.Tf("pl.import_skip", s)))
			}
			// Las saltadas se muestran aunque el import falle, como la CLI.
			if err != nil {
				return append(out, st.errSt.Render(err.Error())), nil
			}
			return append(out, st.playing.Render(i18n.Tf("pl.imported", name, added, file))), nil
		})

	default:
		m.conErr(i18n.Tf("pl.unknown", sub) + "\n" + i18n.T("pl.usage"))
		return m, nil
	}
}

// conPlaylistDelete borra de verdad. Vive aparte porque quien la llama no es
// el comando sino la confirmación de la línea siguiente.
func (m *Model) conPlaylistDelete(name string) tea.Cmd {
	st := m.st
	return m.conLib(true, func(lib *library.Library) ([]string, error) {
		if err := lib.DeletePlaylist(name); err != nil {
			return nil, err
		}
		return []string{st.playing.Render(i18n.Tf("pl.deleted", name))}, nil
	})
}

// openSaveQueue solo prepara la entrada. La instantánea se toma al ejecutar
// con el nombre escrito, nunca al abrir este acceso desde la TUI.
func (m *Model) openSaveQueue() tea.Cmd {
	cmd := m.openConsole()
	m.conInput.SetValue("playlist save ")
	m.conInput.CursorEnd()
	m.conPreset = m.conInput.Value()
	return cmd
}
