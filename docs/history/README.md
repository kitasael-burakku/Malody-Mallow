# Roadmap de ingeniería — índice

El roadmap completo vivía dentro de `CLAUDE.md` y pesaba ~126.000 caracteres.
Está movido aquí **sin cambiar una palabra**, repartido por rango de versión.
Esta tabla existe para poder ir directo al archivo correcto sin abrirlos
todos; las entradas nuevas se escriben ya aquí, no en `CLAUDE.md`.

Qué es cada cosa:

- **Este roadmap** — el razonamiento de ingeniería: qué se midió, qué se
  descartó y por qué, qué trampa costó un ciclo. Para quien va a tocar código.
- **`CHANGELOG.md`** (raíz) — el resumen público, versión por versión, para
  quien solo quiere saber qué cambió. No lo reemplaza: son dos audiencias.
- **`CLAUDE.md`** (raíz) — el contrato operativo: filosofía, invariantes y
  arquitectura de alto nivel. Es lo único que se carga siempre.
- **[Plan UI/UX](../planning/roadmap-ui-ux.md)** — entregas futuras de la revisión
  del 2026-10-17. Sus versiones son provisionales; no son releases históricas.

## Archivos

| Archivo | Rango | Qué contiene |
| --- | --- | --- |
| [`roadmap-1.0-1.7.md`](roadmap-1.0-1.7.md) | v1.0.0 – v1.7.3 | Primeras releases, auditorías 1 y 2, diagnóstico, rendimiento |
| [`roadmap-1.8-1.11.md`](roadmap-1.8-1.11.md) | v1.8.0 – v1.11.1 | Auditoría técnica exhaustiva, Matugen revertido, AUR, canal de paquete |
| [`roadmap-1.12-1.13.md`](roadmap-1.12-1.13.md) | v1.12.0 – v1.13.1 | Auditoría de UX (76 hallazgos), segunda auditoría técnica integral |
| [`roadmap-1.14-1.16.md`](roadmap-1.14-1.16.md) | v1.14.0 – v1.16.4 | Rediseño de la pantalla, buscador de descargas, promesa obsoleta, Phase 0 |
| [`roadmap-1.17.md`](roadmap-1.17.md) | v1.17.0 – | Phases 1, 2 y 3 de la auditoría del 2026-09 |
| [`candidatos-post-1.0.md`](candidatos-post-1.0.md) | — | Lista de candidatos (cerrada) y las mediciones que refutaron hipótesis |

## Versión por versión

Una línea por entrada, con el archivo donde está desarrollada. Las entradas
«Sobre X, sin bump de versión» son cambios que no tocaron el binario
(instalador, PKGBUILD, unit de systemd) y viven junto a la versión que las
precede.

### v1.0.0 – v1.7.3 → [`roadmap-1.0-1.7.md`](roadmap-1.0-1.7.md)

| Versión | Qué trajo |
| --- | --- |
| 1.0.0–1.0.2 | Primer tag, revisión de seguridad, instalador interactivo por pantallas |
| 1.1.0 | Capa «Ahora suena» (ctrl+t), `maly kill`, colores del logo configurables |
| 1.1.5 | **Auditoría completa 1**: resolución de pistas fuera de `d.mu`, `--ref=` en update, `Search` sin `LIMIT 500` |
| 1.2.0 | Carátula real en kitty (protocolo gráfico), rediseño visual del instalador |
| 1.2.1 | `[ytdlp] cookies_from_browser` (passthrough sin validar) |
| 1.3.0 | `maly move`, progreso de scan, ancho dinámico de la ayuda `?` |
| 1.3.1 | Op IPC `refresh`: las mutaciones de playlists se reflejan en vivo |
| 1.4.0 | Shuffle por **permutación** (`order`/`pos`/`staged`), se va `history` |
| 1.5.0 | `internal/probe` + `FillDurations` (fase 2 del scan); B11 cerrado (seek fuera de `d.mu`) |
| 1.5.1 | El panel ctrl+l abierto se entera de mutaciones ajenas; árbol sin saltos |
| 1.6.0 | **Auditoría de seguridad 2**: `internal/safetext`, NaN/Inf, flock, SIGHUP, caché de carátulas acotado |
| 1.6.1 | Cierre de la auditoría: hallazgo #4 **medido y refutado**, `Model.progressBar` |
| 1.6.2 | El chequeo de update se repite cada hora, no solo en `Init` |
| 1.7.0 | `maly info` y `maly doctor` (contratos de salida distintos); instalador compila el último tag |
| 1.7.1 | Análisis de rendimiento: solo una pieza (sondas de `FillDurations` en paralelo) |
| 1.7.2 | Relojes de animación autocancelados (3,5 % → 0,7 % de un núcleo en reposo) |
| 1.7.3 | `library.SearchLimit`: el TAB pasa de 92 ms/39 MB a 14 ms/16 MB con 40k pistas |

