<div align="center">

# Malody Mallow

**Un reproductor de música local que vive en tu terminal, al estilo de btop y
lazygit.**

[![versión](https://img.shields.io/github/v/tag/kitasael-burakku/Malody-Mallow?sort=semver&label=versi%C3%B3n&color=blue)](https://github.com/kitasael-burakku/Malody-Mallow/releases)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.25-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![Licencia](https://img.shields.io/badge/Licencia-GPLv3-blue)](LICENSE)
[![CI](https://github.com/kitasael-burakku/Malody-Mallow/actions/workflows/ci.yml/badge.svg)](https://github.com/kitasael-burakku/Malody-Mallow/actions/workflows/ci.yml)
[![AUR](https://img.shields.io/aur/version/maly?label=AUR&logo=archlinux&logoColor=white)](https://aur.archlinux.org/packages/maly)
[![Plataforma](https://img.shields.io/badge/Plataforma-Linux-333333?logo=linux&logoColor=white)](#requisitos-y-compatibilidad)

🇪🇸 [Español](README.md) · 🇬🇧 [English](README.en.md)

<img src="pictures/tui-main.jpg" alt="Malody Mallow: biblioteca, cola y Ahora suena con carátula y letras, sobre la franja del visualizador" width="850"/>

</div>

---

## Qué es Malody Mallow

**Malody Mallow** (`maly`) es un reproductor de música local para tu colección
en disco, pensado para vivir enteramente en la terminal. Todo en un solo
binario en Go, sin runtime ni dependencias de sistema salvo
[mpv](https://mpv.io/):

- Una **TUI** con paneles de biblioteca y cola, carátulas embebidas, letras
  sincronizadas y visualizador de espectro en vivo.
- Un **servicio en segundo plano** (`maly daemon`) que sigue sonando aunque
  cierres la ventana de la terminal, con sesión persistente.
- Una **CLI al estilo `mpc`/`playerctl`** para controlarlo desde cualquier
  terminal o script.
- Integración con el escritorio vía **MPRIS**: `playerctl`, el módulo `mpris`
  de Waybar y las teclas multimedia lo controlan sin configurar nada.

### Por qué usarlo

Si ya vives en la terminal y usas herramientas como btop o lazygit, Malody
Mallow encaja en ese mismo hábito: no hay que abrir una aplicación de
escritorio para poner música, y la reproducción no depende de que la ventana
siga abierta. La biblioteca es tuya —tus archivos, indexados en SQLite local,
sin cuenta ni streaming— y el reproductor habla los mismos protocolos que ya
usa el resto de tu escritorio Linux (MPRIS, D-Bus).

### En qué se diferencia

- **Gapless de verdad**, incluso con shuffle, repeat one o al saltar un
  archivo dañado — no es solo "sin pausas audibles", es la pista siguiente
  ya cargada en mpv antes de que la actual termine.
- **La sesión sobrevive**: cola, volumen, shuffle/repeat y posición de
  reproducción se restauran si reinicias el servicio.
- **Carátula como imagen real** en terminales con protocolo gráfico de kitty
  (detectado solo), con relleno automático en half-blocks en cualquier otro
  terminal truecolor.
- **Bilingüe de fábrica** (inglés/español), con autodetección del idioma del
  sistema en el primer arranque.
- **`maly get`**: baja audio con yt-dlp directo a tu biblioteca y la
  reindexa — la misma filosofía de lazygit de coordinar herramientas
  externas en vez de reimplementarlas. Con `ctrl+g` eliges entre los
  resultados desde la propia TUI, en vez de bajar el primero a ciegas.

---

## Lo esencial

- Reproduce MP3, FLAC, OGG, OPUS, M4A y WAV vía mpv.
- Servicio + cliente: la música sigue sonando aunque cierres la TUI.
- Biblioteca SQLite con búsqueda insensible a acentos y mayúsculas.
- Visualizador de espectro en vivo (FFT sobre el monitor de PipeWire/PulseAudio).
- Pantalla "Ahora suena" con carátula, letras sincronizadas (`.lrc` o embebidas) y visualizador.
- Playlists, guardado de cola, reproducción siguiente y deshacer la última eliminación.
- Selector de canciones con consultas por campo y búsqueda difusa; paleta con sugerencias seleccionables.
- Autocompletado de shell dinámico (bash/fish/zsh): completa comandos, títulos reales, playlists y posiciones de cola.

---

## Capturas

Estas capturas corresponden a versiones anteriores; la paleta, la ayuda y
algunos detalles de los paneles han cambiado. Los controles actuales se
describen en [Uso](#uso).

<table>
<tr>
<td width="50%">
<img src="pictures/now-playing.png" alt="Pantalla Ahora Suena con carátula y letras sincronizadas" width="100%"/>
<sub align="center"><b>Ahora suena</b> — carátula, letras y visualizador</sub>
</td>
<td width="50%">
<img src="pictures/command-palette.jpg" alt="Paleta de comandos ctrl+p" width="100%"/>
<sub align="center"><b>Paleta de comandos</b> — consola integrada (ctrl+p)</sub>
</td>
</tr>
<tr>
<td width="50%">
<img src="pictures/song-picker.jpg" alt="Selector de canciones con búsqueda difusa" width="100%"/>
<sub align="center"><b>Selector de canciones</b> — búsqueda difusa (ctrl+o)</sub>
</td>
<td width="50%">
<img src="pictures/desktop-hyprland.png" alt="Malody Mallow integrado en un escritorio Hyprland con Waybar" width="100%"/>
<sub align="center"><b>Integración de escritorio</b> — Waybar + MPRIS en Hyprland</sub>
</td>
</tr>
</table>

---

## Tabla de contenidos

- [Qué es Malody Mallow](#qué-es-malody-mallow)
- [Lo esencial](#lo-esencial)
- [Capturas](#capturas)
- [Por dónde empezar](#por-dónde-empezar)
- [Características](#características)
- [Arquitectura](#arquitectura)
- [Requisitos y compatibilidad](#requisitos-y-compatibilidad)
- [Instalación](#instalación)
- [Primer arranque](#primer-arranque)
- [Uso](#uso)
- [Configuración](#configuración)
- [Solución de problemas](#solución-de-problemas)
- [Estructura del proyecto](#estructura-del-proyecto)
- [Desarrollo](#desarrollo)
- [Estado del proyecto](#estado-del-proyecto)
- [Créditos](#créditos)
- [Licencia](#licencia)

---

## Por dónde empezar

| Si eres... | Empieza por... |
|---|---|
| Usuario nuevo, quieres probarlo ya | [Instalación](#instalación) → [Primer arranque](#primer-arranque) |
| Vienes de mpc/playerctl | [CLI](#cli-estilo-mpc) |
| Quieres integrarlo con tu escritorio (Waybar, teclas multimedia) | [MPRIS](#mpris-playerctl-waybar) |
| Algo no funciona | [Solución de problemas](#solución-de-problemas) — o directo `maly doctor` |
| Quieres entender cómo funciona por dentro | [Arquitectura](#arquitectura) |
| Quieres compilar o contribuir | [Desarrollo](#desarrollo) |

---

## Características

### Reproducción

- **Backend mpv**: MP3, FLAC, OGG, OPUS, M4A, WAV sin esfuerzo.
- **Gapless**: la siguiente pista de la cola se anexa a mpv por adelantado y
  el cambio ocurre sin cortar el audio — también con repeat one, con
  shuffle y al saltar archivos dañados.
- **Servicio + cliente**: la música sigue sonando aunque cierres la TUI (si
  lanzaste `maly daemon` aparte, o si dejaste el servicio systemd activo).
  Control desde cualquier terminal.
- **La sesión sobrevive**: cola, volumen, shuffle/repeat y la pista actual
  con su posición se restauran al reiniciar el servicio — en pausa, listos
  para reanudar con `maly play`.

### Biblioteca

- **SQLite local**: escaneo de tags (artista/álbum/título/año/género),
  búsqueda insensible a acentos y mayúsculas ("aurea" encuentra "Áurea").
- **Duraciones con ffprobe** (opcional): el escaneo tiene una segunda fase
  que rellena duraciones faltantes en paralelo; sin ffprobe se aprenden al
  reproducir cada pista.
- **Playlists**: crear, listar, agregar/quitar pistas, reproducir,
  exportar/importar M3U — desde la CLI, la consola o el panel `ctrl+l`.

### TUI

- **Layout de tres columnas** que se adapta al ancho del terminal:
  biblioteca (ancho fijo), cola (elástica, se queda con todo el espacio
  sobrante) y "Ahora suena" con la carátula y las letras sincronizadas. Por
  debajo de 120 columnas, "Ahora suena" se colapsa a la barra del pie; por
  debajo de 90, queda una sola columna y `tab` cicla entre biblioteca y cola.
  El mínimo es **40 columnas × 12 filas**; por debajo aparece un aviso con
  el tamaño necesario.
- **Paneles de biblioteca y cola** con navegación vim (`h j k l`, `gg`, `G`,
  `ctrl+d`/`ctrl+u`; las flechas también funcionan) y presets de controles
  (`maly controls` → `default` | `vim`).
- **Barra de reproducción con resolución de sub-carácter**: la cabeza avanza
  en octavos de celda, así que el progreso se mueve de forma continua en vez
  de saltar de columna en columna.
- **Títulos limpios**: los sufijos que deja yt-dlp (`(Official Video)`,
  `[Lyric Video]`, `(Video Oficial)`…) y el artista repetido dentro del
  título se ocultan **solo al mostrarlos**. La etiqueta del archivo no se
  toca, así que `maly search` sigue encontrando por el título original.
- **Pantalla "Ahora suena" (`ctrl+t`)**: vista a pantalla completa con la
  carátula embebida renderizada en el terminal, letras sincronizadas con la
  reproducción (sidecar `.lrc` junto al archivo de audio, o embebidas en la
  pista) y la franja del visualizador.
- **Paleta `ctrl+p`**: consola integrada de comandos (`maly next`, `vol +5`,
  `status`, `get`, `playlist`…) con la salida dentro de la propia paleta.
  Una regla por tecla, y el pie la recuerda:
  - **Escribe** para buscar por nombre, por descripción (también en el otro
    idioma: `siguiente` encuentra `next`) o con letras sueltas (`plpl` →
    `playlist play`); las letras que coinciden van subrayadas. El primer
    resultado queda elegido.
  - **↑/↓** (o Tab/Shift+Tab) eligen otro. **Enter** hace lo que anuncia la
    línea bajo la lista: *ejecuta* lo que no necesita nada más (`pau` +
    Enter pausa), *completa* lo que pide argumentos (`vol` → `vol `) y deja
    escribirlos. `clear` y `kill` elegidos de la lista piden un segundo
    Enter. Un comando escrito entero se ejecuta tal cual, como en la CLI.
  - **Esc** borra lo escrito; con la entrada vacía, cierra.
  - Con la búsqueda vacía arriba aparecen los **recientes** de la sesión, y
    debajo el catálogo por categorías con la tecla equivalente de la TUI a la
    derecha (sale de tus `[keys]`). Lo que ahora no tendría efecto (siguiente
    con la cola vacía, deshacer sin nada que deshacer…) sale atenuado con su
    motivo, y Enter lo explica en vez de ejecutarlo.
  - **Ctrl+↑/↓** recorren el historial y recuperan el borrador; ↑/↓ también lo
    hacen cuando no hay lista (por ejemplo, escribiendo argumentos). Las
    comillas agrupan frases. PgUp/PgDn desplazan la salida, Ctrl+Home/End van
    al inicio/final, y Home/End editan la entrada. `playlist delete` sigue
    pidiendo confirmación (Enter vacío cancela); cerrar la paleta la descarta.
    `get pick <búsqueda>` abre el mismo buscador que Ctrl+G antes de descargar.
- **Selector `ctrl+o` / `maly select`**: el mismo lenguaje local de `/`
  sobre toda la biblioteca (`enter` reproduce, `tab` agrega a la cola y
  `ctrl+n` prepara la selección para después de la actual).
- **Panel de playlists `ctrl+l`**: gestiona tus playlists sin salir de la
  TUI, y con `A` mandas la selección de la biblioteca o la cola a una.
- **Buscador de descargas `ctrl+g`**: escribe qué quieres, `enter` busca
  en YouTube y la lista muestra canal y duración de cada resultado;
  `enter` sobre el que elijas lo descarga y la biblioteca se actualiza
  sola.
- **Bilingüe**: interfaz en English/Español; se elige al primer arranque.

### Visualizador

- **FFT en vivo** del monitor de audio de PipeWire/PulseAudio, con
  gradiente de color; las barras siguen la amplitud suavizada (estilo
  CAVA).
- Si no hay capturador disponible, degrada a **animación** en vez de
  fallar. Si pierde una captura que ya había funcionado, la reintenta cada
  15 segundos.

### Descargas (`maly get`)

- Envuelve **yt-dlp** para bajar audio directo a tu biblioteca (MP3 con
  metadata y carátula embebidas) y la reescanea automáticamente.
- `maly get playlist <url> [nombre]` descarga una playlist completa a un
  subdirectorio, con `--no-playlist` como comportamiento por defecto para
  URLs sueltas (para no arrastrar una playlist entera por accidente).
- Soporte para cookies de navegador (`[ytdlp] cookies_from_browser`) para
  contenido que requiere cuenta.
- **`ctrl+g` dentro de la TUI** abre un buscador: escribes, `enter` busca
  en YouTube y eliges entre los resultados antes de descargar. `✓` indica
  un título parecido en tu biblioteca, no que sea la misma grabación; los directos en curso
  y estrenos programados no aparecen. `maly get pick <búsqueda>` es lo
  mismo desde la terminal, sin abrir la TUI. `maly get "una consulta"`
  sigue bajando el primer resultado sin preguntar, que es lo que quieres
  cuando ya sabes qué vas a pedir.

- Tras indexar, la TUI muestra los **archivos de esa descarga**: escribe para
  filtrar, **Tab añade**, **Enter reproduce**, **Ctrl+N prepara para después**
  y **Esc cierra**. También funciona al descargar desde Ctrl+P o crear una
  playlist descargada. Las acciones usan
  la ruta elegida aunque dos archivos tengan el mismo título. La descarga por
  sí sola no inicia reproducción. En la CLI aparecen comandos opcionales con
  las rutas exactas entre comillas.
- Se distinguen archivos nuevos, existentes, descarga vacía y fallo parcial.
  Los archivos conservados se escanean antes de ofrecer acciones. Si falla la
  indexación, la TUI permite **Ctrl+R para reintentar**; la CLI termina con error.
  Un fallo parcial de `get` mantiene su código de error aunque haya archivos
  aprovechables. `get playlist` conserva su aviso de parcial y crea la playlist
  con lo obtenido cuando puede completar el escaneo.

### Integración de escritorio (MPRIS)

- El servicio se anuncia como `org.mpris.MediaPlayer2.maly` en D-Bus —
  `playerctl`, el módulo `mpris` de Waybar y las teclas multimedia del
  escritorio lo ven y controlan sin configurar nada.
- La carátula embebida de la pista se publica como `mpris:artUrl`.

### Shell

- **Autocompletado dinámico** (bash/fish/zsh): TAB completa comandos,
  títulos reales de tu biblioteca, nombres de playlists y posiciones de la
  cola.

---

## Arquitectura

Demonio + clientes hablando por un socket Unix con JSON por línea. El
demonio es el único dueño de mpv, la cola y la biblioteca; la CLI y la TUI
son clientes que le hablan por IPC. Si no hay demonio corriendo, **la TUI
lo embebe en su propio proceso** y muere con ella.

```text
   maly (TUI)         maly next · status        playerctl · Waybar
   maly select         maly play · vol           teclas multimedia
        │                     │                          │
        └──── socket Unix, JSON por línea ────┐          │ D-Bus
                                               ▼          ▼ (sesión)
                        ┌───────────────────────────────────┐
                        │            maly daemon             │
                        │   cola · sesión · biblioteca · MPRIS│
                        └──────┬───────────┬────────────┬────┘
                               │           │             │
                        IPC (JSON)     SQLite (WAL)   pw-record / parec
                               ▼           ▼             ▼
                             mpv       library.db     monitor de audio
                        (reproduce)  (tags, playlists) del sistema (FFT)
```

| Componente | Rol |
|---|---|
| `cmd/maly` | CLI y punto de entrada de la TUI; `commands.go` es la tabla única de comandos (dispatch, ayuda y completions) |
| `internal/daemon` | Dueño de mpv, cola y biblioteca; arranque con flock para reclamar identidad, IPC por socket Unix, sesión persistida en JSON |
| `internal/player` | Wrapper de mpv por su socket IPC propio; gapless por ventana de dos pistas |
| `internal/queue` | Cola con shuffle por permutación y repeat |
| `internal/library` | SQLite (modernc, sin CGo) — tags, búsqueda, playlists |
| `internal/mpris` | Integración MPRIS2 vía D-Bus de sesión (godbus) |
| `internal/viz` | Captura de audio (pw-record/parec) + FFT para el visualizador |
| `internal/tui` | Interfaz Bubble Tea: paneles, consola, pickers, "Ahora suena" |
| `internal/ipc` | Protocolo Request/Response del socket, compartido por CLI, TUI y demonio |

---

## Requisitos y compatibilidad

### Obligatorio

| Requisito | Para qué |
|---|---|
| **Linux** | mpv + MPRIS/D-Bus + PipeWire/PulseAudio son el modelo del proyecto; no está verificado en otros sistemas operativos |
| **[mpv](https://mpv.io/)** | motor de audio — sin él, el demonio y la TUI no arrancan |

### Para compilar desde el código fuente

| Requisito | Detalle |
|---|---|
| **Go ≥ 1.25** | el módulo se llama `maly` a secas (no `github.com/…`), así que **`go install` no funciona** — hay que clonar y compilar |
| **git** | para clonar el repositorio |

### Dependencias opcionales

Malody Mallow arranca y reproduce con solo mpv. Todo lo demás se degrada en
silencio, nunca rompe el arranque:

| Herramienta | Habilita | Sin ella |
|---|---|---|
| **ffprobe** (de ffmpeg) | duraciones en la segunda fase del escaneo | se aprenden al reproducir cada pista; `maly doctor` lo marca como info |
| **yt-dlp** + **ffmpeg** | `maly get` | el comando falla con instrucciones de instalación; nada más se ve afectado |
| **pw-record** (PipeWire) o **parec** (PulseAudio) | visualizador con audio real del sistema | modo animación + un aviso una sola vez; reintenta la captura real cada 15 s, pero **solo si alguna vez llegó a funcionar** |
| **bus de sesión D-Bus** | MPRIS: playerctl, Waybar, teclas multimedia | una línea en stderr al arrancar; el resto del demonio funciona igual |
| **git** | `maly update` y el aviso de nueva versión | error explícito al pedir actualizar; el chequeo de fondo de la TUI calla |
| **curl** | aplicar una actualización con `maly update` | error con la URL del instalador para hacerlo a mano |

`maly doctor` es el diagnóstico automatizado de esta tabla completa —
revísalo antes de reportar un problema.

### Capacidades de terminal

| Capacidad | Requiere | Sin ella |
|---|---|---|
| Carátula como imagen real | terminal kitty (`KITTY_WINDOW_ID` o `TERM` con `kitty`), y **fuera de tmux** | se dibuja en half-blocks (`▀`) |
| Carátula en half-blocks | terminal truecolor | no hay otro nivel de color — no hay modo 256 colores ni monocromo |
| Bajo tmux | — | siempre half-blocks, aunque el terminal detrás sea kitty |

### Audio: PipeWire y PulseAudio

El visualizador captura el **monitor** del sink de salida por defecto —
literalmente el audio que suena en el sistema, no solo el de maly. Prueba
`pw-record` primero y `parec` después (`[visualizer] backend` en el config
fuerza uno de los dos si tienes ambos y el automático elige peor); `parec`
funciona tanto en PulseAudio puro como en PipeWire con `pipewire-pulse`.

### Descargas: yt-dlp y ffmpeg

`maly get` es un envoltorio de yt-dlp — maly no habla con ningún sitio web
directamente. `ffmpeg` lo usa yt-dlp para extraer y convertir a MP3;
`ffprobe` (parte del mismo paquete) lo usa maly para leer duraciones. En
distros que empaquetan un yt-dlp desactualizado (Debian/Ubuntu), el
instalador lo resuelve vía `pipx` en su lugar.

### Integración de escritorio: MPRIS y D-Bus

MPRIS2 corre sobre el bus de sesión de D-Bus; sin él, no hay integración con
`playerctl`, el módulo `mpris` de Waybar ni las teclas multimedia, pero el
demonio funciona exactamente igual para todo lo demás.

---

## Instalación

| Método | Para quién | Se actualiza con | También instala |
|---|---|---|---|
| **Mallow Install** | la mayoría de usuarios | `maly update` | completions de shell + servicio systemd (con confirmación) |
| **AUR** (`maly`) | Arch Linux / CachyOS | tu ayudante de AUR | completions + servicio systemd (sin habilitar) |
| **Compilar a mano** | desarrolladores | `git pull` + `make build` | nada más |

### Rápida: Mallow Install (cualquier distro)

```sh
curl -fsSL https://raw.githubusercontent.com/kitasael-burakku/Malody-Mallow/main/mallow-install.sh | sh
```

Es un wizard interactivo por pantallas: acción (instalar/actualizar/
desinstalar), ámbito (usuario en `~/.local/bin`, o sistema en `/usr/local`
con sudo), fuente (último tag estable, por defecto — o `main` para la rama
de desarrollo) y un checklist de dependencias opcionales. Detecta
automáticamente Go si ya está instalado y con la versión suficiente; si no,
ofrece descargar el oficial de go.dev a `~/.cache/mallow/go`, verificando su
SHA-256 publicado antes de usarlo.

También soporta modo no interactivo con flags:

```sh
./mallow-install.sh --install [--system]      # instala
./mallow-install.sh --update                  # recompila y reinstala
./mallow-install.sh --uninstall               # desinstala
./mallow-install.sh --ref=v1.13.0             # fija un tag/rama exacto
```

`--ref=` tiene prioridad sobre todo lo demás — es lo que usa `maly update`
internamente para reinstalar exactamente el tag anunciado.

Al desinstalar se conservan los servicios personalizados o sin registro de
creación del instalador, incluidos sus overrides. Si usan la copia que se
quita, se paran y deshabilitan antes de borrar el binario. Al reinstalar se
respeta su contenido y se ofrece habilitar de nuevo su autoinicio; sin
terminal puedes hacerlo después con `systemctl --user enable --now maly`.

### Arch Linux (AUR)

```sh
yay -S maly
# o
paru -S maly
```

Compila desde el último tag estable, sin CGo (SQLite es
[modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), puro Go).
Depende solo de `mpv`; yt-dlp, ffmpeg, pipewire y pulseaudio son
`optdepends`. Instala también una unit de systemd `--user`, **sin
habilitarla** — un paquete no debe arrancar servicios por su cuenta.

Ver [`aur.archlinux.org/packages/maly`](https://aur.archlinux.org/packages/maly).

> **Nota:** si usaste alguna vez el instalador y también tienes el paquete
> de AUR, terminarás con dos binarios y dos units de systemd. `maly update`
> detecta el binario empaquetado (vía `/usr/bin` o el canal embebido en
> compilación) y remite al gestor de paquetes en vez de pisarlo, pero
> conviene elegir uno solo.

### A mano

```sh
git clone https://github.com/kitasael-burakku/Malody-Mallow.git
cd Malody-Mallow
make build              # equivalente a: go build -o maly ./cmd/maly
make install             # instala en ~/.local/bin/maly
```

`go build ./...` **no** regenera el binario `./maly` en la raíz — compila
cada paquete a su propio caché sin dejar nada suelto; por eso el `Makefile`
usa `-o maly ./cmd/maly` explícito. Si prefieres no usar `make`, el mismo
par de comandos funciona directo:

```sh
go build -o maly ./cmd/maly
install -Dm755 maly ~/.local/bin/maly
```

<details>
<summary>Dependencias de compilación por distro</summary>

```sh
# Arch / CachyOS
sudo pacman -S go git mpv

# Ubuntu / Debian
sudo apt install golang-go git mpv

# Fedora
sudo dnf install golang git mpv

# openSUSE
sudo zypper install go git mpv

# Void
sudo xbps-install go git mpv
```

Comprueba tu versión de Go con `go version` — necesitas ≥ 1.25. En
distribuciones con un Go más viejo empaquetado, usa
[go.dev/dl/](https://go.dev/dl/) o deja que `mallow-install.sh` te ofrezca
descargarlo aparte, sin tocar el del sistema.

</details>

### Autocompletado (bash / fish / zsh)

El binario genera los scripts él mismo:

```sh
maly completions bash > ~/.local/share/bash-completion/completions/maly
maly completions fish > ~/.config/fish/completions/maly.fish
maly completions zsh  > ~/.local/share/zsh/site-functions/_maly
```

Con `mallow-install.sh` esto es automático: instala completions solo para
los shells que detecta en tu `PATH` (en modo `--system`, instala las tres
igual que hace un paquete). El completado es **dinámico**: TAB sobre `maly
play <TAB>` busca títulos reales de tu biblioteca, no una lista fija — usa
un límite acotado de filas (no la biblioteca entera) para no tardar en
sistemas con decenas de miles de pistas.

---

## Primer arranque

La primera vez que ejecutas cualquier subcomando, maly crea
`~/.config/maly/config.toml` con los valores por defecto (ver
[Configuración](#configuración)) y detecta el idioma del sistema
(`LC_ALL`/`LC_MESSAGES`/`LANG`) solo para esa sesión — no lo persiste hasta
que lo confirmes.

Al abrir la TUI por primera vez (`maly`, sin argumentos):

1. Si no hay demonio corriendo, la TUI embebe uno en su propio proceso.
2. Con `language` sin fijar en el config, aparece un selector de idioma
   (English / Español) — se guarda al elegir.
3. Con la biblioteca vacía, el panel lo dice explícitamente:
   `(biblioteca vacía — ejecuta maly scan)`.

```sh
maly scan      # indexa tu música (music_dir, o la ruta que le pases)
maly           # abre la TUI
```

`music_dir` se resuelve en este orden: la clave `music_dir` del config →
`$XDG_MUSIC_DIR` → `XDG_MUSIC_DIR` de `user-dirs.dirs` → `~/Music`.

**Enlaces simbólicos.** Un archivo enlazado se indexa como cualquier otro,
pero un **directorio** enlazado se salta: el escaneo no sigue enlaces, para no
tener que lidiar con ciclos ni con la misma pista indexada dos veces por dos
rutas. Si tu música vive detrás de un enlace (`~/Music/Discos → /mnt/nas/flac`,
un patrón común), escanea el **destino**:

```sh
maly scan /mnt/nas/flac    # sí
maly scan ~/Music/Discos   # no: apuntar al enlace tampoco lo recorre
```

Las pistas quedan indexadas con su ruta real y funcionan igual. `maly doctor`
avisa si detecta directorios enlazados bajo `music_dir` y te dice cuál es el
destino de cada uno.

---

## Uso

### TUI

| Tecla | Acción |
|---|---|
| `espacio` | play / pausa |
| `n` / `p` | siguiente / anterior |
| `+` / `-` | volumen |
| `←` / `→` | seek |
| `tab` | cambia de panel |
| `enter` | reproduce la selección |
| `a` | agrega a la cola |
| `d` | quita de la cola |
| `K` / `J` | mueve la pista en la cola (arriba/abajo) |
| `/` | filtra el panel activo |
| `h j k l` | navegación vim |
| `gg` / `G` | inicio / fin de la lista |
| `ctrl+d` / `ctrl+u` | media página abajo / arriba |
| `pgup` / `pgdn` · `home` / `end` | página arriba/abajo · inicio / final |
| `s` / `r` | shuffle / repeat |
| `v` | alterna el visualizador |
| `ctrl+t` | pantalla "Ahora suena" (carátula, letras, visualizador) |
| `ctrl+p` | paleta de comandos (consola integrada) |
| `ctrl+o` | selector de canciones (búsqueda difusa) |
| `ctrl+l` | panel de playlists |
| `ctrl+g` | buscador de descargas (elige el resultado antes de bajar) |
| `A` | manda la selección actual a una playlist |
| `ctrl+n` | reproducir después: biblioteca, cola, canciones y archivos descargados; en playlists crea una playlist |
| `u` | deshacer la última eliminación compartida, desde la pantalla principal |
| `ctrl+s` | prepara el guardado de toda la cola como playlist nueva |
| `?` | ayuda completa (todas las teclas, incluidas las remapeadas) |
| `q` | salir |

El pie muestra las teclas configuradas y las acciones del panel activo: Enter
expande o pliega grupos y reproduce pistas. En ventanas estrechas prioriza
ayuda y salida; `?` abre la ayuda agrupada por tareas y desplazable (también
disponible en `maly -h`). Son seis bloques con cabeceras contrastadas y teclas
resaltadas: dos columnas cuando caben y una en ventanas estrechas. Las teclas
siempre reflejan tu preset y configuración. Los selectores indican Esc para cerrarlos.

La paleta envuelve las respuestas largas; PgUp/PgDn y Ctrl+Home/End recorren
la salida completa. Si una descarga falla, conserva el tramo final del
diagnóstico de yt-dlp para poder leer la causa al regresar a la TUI.

Las filas usan `>` para la selección y `▶` para la pista actual; ambos pueden
coincidir y siguen visibles sin color. La ficha de «Ahora suena» muestra hasta
dos líneas de título cuando caben; en ventanas pequeñas conserva metadatos,
progreso, letras y salida antes que la segunda línea.

**El filtro `/`** abre una caja flotante al pie del panel activo y filtra
mientras escribes; `↑`/`↓` (o `ctrl+k`/`ctrl+j`) recorren los resultados sin
salir de ella, `enter` deja el filtro puesto (se ve en el borde del panel) y
`esc` lo quita. Cada palabra tiene que aparecer, y los mejores resultados van
arriba:

| Escribes | Encuentra |
|---|---|
| `hot sum` | pistas con "hot" **y** "sum" en título, artista, álbum o nombre de archivo |
| `htsm` | coincidencia difusa: "**H**o**t** **S**u**m**mer" (desde 3 letras, dentro de un mismo campo) |
| `a:drake` · `al:views` · `t:one` · `f:rip` | solo en el artista · álbum · título · nombre de archivo |
| `-live` · `-a:drake` | excluye las que lo contienen |

Mayúsculas y tildes dan igual (`cafe` encuentra "Café"). **Ctrl+O y
`maly select` usan este mismo lenguaje**, con ejemplos en la entrada vacía y
la ayuda. En ambos selectores, `enter` reproduce y `tab` agrega sin cerrar;
puedes editar el filtro en la propia entrada.

Desde 1.19.8 el selector evalúa cada campo por separado, incluido el nombre de
archivo sin carpeta ni extensión: una coincidencia difusa ya no puede unir
letras del artista con las del título. Las subcadenas puntúan por encima de
las coincidencias difusas; los empates conservan el orden de la biblioteca.
La negación excluye subcadenas, no coincidencias difusas. Esto puede cambiar
los resultados y su orden respecto del selector anterior. Las playlists
conservan su filtro por nombre; `maly search` conserva su búsqueda SQL y
Ctrl+G / `maly get pick` conservan la consulta remota de yt-dlp.

`maly controls vim` cambia tres teclas: `remove→x`, `next→>`, `prev→<` — la
navegación vim de arriba está siempre activa, en cualquier preset.

### CLI (estilo mpc)

**Reproducción** — requieren el servicio corriendo o la TUI abierta:

| Comando | Hace |
|---|---|
| `maly play [<consulta>...]` | reanuda; con consultas busca y reproduce |
| `maly select` | elige una canción con búsqueda difusa y reprodúcela |
| `maly pause` / `toggle` / `stop` | pausa / alterna play-pausa / detiene |
| `maly next` / `prev` | pista siguiente / anterior |
| `maly jump <pos>` | salta a una posición de la cola |
| `maly move <de> <a>` | mueve una pista de la cola a otra posición |
| `maly remove <pos>` | quita una pista de la cola |
| `maly undo` | recupera la última eliminación de cola disponible, sin reiniciar audio |
| `maly add <consulta\|ruta>...` | agrega a la cola (consultas o rutas) |
| `maly playnext <consulta\|ruta>...` | prepara entradas para después de la actual, en orden FIFO |
| `maly queue` | muestra la cola |
| `maly clear` | vacía la cola |
| `maly status` | muestra el estado actual |
| `maly vol <0-100\|+N\|-N>` | fija o ajusta el volumen |
| `maly seek <+N\|-N\|mm:ss>` | cambia la posición |
| `maly shuffle [on\|off]` | alterna o fija shuffle |
| `maly repeat [off\|all\|one]` | alterna o fija el modo repeat |

`play`, `add`, `playnext` y `playlist add` toman **una consulta por argumento**, así que
puedes meter varias canciones de una vez: `maly add Secreto "Otra dimension"`
agrega las dos. Una frase de varias palabras va entre comillas: sin ellas,
`maly add daft punk` busca «daft» y «punk» por separado. Lo que no encuentre
nada se nombra al final y no cancela el resto; las demás se agregan en el
orden en que las escribiste y sin repetir una canción que ya trajo otra
consulta. Si ninguna encuentra pistas, el comando falla; un error de la
biblioteca cancela el lote antes de modificar la cola o la playlist.
`search`, `select` y `get` siguen tomando una sola frase. En la
consola ctrl+p de la TUI funciona igual, con comillas simples o dobles.

**Reproducir después:** `maly playnext "B" "C"` prepara B → C sin cambiar
la pista actual, su posición ni la pausa. Ctrl+N hace lo mismo con la selección
(incluido `maly select`); se puede cambiar con `play_next` en `[keys]`, y los
configs anteriores heredan el default sin reescribirse. La primera pendiente
lleva `[después]` en la cola. Las elecciones pasan antes de shuffle y repeat-one;
al agotarlas vuelve el modo normal (repeat-one repite la última actual).
Una cola vacía o detenida espera a `play` o `next`. Cada petición añade entradas
nuevas: elegir algo que ya está en cola no mueve ni elimina su entrada original.
Las prioridades se guardan al cerrar y se restauran en pausa. `remove` cancela
la entrada retirada, `move` conserva su prioridad, y `clear` o reproducir una
consulta nueva descartan las prioridades anteriores.

**Deshacer una eliminación:** `maly undo` o `undo` en Ctrl+P recupera la
última entrada quitada por cualquier cliente. En la pantalla principal, `u`
(`undo_remove` en `[keys]`) actúa sobre la eliminación que la TUI muestra como
disponible. Si otro cliente la sustituyó, falla con explicación y conserva
la nueva. No hay temporizador: caduca al añadir, reordenar, vaciar o reemplazar
la cola, cambiar de pista, detener, ajustar repeat/cambiar shuffle o reiniciar
el demonio. Otra eliminación sustituye la anterior. Pausa, reanudación de la
misma pista, volumen, seek, filtros y actualizaciones de duración la conservan.
Solo recupera contenido: quitar la actual ya eligió otra, y deshacer no vuelve
a la anterior; recuperar la única entrada tampoco arranca audio. Conserva
su lugar en shuffle y, si era pendiente, su prioridad FIFO. No hay rehacer
ni historial, y reiniciar el demonio descarta la recuperación disponible.

**Biblioteca** — funcionan sin el servicio (salvo `playlist play` y `playlist save`):

| Comando | Hace |
|---|---|
| `maly scan [<ruta>]` | (re)escanea la biblioteca de música |
| `maly search <consulta>` | busca por título/artista/álbum |
| `maly get <url\|consulta>` | descarga audio con yt-dlp a la biblioteca |
| `maly get pick <búsqueda>` | busca y te deja elegir el resultado antes de descargar |
| `maly get playlist <url> [nombre]` | descarga una playlist completa a un subdirectorio |
| `maly playlist <sub> [args]` | gestiona playlists — ver tabla abajo |

Subcomandos de `maly playlist`:

| Subcomando | Args | Necesita servicio |
|---|---|---|
| `list` | — | no |
| `show <nombre>` | nombre | no |
| `create <nombre>` | nombre | no |
| `delete <nombre>` | nombre (pide confirmación en terminal interactiva) | no |
| `add <nombre> <consulta>...` | nombre, una consulta por argumento | no |
| `remove <nombre> <pos>` | nombre, posición | no |
| `export <nombre> [archivo]` | nombre, archivo opcional (default `<nombre>.m3u`) | no |
| `import <archivo> [nombre]` | archivo, nombre opcional | no |
| `play <nombre>` | nombre | **sí** |
| `save <nombre>` | nombre de una playlist nueva; guarda toda la cola | **sí** |

`maly playlist save "Mi cola"` guarda una foto de **toda** la cola en su
orden normal, con repeticiones, sin cambiar reproducción ni posición. El filtro
y shuffle no alteran lo guardado. Requiere un nombre nuevo; una cola vacía,
un nombre ocupado o una pista sin indexar cancelan todo, sin playlist parcial.
Si falta una pista, escanea su carpeta con `maly scan <carpeta>` y reintenta.
En la consola Ctrl+P se usa `playlist save "Mi cola"`; Ctrl+S abre esa entrada
preparada para escribir el nombre. El guardado ocurre al pulsar Enter, no al
abrirla. Escape cancela y vuelve a la pantalla principal. Puedes reasignar
`save_queue` en `[keys]`; un config anterior hereda Ctrl+S sin reescribirse.

**Otros** — no necesitan servicio:

| Comando | Hace |
|---|---|
| `maly controls [<preset>]` | muestra o cambia el esquema de controles |
| `maly logo [hex… \| default]` | muestra o cambia los colores del banner |
| `maly lang [en\|es]`, `-l` | cambia el idioma de la interfaz |
| `maly info` | muestra rutas, versiones y tamaño de la biblioteca |
| `maly doctor` | revisa que esté todo lo que maly necesita |
| `maly config` | muestra la configuración efectiva (defaults + preset + `[keys]`) |
| `maly update` | busca una versión nueva y actualiza maly |
| `maly kill` | apaga el servicio |
| `maly completions <shell>` | imprime el script de autocompletado |
| `maly version`, `-v` | muestra la versión (y la del servicio si corre) |
| `maly help`, `-h` | muestra la ayuda |

```sh
maly play luna
maly add Secreto "Otra dimension"
maly jump 3
maly move 3 1
maly vol +10
maly seek 1:23
maly shuffle on
maly playlist add favs luna
maly playlist export favs
maly get "aurora runaway"
maly get pick "aurora runaway"
maly get playlist https://youtube.com/playlist?list=... favs
```

### Servicio systemd --user

Para que maly siga sonando sin depender de una terminal abierta, instala el
servicio de usuario (`mallow-install.sh` lo ofrece automáticamente en modo
usuario) o créalo a mano:

<details>
<summary>Ver la unit completa (<code>~/.config/systemd/user/maly.service</code>)</summary>

```ini
[Unit]
Description=Maly Music Daemon
StartLimitIntervalSec=30
StartLimitBurst=3

[Service]
Type=simple
ExecStart=%h/.local/bin/maly daemon
Restart=on-failure
RestartSec=2

# Hardening: maly solo habla por sockets Unix (su propio IPC, el de mpv, y
# D-Bus de sesión para MPRIS) y no necesita nada más. SIN ProtectHome:
# music_dir puede vivir fuera de $HOME (un disco externo), y esa clave lo
# bloquearía enterito.
#
# RuntimeDirectory=/ConfigurationDirectory= (no ReadWritePaths a mano para
# estos dos) son la forma correcta de darle acceso a $XDG_RUNTIME_DIR/maly
# y $XDG_CONFIG_HOME/maly bajo ProtectSystem=strict: systemd las CREA antes
# de arrancar el proceso y quedan exceptuadas del resto solo lectura solas.
# La primera versión de este hardening usaba ReadWritePaths=%t/maly a mano,
# que EXIGE que la ruta ya exista al armar el namespace — funcionaba en
# caliente (el runtime dir ya estaba de una corrida previa) pero rompía en
# un boot limpio, con /run/user/$UID/maly recién vacío todavía:
# "Failed to set up mount namespacing: ...: No such file or directory",
# status=226/NAMESPACE (encontrado en producción, no en la verificación
# original — la unit de prueba de entonces tenía por casualidad un
# directorio padre más amplio ya creado que lo enmascaró).
#
# $XDG_DATA_HOME (biblioteca/sesión) no tiene una directiva de systemd
# dedicada (solo cubre RUNTIME/CONFIGURATION/STATE/CACHE, y STATE apunta a
# $XDG_STATE_HOME, no a $XDG_DATA_HOME), así que sigue yendo a mano — pero
# con "-" al principio, que systemd documenta explícitamente para esto: si
# la ruta no existe todavía, se ignora en vez de abortar el arranque.
NoNewPrivileges=yes
ProtectSystem=strict
RuntimeDirectory=maly
RuntimeDirectoryMode=0700
ConfigurationDirectory=maly
ConfigurationDirectoryMode=0700
ReadWritePaths=-%h/.local/share/maly
PrivateTmp=yes
RestrictAddressFamilies=AF_UNIX
RestrictNamespaces=yes
LockPersonality=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectKernelLogs=yes
ProtectControlGroups=yes
ProtectClock=yes
ProtectHostname=yes

[Install]
WantedBy=default.target
```

</details>

```sh
systemctl --user daemon-reload
systemctl --user enable --now maly
```

`default.target` (en vez de `graphical-session.target`) es intencional: lo
alcanza cualquier sesión de `systemd --user`, sin depender de que el
compositor lo active (Hyprland y otros WMs minimalistas no lo hacen por
defecto). maly no necesita nada gráfico — mpv corre con `--no-video`, MPRIS
es solo D-Bus.

> Si reinstalas o actualizas con el servicio corriendo, reinícialo con
> `systemctl --user restart maly` (o `maly kill` si no usas systemd) para
> que tome el binario nuevo.

### MPRIS (playerctl, Waybar…)

Con el servicio corriendo, aparece en el bus de sesión como
`org.mpris.MediaPlayer2.maly`:

```sh
playerctl -p maly play-pause
playerctl -p maly metadata
```

Waybar, con el módulo `mpris` de nwg-piotr, lo detecta sin configuración
adicional. Las teclas multimedia del escritorio (Hyprland, GNOME, KDE…)
también lo controlan directo, siempre que haya un manejador MPRIS activo
(en Hyprland, por ejemplo, vía `bindl` a `playerctl`).

---

## Configuración

Archivo: `${XDG_CONFIG_HOME:-~/.config}/maly/config.toml`, creado
automáticamente (con permisos `0600`) en el primer arranque de cualquier
subcomando. `maly config` muestra siempre la configuración **efectiva**
(defaults ← preset de `controls` ← tu `[keys]`).

| Clave | Tipo | Default | Qué hace |
|---|---|---|---|
| `music_dir` | string | resuelto automáticamente (`~/Music` u origen XDG) | raíz de tu biblioteca |
| `language` | string | `""` | `""` = preguntar al abrir la TUI; `"en"` \| `"es"` |
| `controls` | string | `"default"` | esquema de teclas: `default` \| `vim` |
| `update_check` | bool | `true` | la TUI avisa si hay una versión nueva |
| `scan_durations` | bool | `true` | rellenar duraciones faltantes con ffprobe al escanear |

`[theme]`:

| Clave | Default | Qué hace |
|---|---|---|
| `transparent` | `true` | sin fondo propio; usa el del terminal |
| `accent` | `#7ab8b8` | color de acento: panel enfocado, cursor |
| `border` | `#3a4448` | reglas y separadores |
| `text` | `#d4dadb` | texto principal |
| `dim` | `#849296` | texto secundario |
| `playing` | `#cc8072` | resalte de la pista en reproducción |
| `error` | `#c96f60` | texto de error (consola, flashes) |
| `accent_dim` | derivado de `accent` | borde de los paneles sin foco |
| `surface` | derivado de `accent` | fondo de la fila seleccionada |
| `progress_low` / `progress_high` | derivados de `accent` | gradiente de la barra de reproducción |
| `progress_shadow` | derivado de `accent` | sombra bajo la barra (solo donde hay altura) |
| `banner` | `"splash"` | arte ASCII: `splash` (al arrancar) \| `titlebar` (una fila) \| `off` |
| `logo` | `["#7ab8b8", "#8098a8", "#b85c50"]` | paradas del gradiente del banner (2 a 8) |

Los defaults son para fondo oscuro: en `#171e22`, el texto secundario
`#849296` da 5,25:1 y la pista actual `#cc8072`, 5,54:1. **Actualizar no
reescribe colores guardados en configs existentes.** Para adoptar estos dos
valores, cambia `dim` y `playing` en tu sección `[theme]`. No se detecta ni
se cambia automáticamente el fondo del terminal.

Para un fondo claro de referencia `#f5f5f5`, esta combinación mantiene la
familia de colores y supera 4,5:1 en texto, ayudas, acentos, pista actual y
errores (no es una garantía para fondos transparentes o personalizados):

```toml
[theme]
text = "#253035"
dim = "#506369"
accent = "#286565"
playing = "#9b4337"
error = "#9b4337"
surface = "#dce8e8"
border = "#acbabc"
accent_dim = "#5d7a7a"
```

Las cinco claves **derivadas** se calculan a partir de `accent` mientras no
las escribas: cambiás `accent` y bordes, selección y barra de reproducción lo
acompañan sin tocar nada más. Si preferís fijar alguna a mano, escribila y
manda la tuya.

`[visualizer]`:

| Clave | Default | Qué hace |
|---|---|---|
| `enabled` | `true` | activa el visualizador |
| `style` | `"bars"` | `bars` (barras separadas) \| `continuous` (franja continua anterior) |
| `color_low` / `color_high` | `#7ab8b8` / `#b85c50` | gradiente de las barras |
| `bars_gravity` | `0.92` | suavizado de caída de las barras |
| `backend` | `"auto"` | `auto` (prueba pw-record, luego parec) \| `pipewire` \| `pulse` |

También podés elegirlo directamente en `~/.config/maly/config.toml`: dentro
de `[visualizer]`, usá `style = "continuous"` para la franja anterior o
`style = "bars"` para las barras separadas y reabrí la TUI. Si ya tenés un
config personalizado, basta con añadir esa línea; no reemplaces el archivo.
En una instalación limpia la línea se genera automáticamente.

En la consola Ctrl+P, `viz continuous` recupera la franja anterior y `viz bars`
elige las barras separadas. La elección se aplica en vivo y se guarda para
la siguiente apertura; no cambia si está encendido o apagado. `viz` sin
argumentos sigue alternando el encendido en la sesión actual. Los configs
existentes no necesitan añadir la clave: si falta o es inválida se usa `bars`.

`[lyrics]`:

| Clave | Default | Qué hace |
|---|---|---|
| `shimmer` | `false` | una onda luminosa recorre la línea vigente de las letras sincronizadas |
| `shimmer_sweep` | `2.4` | segundos que tarda en cruzar la línea (0.8–10); entre pasadas descansa 0.8 s |
| `shimmer_intensity` | `0.35` | brillo de la onda, de `0` (nada) a `1` (el color de la onda entero) |
| `shimmer_fps` | `20` | cuadros por segundo de la onda (5–30) |
| `shimmer_color` | automático | color de la onda (`#rrggbb`). Sin la clave usa `text`; si `text` casi no se distingue de `accent` (p. ej. accent blanco), el color vivo del tema que más contraste: `progress_low`, `progress_high` o `playing` |

La onda solo corre con música sonando y las letras a la vista; en pausa, sin
sincronía o sin color (`NO_COLOR`) la línea vigente queda en su negrita de
siempre. No mueve el texto: solo cambia su color. Apagada, la línea conserva su
«respiración» habitual. Los configs existentes no necesitan la sección.

En la consola Ctrl+P, `shimmer` la enciende o apaga y `shimmer on|off` la fija;
el cambio se aplica en vivo y se guarda en `[lyrics]` (si tu config no tiene la
sección, se añade al final sin tocar el resto).

`[ytdlp]`:

| Clave | Default | Qué hace |
|---|---|---|
| `cookies_from_browser` | `""` | pasa tal cual a `--cookies-from-browser` de yt-dlp; vacío = sin flag. Acepta `navegador:perfil` |

`[keys]` remapea cualquier acción a una tecla de Bubble Tea (defaults en
[Uso → TUI](#tui)); junto al config, un `logo.txt` opcional reemplaza el
arte ASCII del banner (los colores siguen viniendo de `[theme] logo`).

<details>
<summary>Ver el <code>config.toml</code> generado por defecto</summary>

```toml
music_dir = "~/Music"
language = ""             # "" = preguntar al abrir la TUI; "en" | "es"
controls = "default"      # esquema de teclas: default | vim (maly controls)
update_check = true       # la TUI avisa si hay versión nueva (maly update)
scan_durations = true     # al escanear, leer con ffprobe las duraciones que falten (si no está, se salta)

[theme]
transparent = true        # sin fondo; usar el del terminal
accent = "#7ab8b8"        # teal del logo: panel enfocado, cursor, acentos
border = "#3a4448"
text = "#d4dadb"
dim = "#849296"
playing = "#cc8072"       # terracota del logo: la pista que está sonando
error = "#c96f60"         # texto de error (consola, flashes)
# Estos cinco se DERIVAN de accent mientras sigan comentados: cambiá accent y
# el resto de la UI lo acompaña sin tocar nada más. Descomentá el que quieras
# fijar a mano (los valores de ejemplo son los que salen del accent de arriba).
# accent_dim = "#4c7373"      # borde de los paneles SIN foco
# surface = "#1c2225"         # fondo de la fila seleccionada
# progress_low = "#4c7373"    # barra de reproducción: arranque del gradiente
# progress_high = "#7ab8b8"   # barra de reproducción: cabeza
# progress_shadow = "#2e4545" # sombra bajo la barra
banner = "splash"         # arte ASCII: splash (al arrancar) | titlebar (una fila) | off
logo = ["#7ab8b8", "#8098a8", "#b85c50"]  # paradas del gradiente del banner (2 o más)
# arte del banner: crea logo.txt junto a este archivo con tu propio ASCII

[visualizer]
enabled = true
style = "bars"             # bars (separadas) | continuous (franja anterior)
color_low = "#7ab8b8"
color_high = "#b85c50"
bars_gravity = 0.92
# capturador de audio: auto (default) | pipewire | pulse — forzar uno si
# tenés ambos instalados y el automático (pw-record, luego parec) elige peor
backend = "auto"

[ytdlp]
# Navegador del que leer cookies para descargas que requieren cuenta
# (videos con restricción de edad, etc). Vacío = desactivado.
# Ejemplos: firefox, chrome, chromium, brave, edge, vivaldi
# También acepta navegador:perfil (p. ej. "firefox:default-release")
# si tienes varios perfiles — yt-dlp lo soporta nativo.
# Ojo: con navegadores Chromium (chrome/brave/etc) yt-dlp puede pedir
# desbloquear el keyring, y con el navegador abierto la base de cookies
# puede estar bloqueada — si falla, ciérralo e intenta de nuevo.
cookies_from_browser = ""

[keys]
# Remapea acciones a teclas de Bubble Tea, p. ej.:
# play_pause = " "
# next = "n"
# prev = "p"
# vol_up = "+"
# vol_down = "-"
# seek_forward = "right"
# seek_back = "left"
# switch_panel = "tab"
# filter = "/"
# add = "a"
# play_next = "ctrl+n"
# undo_remove = "u"
# remove = "d"
# move_up = "K"
# move_down = "J"
# shuffle = "s"
# repeat = "r"
# quit = "q"
# help = "?"
# palette = "ctrl+p"
# songs = "ctrl+o"
# playlists = "ctrl+l"
# playlist_add = "A"
# save_queue = "ctrl+s"
# toggle_viz = "v"
# now_playing = "ctrl+t"
# get = "ctrl+g"
```

</details>

### Letras (`.lrc`)

Las letras sincronizadas se leen de un **sidecar `.lrc` en el mismo
directorio que el archivo de audio, con el mismo nombre base** —
`cancion.mp3` busca `cancion.lrc` junto a sí, nunca en un directorio
central de letras. Sin sidecar, caen las letras embebidas (USLT) que traiga
el propio archivo. Si quieres mantener los `.lrc` en otro lugar sin llenar
`music_dir` de archivos de texto, la opción real hoy es un symlink junto a
cada pista, o incrustar las letras directamente en el MP3.

### Archivos que crea maly

| Archivo | Ruta |
|---|---|
| `config.toml` | `${XDG_CONFIG_HOME:-~/.config}/maly/` |
| `logo.txt` (opcional, lo creas tú) | `${XDG_CONFIG_HOME:-~/.config}/maly/` |
| `library.db` (+ `-wal` / `-shm`) | `${XDG_DATA_HOME:-~/.local/share}/maly/` |
| `session.json` | `${XDG_DATA_HOME:-~/.local/share}/maly/` |
| `update.json` | `${XDG_DATA_HOME:-~/.local/share}/maly/` |
| `maly.sock`, `mpv.sock`, `maly.lock`, `art/` | `${XDG_RUNTIME_DIR:-/tmp}/maly/` |

---

## Solución de problemas

Antes que nada: **`maly doctor`** — corre sin servicio y sin red, y
diagnostica la mayoría de lo de abajo automáticamente.

| Síntoma | Causa probable | Solución |
|---|---|---|
| `maly: command not found` | `~/.local/bin` no está en tu `PATH` | agrégalo a tu `.bashrc`/`.zshrc`/config de fish (el instalador lo ofrece solo) |
| "mpv is not installed" al abrir la TUI | falta mpv | instálalo — es la única dependencia obligatoria |
| Biblioteca vacía | nunca corriste un escaneo, o `music_dir` apunta a un directorio sin música | `maly scan`, o revisa `maly info` → `music_path`/`music_src` |
| Visualizador en modo animación | no hay `pw-record` ni `parec` en el PATH, o se perdió la captura | si faltan, instálalos y vuelve a abrir la TUI; si la captura ya había funcionado, maly reintenta cada 15 s |
| Sin integración con playerctl / teclas multimedia | no hay bus de sesión D-Bus disponible | revisa que tu sesión gráfica exporte `DBUS_SESSION_BUS_ADDRESS` |
| Carátula en bloques de color en vez de imagen real | tu terminal no es kitty, o estás bajo tmux | esperado — el fallback half-blocks funciona en cualquier terminal truecolor |
| Duraciones en cero en la cola | sin ffprobe, o `scan_durations = false` | instala `ffmpeg` (trae ffprobe) o reproduce la pista una vez |
| `maly get` falla | yt-dlp/ffmpeg ausentes, o yt-dlp desactualizado (YouTube cambia seguido) | `maly doctor` lo señala; con yt-dlp vía pipx, `pipx upgrade yt-dlp` |
| "runs vX.Y.Z, this binary is vA.B.C" | actualizaste el binario pero el servicio viejo sigue vivo | `systemctl --user restart maly`, o `maly kill` sin systemd |
| Dos binarios / dos servicios instalados | conviven el instalador y el paquete de AUR | `maly update` ya detecta el empaquetado y no lo pisa; desinstala uno de los dos |
| Una tecla no responde como esperas | conflicto en `[keys]`: dos acciones mapeadas a la misma tecla | `maly doctor` lo reporta con el detalle exacto |
| `go build` falla por versión de Go | tu Go es más viejo que 1.25 | usa [go.dev/dl/](https://go.dev/dl/), o deja que `mallow-install.sh` te ofrezca uno aparte |

---

## Estructura del proyecto

```text
.
├── cmd/maly/              CLI, punto de entrada de la TUI, comandos
│   └── completions/       scripts de bash/fish/zsh (embebidos en el binario)
├── internal/
│   ├── config/             carga/escritura de config.toml, rutas XDG
│   ├── commandmeta/        gramática y descripciones compartidas por CLI y consola
│   ├── daemon/             servicio: cola, sesión, arranque, dispatch IPC
│   ├── player/              wrapper de mpv (gapless, control por socket)
│   ├── queue/               cola con shuffle por permutación y repeat
│   ├── library/             SQLite: tags, búsqueda, playlists, M3U
│   ├── playlist/            guardado de cola compartido por CLI y consola
│   ├── ipc/                 protocolo del socket Unix (Request/Response)
│   ├── mpris/                integración MPRIS2 (D-Bus)
│   ├── media/                carátula/letras embebidas, .lrc
│   ├── viz/                  captura de audio + FFT del visualizador
│   ├── getter/                envoltorio de yt-dlp (`maly get`)
│   ├── probe/                 envoltorio de ffprobe (duraciones)
│   ├── update/                 chequeo de releases contra git tags
│   ├── i18n/                    tabla de traducciones en/es
│   ├── safetext/                 saneado de texto ajeno (tags, letras)
│   ├── version/                   versión del binario
│   └── tui/                       interfaz Bubble Tea completa
├── pictures/               capturas usadas en este README
├── .github/workflows/       CI (build+vet+test, y -race sobre todo el árbol)
├── mallow-install.sh         instalador interactivo bilingüe
├── Makefile                   build / vet / test / install / clean
├── CHANGELOG.md                registro de releases (español)
├── AGENTS.md                   contrato operativo para Codex (español)
├── CLAUDE.md                    contrato operativo del proyecto (español)
├── docs/                        documentación profunda (arquitectura, decisiones,
│                              desarrollo, roadmap) — ver docs/README.md
└── LICENSE                       GPLv3
```

---

## Desarrollo

```sh
git clone https://github.com/kitasael-burakku/Malody-Mallow.git
cd Malody-Mallow
make build      # go build -o maly ./cmd/maly — go build ./... NO regenera este binario
make vet        # go vet ./...
make test       # go test ./...
```

- Los tests de `internal/daemon` y `internal/player` usan mpv real y se
  auto-saltan (`t.Skip`) si no lo encuentran en el PATH — no hace falta
  mockear nada para correr el resto de la suite.
- `go test -race ./...` — detector de carreras sobre todo el árbol, igual
  que el job `race` de CI; requiere CGo.
- CI (`.github/workflows/ci.yml`) tiene dos jobs sobre cada push a `main`
  y cada PR: `test` (build + vet + suite completa, esta última con
  `CGO_ENABLED=0`) y `race` (`go test -race ./...`).
- `maly completions <shell>` imprime el script embebido de bash/fish/zsh;
  no reescribe `cmd/maly/completions/`. Los candidatos dinámicos salen de
  `maly __complete`, a partir de la tabla de comandos y la biblioteca.
- Para depurar el arranque de la TUI o del demonio en un entorno aislado,
  [`docs/development/probar-en-vivo.md`](docs/development/probar-en-vivo.md)
  documenta el sandbox de XDG usado en desarrollo (rutas cortas para el
  socket de mpv, `ao=null` en `mpv.conf`, cómo probar bajo tmux).

`AGENTS.md` y `CLAUDE.md` contienen el contrato operativo para los agentes:
filosofía, invariantes transversales de seguridad/concurrencia y arquitectura
de alto nivel.
El detalle vive en [`docs/`](docs/README.md) — ficha por paquete en
`docs/architecture/`, decisiones ya cerradas en `docs/decisions/no-hacer.md`,
y el historial razonado de cada release en `docs/history/`. `CHANGELOG.md` es
el resumen corto, versión por versión.

---

## Estado del proyecto

Este README describe el código de la rama que estás consultando. El badge
de versión apunta a los tags; una mejora presente en `main` puede estar aún
pendiente de publicación. Consulta [`CHANGELOG.md`](CHANGELOG.md) para
distinguir los cambios implementados de las releases publicadas.

Malody Mallow está en desarrollo activo con una cadencia de releases
frecuente (ver [`CHANGELOG.md`](CHANGELOG.md)). El núcleo — reproducción
gapless, servicio persistente, biblioteca SQLite, MPRIS, TUI, CLI — es
estable y se usa a diario por el autor como su reproductor principal. El
proyecto ha pasado por varias auditorías de seguridad, rendimiento y UX
propias, documentadas release por release en
[`docs/history/`](docs/history/README.md).

El ratón en la TUI está descartado deliberadamente. El alcance se mantiene
acotado a coordinar herramientas ya existentes (mpv, yt-dlp, ffmpeg) en vez
de reimplementarlas.

---

## Créditos

Malody Mallow coordina y se apoya en:

- [mpv](https://mpv.io/) — motor de reproducción de audio.
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) y [ffmpeg](https://ffmpeg.org/) — descarga y procesamiento de audio (opcional).
- [PipeWire](https://pipewire.org/) / [PulseAudio](https://www.freedesktop.org/wiki/Software/PulseAudio/) — captura de audio para el visualizador.
- [MPRIS2](https://specifications.freedesktop.org/mpris-spec/latest/) sobre [D-Bus](https://www.freedesktop.org/wiki/Software/dbus/) — integración de escritorio.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss) y [Bubbles](https://github.com/charmbracelet/bubbles) (Charm) — la TUI.
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — SQLite puro Go, sin CGo.
- [gonum](https://www.gonum.org/) — FFT del visualizador.
- [godbus](https://github.com/godbus/dbus) — cliente D-Bus para MPRIS.

---

## Licencia

[GPLv3](LICENSE).