### v1.8.0 – v1.11.1 → [`roadmap-1.8-1.11.md`](roadmap-1.8-1.11.md)

| Versión | Qué trajo |
| --- | --- |
| 1.8.0 | Prioridad alta de la auditoría exhaustiva: espejo del gapless, `folded` del árbol, **CI** |
| 1.9.0 | Prioridad media: `maly config`, tests de doctor/info, systemd empaquetada, Matugen (revertido después) |
| 1.10.0 | Prioridad baja: índices SQLite muertos, Makefile+CHANGELOG, `[visualizer] backend`, `mpris.Controller` |
| 1.10.1 | Recarga en caliente por `SIGUSR1` (revertida en la 1.10.2) |
| 1.10.2 | **Matugen sacado entero**, código y sistema real; paquete `maly` publicado en el AUR |
| 1.11.0 | **Auditoría de seguridad desde cero**: sin vulnerabilidades reales; 4 endurecimientos + `maly get playlist` |
| 1.11.1 | `version.Channel`/`Packaged()`: `maly update` remite al gestor de paquetes; unit a `default.target` |

### v1.12.0 – v1.13.1 → [`roadmap-1.12-1.13.md`](roadmap-1.12-1.13.md)

| Versión | Qué trajo |
| --- | --- |
| 1.12.0 | **Auditoría de UX** (76 hallazgos): P0+P1+P2 cerrados; 4 no tocados con su razón |
| 1.12.1 | Los modales rompían el borde: `panel()` no trunca por ancho, cada llamador es responsable |
| — | Auditoría técnica del 2026-08-08 (commit `5f10d3f`): 23 hallazgos en dos tandas |
| 1.13.0 | Cinco fases de la segunda auditoría integral: `recoverResponse`, `maxSubscribers`, hardening de systemd |
| — | `RuntimeDirectory=`/`ConfigurationDirectory=` (el `ReadWritePaths` rompía en boot limpio) |
| 1.13.1 | Lyrics View: pulso de brillo y corte de visibilidad (`maxLyricDistance`) |

### v1.14.0 – v1.16.4 → [`roadmap-1.14-1.16.md`](roadmap-1.14-1.16.md)

| Versión | Qué trajo |
| --- | --- |
| 1.14.0 | **Rediseño de la pantalla principal**: `computeLayout` puro, barra de progreso, títulos limpios |
| 1.14.1 | La columna «Ahora suena» quedaba con filas muertas en terminales altas |
| 1.15.0 | **Buscador de descargas ctrl+g**: `getter.Search` con `--dump-json`; tres premisas refutadas |
| — | El éxito de una descarga se mide por diff de directorio, no por el exit code (con la **corrección** de la medición anterior) |
| 1.16.0 | Marcador `✓` de lo ya descargado, filtro de lives, `maly get pick` |
| 1.16.1 | `view_count` en los resultados; `pickerWidthMax`; miniaturas **descartadas** |
| 1.16.2 | `maly -h` saca los atajos de `tui.HelpRows`; C24, G7 y C26 |
| 1.16.3 | **Carrera de la promesa obsoleta** en `advance()`: `loadGen` viaja hasta el consumidor |
| 1.16.4 | **Phase 0** de la auditoría del 2026-09: A-01 (scan vacío no purga), A-02, A-03. **Sin tag a propósito**: puente a la 1.17.0, por donde salió |

### v1.17.0 – → [`roadmap-1.17.md`](roadmap-1.17.md)

| Versión | Qué trajo |
| --- | --- |
| 1.17.0 | **Phase 1** de la auditoría del 2026-09, los 14 ítems: paridad CLI↔consola (A-04), NaN en MPRIS (A-16), `search ""` (A-20), i18n + chequeo estático (A-19/O-05.1), el fósil de godbus/prop (A-17), el yt-dlp huérfano (A-15), `-race` completo en CI (A-14), el flash en las cuatro capas (A-24), la petición grande que se perdía (A-06), `Status.Notice` (A-25), tests del modelo de la TUI (A-27), el contrato de descarga (A-07/O-02), enlaces documentados (A-13) |
| 1.18.0 | **Phase 2** de la auditoría del 2026-09, los 8 ítems: `BenchmarkState` como línea base (O-05.2), `Status.QueueGen` —3,40 MB → 203 B por push con 10.000 pistas— (A-05/O-01), `get playlist` extraído a `internal/getter` (A-04), red de paridad de COMPORTAMIENTO CLI↔consola (O-03), `library.Create` vs `Open` (A-12/O-06), `activeOverlay()` (A-10), tests de contrato de `cmd/maly` (A-28), el demonio relee el config (A-03) |
| 1.19.0 | **Phase 3** de la auditoría del 2026-09, la fase NO obligatoria: siete hechos —el sesgo de `loadGen` documentado (A-22), colores del tema por tabla con test por reflexión (A-11), `cmd.Wait` en viz (A-18), el scan sin timeout artificial (A-26), la ventana gapless acotada a 1 s con medición delante (A-08), duplicados en `playlist add` (A-23) y «mpv murió» en `Status`/`doctor` (O-07)— y **cinco cerrados como decisiones** (A-09, O-04, O-08, A-13, A-21). Con esto la auditoría queda entera |
| — | La documentación reorganizada: `CLAUDE.md` como contrato operativo y `docs/` para el resto (commit `842bcdc`) |
| 1.19.1 | El filtro `/` como caja flotante abajo (estilo fzf) con prefijos de campo, `-negación`, nombre de archivo, fuzzy con orden por puntuación y resaltado; composición de capas propia (`compose.go`) porque `x/ansi.Truncate` duplicaba escapes; y el arreglo de la posición MPRIS (`a24a2fc`) sale del parche del PKGBUILD |
| 1.19.2 | La salida de la CLI legible en fondo claro: la paleta pasa a `cmd/maly/style.go` como `AdaptiveColor` (Mocha oscuro / Latte claro) en vez de seis copias de hex fijos de Mocha |
| 1.19.3 | Consultas en lote en `play`/`add`/`playlist add`, comillas en ctrl+p, completado por argumento y separación entre consultas sin resultados y errores reales de la biblioteca |
| — | Sobre 1.19.3, sin bump: revisión UI/UX de Codex, evidencia y plan de implementación; regla de numeración por alcance del 2026-10-17 |
| 1.19.4 | Corrige los bordes desplazados por VS15 en la TUI, `select` y `get pick`; verificado con el motor de Kitty |
| — | Sobre 1.19.8, sin bump: cierre de sesión UX-01–UX-04, pausa del dueño y prompt de continuidad para UX-05 |
| 1.19.8 (commit fb0db1b; sin tag) | UX-04: consultas locales compartidas por `/`, Ctrl+O y `select`, campos reales y negación |
| 1.20.10 | UX-07: archivos de descarga indexados, acciones por ruta y reintento; verificada con yt-dlp simulado, commit autorizado; tag pendiente |
| 1.21.10 | UX-08: reproducir después con FIFO persistente, prioridad sobre shuffle/repeat-one y paridad CLI/consola/TUI; verificada, commit autorizado; tag pendiente |
| 1.22.10 | UX-09: deshacer una eliminación compartida, token de validez y recuperación sin reiniciar audio; verificada, commit local autorizado; tag pendiente |
| 1.22.11 | Ayuda en tarjetas adaptables; salida completa de paleta, diagnóstico de descargas y aviso mínimo; commit local autorizado; tag pendiente |
| Sobre 1.22.11, sin bump | README español e inglés contrastados con el código: controles, CI, completions, visualizador y estado de publicación |
| 1.22.12 | Captura PCM cruda explícita en PipeWire: evita leer AU big-endian como s16le y generar ruido en el espectro |
| 1.22.13 | Barras uniformes o franja continua, seleccionables en config y Ctrl+P con persistencia; ambas vistas y adaptación al ancho |
| Sobre 1.22.13, sin bump | El instalador conserva unidades personalizadas de systemd y comprueba la parada antes de desinstalar el binario |
| 1.22.14 | Catálogo por categorías en Ctrl+P, marco estable, descripciones completas, navegación con flechas e historial explícito; preparación local de release |
| 1.22.15 | Descargas y miniaturas con nombres acotados por bytes UTF-8, identidad en nombres largos y metadatos completos; descarga real del caso original confirmada por el dueño |
| 1.23.16 | Huecos uniformes en el visualizador: todos de una celda, barras con el ancho mínimo que llena el ancho y sobrante centrado; celdas llenas pintadas por fondo (respaldo `█` sin color) |
| 1.23.15 | Paleta con una regla por tecla (Enter ejecuta lo listo y completa lo que pide argumentos), recientes, búsqueda difusa, tecla equivalente y no disponibles; brillo opcional de letras con `shimmer`; cierre de la TUI por `bars_gravity = nan` corregido; intermitencia de `TestAdvanceObsoletoTrasJump` cerrada |
| 1.20.9 | UX-06: guardar la cola completa como playlist nueva; transacción atómica y acceso Ctrl+S; commit autorizado, tag pendiente |
| 1.20.8 | UX-05: paleta con sugerencias, argumentos localizados y confirmaciones coordinadas; commit 4b6d9ef, sin tag |
| 1.19.7 (commit 2363318; sin tag) | UX-03: título de hasta dos líneas, marcadores sin color y contraste medido |
| 1.19.6 (commit 9135bcd; sin tag) | UX-02: ayudas contextuales, teclas resueltas, estados e instrucciones envueltos y ayuda por tareas |
| 1.19.5 (release local) | UX-01: estados vacíos veraces, carga y errores de lectura; mensajes de filtro y playlists en es/en |
