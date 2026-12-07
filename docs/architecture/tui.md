# `internal/tui` — la interfaz Bubble Tea

Fuente única: esta ficha. `CLAUDE.md` solo lleva el resumen.

## `internal/tui`

Las tres entradas `View()` de Bubble Tea (`Model`, `selectModel` y
`getPickModel`) pasan su resultado por `terminalPresentation`. Omite solo
**VS15/U+FE0E**, el selector de presentación texto, después de componer,
recortar y resaltar. Con las dependencias actuales, `☕︎` reserva dos celdas
pero Kitty 0.49.2 lo dibuja en una; sin VS15 ocupa las dos reservadas. La
normalización conserva el símbolo con su presentación predeterminada. Es
una concesión tipográfica de salida: no modifica metadatos, rutas, consultas
ni índices de coincidencias. No pertenece a `safetext`, y no se extiende a
VS16, ZWJ, acentos o diacríticos del arte Kitty. Tampoco promete resolver
todas las diferencias Unicode entre terminales. Evidencia y alternativas
en la [entrada de v1.19.4](../history/roadmap-1.17.md#v1194-2026-10-17--bordes-y-presentación-unicode).

Los estados sin filas distinguen **carga pendiente → lectura fallida →
colección vacía → filtro sin coincidencias**. Biblioteca usa `libLoaded` y
`libLoadErr`; cola espera el primer `Status` y conserva el aviso de desconexión.
El filtro se decide sobre la colección de origen (raíces del árbol / cola),
no sobre las filas visibles. Esc limpia el filtro tanto al escribir como tras
confirmar; los pickers permiten seguir editando su entrada.

El picker local conserva `loading`/`loadErr` hasta recibir `setItems` exitoso.
Canciones toma esos estados de la biblioteca. Playlists inicia cargando y usa
su propio `emptyText` (nombre + Ctrl+N); con ítems existentes, cero coincidencias
usa el mensaje de filtro. `noFilter` conserva el texto de fase del buscador
remoto. Los estados se dibujan al no haber filas visibles; ante una recarga
fallida se conservan los ítems anteriores. `libraryMsg.listsErr` distingue el
fallo parcial de playlists de una lista vacía válida sin descartar las canciones:
no realimenta el picker con un resultado parcial ni limpia su error.
El flash legítimo de biblioteca vacía y el error persistente de biblioteca se
conservan. No hay estado nuevo en disco ni en IPC.

El pie normal usa `mainHint`: ofrece acciones completas por prioridad con las
teclas ya resueltas en `m.keys` (incluido el nombre visible de espacio). Conserva
una fila; muestra el panel de destino, y Enter cambia entre expandir, plegar
y reproducir según la selección. Las acciones que no caben quedan en la ayuda.
Flash, scan y avisos mantienen su prioridad y al terminar vuelve el pie normal.
`HelpRows` sigue siendo la fuente compartida con `maly -h`: filas con tecla
vacía encabezan tareas. La TUI envuelve las descripciones y, en anchos pequeños,
coloca la tecla encima; el contenido completo se recorre con scroll.

`wrappedLines` envuelve los estados dentro del presupuesto de cada panel, con
elipsis solo al agotar filas. El picker mantiene `maxRows` para resultados y
permite hasta tres filas de instrucciones, con Esc primero; la consola usa el
mismo límite. No cambian `computeLayout` ni las páginas de listas pobladas.
Los flashes de modales y del selector independiente se acotan al ancho total.
Ahora suena reutiliza su fila de instrucciones y anuncia pausa/ayuda remapeadas.

Las filas reservan marcadores de texto independientes: `>` para selección
con foco y `▶` para pista actual (también pausada); juntos dan `>▶`. En la
biblioteca se compara la ruta y en cola el índice real, incluido el filtro.
Los grupos conservan sus flechas de expansión; el resaltado de coincidencias
compensa el nuevo prefijo. Los pickers muestran `>` en su selección. No depende
del perfil de color ni cambia las acciones o identidades de las filas.

La ficha comparte `npMetaTextRows`: hasta dos líneas de título, con elipsis si
no cabe, seguidas por artista, álbum y detalle. La columna reserva siete filas
para ficha/márgenes (antes seis) y reduce la carátula dentro de su propio panel,
sin cambiar `computeLayout` ni las listas. En la capa, `npMetaBlock` recibe un
presupuesto de alto: ceden margen y sombra antes de volver a una línea de título.
Se reserva al menos una fila de letra y la de hint; una carátula baja ya no
trunca metadatos más altos que ella. Los defaults de `dim`/`playing` mejoran
el contraste sobre fondo oscuro; no se reescriben configs ni se detecta el fondo.
La combinación clara documentada se aplica explícitamente por el usuario.

Bubble Tea. Recibe estado por **suscripción push**
(`subscribe`; fallback a polling de 500 ms con reintento). **Todo el
reparto de la pantalla vive en `computeLayout` (`layout.go`), función
PURA** de (ancho, alto, `layoutOpts{viz, banner}`) — no lee el Model, y
eso es innegociable: repartida dentro de `View()`, la aritmética de tres
columnas + franja del viz + banner es justo la clase de código que se
rompe una celda a la vez y solo en ciertos tamaños, imposible de cazar a
ojo contra un terminal. La tabla de tests barre 13 anchos × 10 altos × 6
combinaciones de opciones y exige que los anchos sumen exactamente `w` y
que `bannerH + topH + vizH + nowH + 1 == h`. Tres modos por ancho
(`layoutFull` ≥120, `layoutTwoCol` ≥90, `layoutSingle` por debajo — ahí se
dibuja SOLO el panel enfocado y `tab` cicla), y un orden de sacrificios
por altura que también es decisión y no accidente: cae primero la franja
del viz (decoración), después el banner, y la fila de paneles solo cede en
el último extremo. Anchos: biblioteca FIJA (26-34; un porcentaje dejaba
dos tercios de espacio muerto para nombres de artista de 10-25 caracteres)
y "Ahora suena" fija (28-32, la manda la carátula); la COLA es la elástica
porque es la de contenido largo. La tercera columna se parte a su vez en
`npH`/`lyrH` (carátula+ficha arriba, letras abajo), con `lyrH` topeado a
`2*maxLyricDistance+3`: más allá de esa distancia las líneas ya salen en
blanco (corte de la 1.13.1), así que estirar el panel solo sumaría filas
vacías y ese sobrante vuelve a la carátula. La barra de reproducción
(`nowPanel`) es horizontal y de ancho completo en los TRES modos (decisión
del dueño: en 26 celdas de columna el progreso no se lee), y el
visualizador es una FRANJA sin panel propio. `[visualizer].style` elige entre
`bars` (default: 96 bandas logarítmicas estables; barras de ancho uniforme y
TODOS los huecos de una celda, con el ancho de barra mínimo —desde dos— que
deja como mucho 96 barras y el sobrante centrado en los bordes: repartirlo
entre huecos los agrupaba de forma irregular según la fuente, 1.23.16) y `continuous` (la franja anterior, una banda por columna).
`computeLayout` resuelve ambos estilos para la franja y el interior de Ctrl+T.
`vizLevels` cubre el espectro completo conservando los picos, sin normalizar
las barras por separado. Las celdas llenas se pintan como espacio con color
de fondo (`vizRowByBackground`), no con `█`: el glifo depende de la fuente y
en terminales que usan la fuente para los bloques puede quedar más estrecho
que la celda (kitty los dibuja por su cuenta y no lo necesita). La punta parcial `▁…▇` sigue siendo glifo, y sin color (perfil
Ascii) vuelve el `█`. En `bars`, redimensionar conserva la caída de las
96 bandas. En Ctrl+P, `viz bars` / `viz continuous` aplican el estilo en vivo
y persisten solo esa clave mediante `SaveVisualizerStyle`; si falla el
guardado no cambia el estado. Elegir estilo no altera el encendido; `viz`
sin argumentos conserva su alternancia por sesión. `progress.go` tiene la barra
como funciones puras: relleno con gradiente agrupado por pasos, cabeza con
octavos horizontales (`▏▎▍▌▋▊▉` — NO los del viz, que llenan por altura y
no parten una celda a lo ancho), estela `▓▒` y pista `░`; sus guardas se
escriben `!(dur > 0)` y no `dur <= 0` porque NaN es false en toda
comparación. `display.go` limpia los títulos SOLO para mostrarlos (artista
repetido + sufijos de yt-dlp): un grupo entre paréntesis se descarta solo
si TODAS sus palabras están en `noiseWords`, así "(Remix)", "(feat. …)" o
"(2016-2017)" sobreviven; no toca la DB ni `ipc`/`library`, que es lo que
mantiene a `maly search` encontrando por el título original, y por eso
tampoco vive en `internal/safetext` (que es una frontera de SEGURIDAD, no
cosmética). Paneles biblioteca/
cola + consola ctrl+p (dispatch propio en `console.go`, metadatos compartidos
con la CLI en `internal/commandmeta`; la línea se parte con `splitArgs`, que hace de shell —comillas
simples o dobles agrupan, para que `add Secreto 'Otra dimension'` sea el
espejo de la CLI—, con tres diferencias deliberadas: una comilla solo abre al
EMPEZAR un argumento, así que el apóstrofo de `Don't Stop` es texto, y una
comilla sin cerrar es error porque no hay prompt de continuación, y la barra
invertida es texto literal, no un escape; `playlist` en `console_playlist.go`, `get` vía
`tea.Exec` + `downloadExec` + `internal/getter` compartido con la CLI, `controls`
aplica el preset en vivo recargando `m.keys`; `playlist delete` NO borra:
arma `conPlConfirm` y lo resuelve la línea SIGUIENTE, que se consume pase
lo que pase —igual que `confirmYesNo` de la CLI, que lee UNA línea— y es
campo aparte del `plConfirm` del panel ctrl+l para que un camino no cancele
el borrado pendiente del otro. En `get playlist`, `planGetPlaylist` toma
TODAS las decisiones previas a la descarga y `newTrackIDs` filtra lo que ya
estaba en el destino: van separadas de sus consumidores porque
`tea.Exec` solo se resuelve dentro del runtime de bubbletea y al
resto solo se llega pasando por el demonio, así que sin partirlas no hay
forma de comprobar en un test qué decidió esta mitad — que es exactamente
cómo A-04 pudo pasar desapercibido) + picker
compartido (`picker.go`, usado por ctrl+o canciones, ctrl+l playlists y
`maly select`; sus estados locales y los knobs `noFilter`/`emptyText` se describen arriba) +
buscador de descargas ctrl+g (`get.go`: picker sobre resultados REMOTOS de
yt-dlp, de dos fases porque cada consulta cuesta ~1 s de red — elige una
URL y se la pasa a `startGet`, que es el punto único de descarga de la TUI
y NO vive acá sino en `console.go`, compartido con la consola; `get_pick.go`
es su gemelo suelto para `maly get pick`, con el patrón de `RunSelect` pero
SIN exigir demonio).

**Continuidad local (UX-07).** `get_finish.go` reutiliza `ovGet` y el picker
para los archivos de la operación, con `downloadState`: resumen persistente,
espera de scan, error/reintento y lista indexada. `Collect` e `Indexed` se
comparten con CLI. Enter/Tab permanecen deshabilitados durante scan y tras un
error; después envían `Paths` exactas a `playnow`/`add`/`playnext`. El nombre de archivo
acompaña a los metadatos para distinguir grabaciones iguales. El filtro local
usa `songItems`; el buscador remoto conserva `noFilter`. `picker.notice` consume
una fila del presupuesto existente; no se toca `computeLayout`.

Ctrl+R reintenta la indexación; Esc invalida su presentación, sin cancelar un
scan ya enviado. `getGen` descarta respuestas viejas tanto del scan como de la
creación de una playlist descargada. Un error de indexación se conserva también
en el historial de consola. Una descarga sin archivos abre la consola si venía
del buscador, para que el error no dependa de un flash de cuatro segundos. Al
abrir los archivos se retiran avisos efímeros de operaciones anteriores.

**Cancelar una búsqueda y SALIR no son lo mismo**:
`abortGetSearch` (subir la generación + cancelar el contexto) alcanza mientras
la TUI siga viva, porque `cancel()` no mata —solo marca el contexto— y el kill
lo ejecuta la goroutine vigía que `os/exec` arranca en `Start()`. Si el proceso
se va enseguida, esa vigía se va con él y el yt-dlp queda huérfano hasta su
propio timeout de 20 s. Por eso la salida usa `stopGetSearch`, que cancela **y
espera** (con tope, `getKillWait`): en `RunGetPick` tras `p.Run()`, y en
`tui.Run` tras el suyo, porque `ctrl+c` corta ANTES de todo modal en
`handleKey` y nunca pasa por `closeGet` (A-15; medido: sin la espera, 5 de 5
huérfanos). En el panel de cola, `m.queueCursor` indexa la lista **VISIBLE** y
`visibleQueue()` la traduce a la posición REAL: con filtro las dos
numeraciones no coinciden, y confundirlas borra la pista equivocada en
silencio — la misma clase de defecto que ya mordió en los pickers y que
`setItemsKeeping` cerró ahí. El reorden (`move_up`/`move_down`) solo funciona
con el filtro VACÍO, porque con posiciones no contiguas sería ambiguo. Las dos
cosas y la aritmética de `keyRepeats` (pulsaciones fusionadas → un `move` de n
posiciones) las fijan los tests de `queuekeys_test.go`, que hasta A-27 no
existían: el layout estaba barrido por tabla y la máquina de estados que
decide qué pista se toca no tenía ninguno.

El **filtro `/`** (2026-10-05) es una caja que FLOTA sobre la vista principal,
no un modal: lo que filtra es justo lo que tiene debajo, así que no entra en
el enum `overlay` y sigue siendo `filterMode`. Antes era una fila dentro del
panel que empujaba la lista hacia abajo, y se quedaba ahí mientras durara el
filtro. Va ABAJO, estilo fzf (decisión del dueño): `filterBoxRect` (`layout.go`,
pura, barrida con la tabla de layout) apoya su borde inferior sobre el de la
fila de paneles, así que tapa las dos últimas filas de la lista y no la
primera. `libPageH`/`queuePageH` las descuentan solo mientras se escribe;
confirmado con enter, el filtro pasa al borde inferior del panel
(`frameLabels.foot`) y no se come ninguna fila. Se ensancha hasta 44 celdas
aunque invada la columna vecina (la biblioteca mide 26-34), pero **nunca entra
en la tercera columna**: ahí está la carátula de kitty. Superponer es
`overlayAt` (`compose.go`), con un corte PROPIO y no `x/ansi.Truncate`, por
dos motivos. Truncate conserva también los escapes posteriores al corte, y
con la carátula en la fila eso transmitiría la imagen dos veces. Y un carácter
ancho partido lo descarta o lo cuela entero, así que la fila deja de medir el
ancho del terminal. El corte propio rellena con espacios y, del tramo tapado,
solo rescata los SGR.

El lenguaje de `/`, Ctrl+O y `maly select` vive en `filter.go`, que también
es puro. `songItems` adjunta los campos originales plegados, separados de la
etiqueta visible. `picker.setItems` reconstruye su caché de campos al recibir
una colección de canciones; las otras colecciones conservan fuzzy por etiqueta
y `noFilter` conserva todos los resultados remotos. El picker calcula el ranking
al cambiar el texto o reemplazar los ítems, nunca desde `render` ni al mover
el cursor dentro de la entrada. `setItemsKeeping` restaura la selección por
ruta después de aplicar el filtro al refresco. `maly select` conserva su foto
de biblioteca de apertura; no incorpora una suscripción nueva.

Semántica compartida:

- Las palabras van con AND, sobre título, artista, álbum y **nombre de
  archivo** (sin carpeta ni extensión; solo se busca en él, nunca se pinta, así
  que `Path` sigue sin pasar por safetext).
- Hay prefijos `a:`/`al:`/`t:`/`f:` y `-negación`.
- Una subcadena puntúa por encima de cualquier coincidencia difusa, y el
  resultado se ordena por puntuación (estable).
- Lo difuso tiene dos límites, y los dos existen para que el filtro siga
  filtrando: necesita 3 runas o más, y va siempre dentro de UN campo. Sobre la
  concatenación de los cuatro, tres letras sueltas aparecen en casi cualquier
  pista.
- La negación es solo por subcadena: un `-xyz` difuso excluiría casi todo.

El orden por puntuación no rompe la cola: `queueCursor` ya indexaba la lista
VISIBLE y `visibleQueue()` devuelve índices reales (lo fija
`TestColaFiltradaOrdenadaRemueveLaCorrecta`). Como ahora filtrar cuesta un
sort, el resultado se cachea en `queueVis` y se invalida cuando se reconstruye
`queueFolded`, es decir, con cada cambio de la cola. El resaltado
(`filterQuery.highlight`) pliega RUNA A RUNA: `Fold` sobre la cadena entera
se come las marcas combinantes de un texto NFD (habitual en archivos venidos
de macOS) y corre todas las posiciones.

El aviso del demonio (`Status.Notice`: pista saltada, cola detenida por
errores) se pinta como flash de error, pero SOLO al cambiar: los pushes llegan
varias veces por segundo y el aviso persiste hasta la siguiente carga sana, así
que rearmarlo en cada foto lo dejaría fijo en pantalla sin caducar nunca
(`lastNotice`, A-25).
Los modales tapan el footer, que es el ÚNICO canal de error de la
TUI (`setFlash`), así que cada capa de pantalla completa tiene que dibujarlo
por su cuenta: `m.withFlash(box)` lo cuelga bajo la caja (playlists, songs,
ctrl+g) y `npView` lo pone en su fila de HINT en vez de agregar una, porque
una fila de más empuja la franja del viz y `panel()` se come la última en
silencio. Faltaba en dos de las cuatro (A-24): dentro de ctrl+t, que comparte
las teclas de reproducción con la vista principal vía `playbackKey`, un next
que fallaba no decía nada — «la tecla no hizo nada», indistinguible de un
bug, cuando el mismo error sí se ve en la vista principal.
El árbol de la biblioteca (`tree.go`) incluye las playlists como raíces
tras los artistas (`playlistNode`, pistas hijas directas numeradas por
posición); la indentación y la búsqueda de padre usan el campo `depth`,
no el kind. Toda mutación de playlists en la TUI (plActMsg, y en la
consola `conMsg.reload`) recarga el árbol local Y manda `notifyRefresh`
(op IPC `refresh`, best-effort: el demonio sube `libGen` y las DEMÁS
TUIs recargan por el push; la CLI hace lo mismo tras sus 5 mutadores de
playlist). La doble recarga de la TUI que mutó — local + push propio —
es redundancia aceptada. El `case libraryMsg` es el PUNTO ÚNICO de
refresco: reconstruye el árbol y realimenta los pickers abiertos (ctrl+l
con `plItems` sobre las listas que la propia recarga ya trajo — nada de
reconsultar la DB; ctrl+o con `songItems`). Como `buildTree` crea nodos
nuevos, el árbol se guarda y repone con `snapshot`/`restore` (expansión,
cursor por clave de nodo, filtro y scroll) o cada scan lo colapsaría y
saltaría al tope; y los pickers usan `setItemsKeeping`, que conserva la
selección POR VALOR — con el índice pelado, algo que desaparezca más
arriba corre la lista bajo los dedos y ctrl+x borra otra playlist. La capa "Ahora suena" (ctrl+t,
`nowplaying.go`) es una vista fullscreen con carátula (interfaz
`coverRenderer`, cada renderer escala a su densidad: half-blocks ANSI en
`artrender.go`, y en kitty el protocolo gráfico vía **Unicode
placeholders** en `artkitty.go` — la imagen vive en celdas U+10EEEE con
el id en la tinta y fila/columna en diacríticos de la tabla oficial, así
el diff de bubbletea, los modales y el cierre funcionan solos; la
transmisión t=d va pegada a la fila 0 del render cacheado → una vez por
pista, no por frame; `q=2` OBLIGATORIO o kitty contesta por stdin;
detección por TERM/KITTY_WINDOW_ID y bajo tmux cae a half-blocks),
letras (resaltado sincronizado por `Status.Position` si hay `.lrc`) y la
franja del viz (`vizLines` compartido con `vizStrip`); carga carátula y
letras SIEMPRE en goroutine (`loadNowMeta`, cache por pista `npTrack` +
render invalidado en resize), y `applyStatus` relanza la carga al cambiar
la pista. `playbackKey` centraliza las teclas de reproducción compartidas
entre la vista principal y la capa. Los RELOJES de animación se
autocancelan para no gastar CPU en reposo (medido: 3,5 % → 0,7 % de un
núcleo): la onda del banner solo corre visible Y con música
(`armLogoTick`; congelada en pausa a propósito), el tick del viz muere
con el viz apagado (`armVizTick`) y con las barras decaídas respira a
500 ms en vez de 60 — NO se mata del todo: el ring del viz captura el
audio del sistema, no solo el de maly, y debe reaccionar si otra app
suena. Los rearmes viven en `applyStatus` (al instante) con red de
seguridad en el `case tickMsg`; ambos guardados por
`vizTicking`/`logoTicking` para no duplicar relojes. El tercero es la onda
OPCIONAL de la línea vigente de las letras (`lyrics_shimmer.go`, `[lyrics]
shimmer`, apagada por defecto): mismo patrón con `shimmerTicking`, vive solo
mientras `shimmerRunning` (activada, sonando, letras sincronizadas en pantalla
—capa ctrl+t o panel de la tercera columna—, con línea vigente y con color) y
en la pausa de 800 ms entre pasadas agenda UN tick al inicio de la siguiente,
no cuadros vacíos. La fase sale del reloj de pared (`shimmerNow`, variable
solo para los tests), nunca de la posición: la sincronía LRC no la conoce.
Recorre grafemas con `uniseg` y solo cambia colores; el texto pintado es
idéntico y `center()` alinea igual. La rampa de 17 estilos (accent →
`shimmerTarget` según la intensidad) se cachea por tema y color. El destino es
`shimmer_color` si existe; si no, Text, salvo que Text quede a menos de 60 de
distancia RGB del accent: entonces el color VIVO del tema más lejano
(progress_low/high, playing) y Dim solo en un tema monocromo. Con accent
#ffffff y text #e2e8fd (tema real del dueño) la onda hacia Text era
invisible: pico #f5f7fe sobre #ffffff. Con la onda activa la «respiración»
de `activeLyricStyle` se apaga; sin ella, la respiración sigue viajando gratis
en los pushes de estado, sin reloj propio. El comando de consola `shimmer
[on|off]` (solo consola, como `viz`: actúa sobre la TUI en marcha) lo aplica en
vivo y lo persiste con `config.SaveLyricsShimmer` → `saveKey`; si guardar falla
no se aplica. El comando `logo` de la consola aplica
el gradiente del banner en vivo y lo persiste (`SaveThemeLogo` → `saveKey`,
que edita claves dentro de secciones TOML sin tocar el resto). El **arte
ASCII** del banner se reemplaza con `logo.txt` junto al config
(`loadLogoArt` en `config.Load` → `Theme.LogoArt`, `toml:"-"`); a
propósito NO es clave TOML: un string multilínea rompería el parser por
líneas de `saveKey` y el escapado del `\` de figlet. La altura del panel
es dinámica (`panelH`/`minRows` del `logoModel`; el arte se recorta a
`maxLogoArt` líneas en config).

## Paleta con sugerencias (UX-05, simplificada después)

**Una regla por tecla** (`console_suggestions.go`). La primera versión pedía
aprender un modo: nada elegido al escribir (`pau` + Enter = «comando
desconocido»), Enter que solo rellenaba (dos Enter para `next`), ↑ y ↓
asimétricos y un Esc oculto de «deseleccionar». Ahora:

- `conItems` es la lista elegible; `conCursor` la fila elegida. Al escribir
  queda elegida la primera; con la búsqueda vacía, ninguna hasta ↓, para que
  un Enter vacío nunca repita nada. La selección guardada (`conSel`) solo vale
  mientras la entrada siga siendo `conSelFor`: editar vuelve al default sin
  que cada camino de edición tenga que limpiarla.
- `conAction` decide Enter, y la MISMA decisión dibuja la línea que lo anuncia
  bajo la lista: ejecuta lo listo, completa lo que pide argumentos
  obligatorios (`ArgsKey` que no empieza por `[`), rellena sin ejecutar lo
  marcado `Confirm` (`clear`, `kill`) y explica lo no disponible. Un comando
  escrito ENTERO se ejecuta tal cual, también si la lista lo marca no
  disponible: paridad con la CLI, el demonio da su mensaje.
- ↑/↓ y Tab/Shift+Tab mueven sin dar la vuelta; sin lista, o ya recorriendo
  el historial, ↑/↓ son historial. Ctrl+↑/↓ siempre son historial.
- Esc: confirmación → texto → cerrar. El texto que trajo un acceso directo
  (`conPreset`, Ctrl+S) no lo escribió el usuario: Esc cierra.
- `conRun` es el único camino de ejecución (eco, historial, `execConsole`).

Búsqueda (`conSearch`), con orden determinista (nivel, desempate, posición en
la tabla): nombre exacto · prefijo · cada palabra empieza una palabra del
nombre (`pl pl`) · todas las palabras en la descripción en/es (`siguiente`
con la UI en inglés: alias sin inventar datos) · subsecuencia difusa con
`sahilm/fuzzy`, el buscador que ya usaba el selector, que exige dos letras y
empezar palabra. Los índices coincidentes se subrayan, también dentro de la
banda elegida y con NO_COLOR. `nombre␠` de un padre enseña solo sus
subcomandos (más el padre si sus argumentos son opcionales, como `viz`);
cualquier otro pasa a argumentos y la lista se aparta. Con la búsqueda vacía,
arriba van los recientes (`conHistory`, solo de la sesión, sin repetir,
máximo 5).

Contexto (`console_context.go`): `conUnavailable` apaga solo lo que el demonio
rechazaría con certeza según `Status` (pausa/seek sin pista; next/prev/jump/
move/remove/clear/playlist save con la cola vacía; undo sin `UndoToken`; cls
sin salida). `toggle` sin pista NO, porque reanuda la sesión. Sin estado no se
adivina nada. `commandmeta` suma dos metadatos de paleta junto a `Group`:
`Keys` (acciones de `[keys]`, que se muestran con la tecla del mapa efectivo)
y `Confirm`. No consulta DB, IPC ni red al escribir; el dispatch sigue en
cada cliente y no hay autocompletado dinámico de argumentos.

**Presentación (`console_catalog.go`).** Cada entrada de `commandmeta` lleva
su categoría (`Group`, clave i18n) y la tabla las tiene SEGUIDAS: un test exige
que ningún grupo reaparezca, porque la paleta dibuja una cabecera al cambiar de
categoría. Tres estados:

- **Recién abierta** (sin salida ni texto, `conBrowsing`): recientes y el
  catálogo entero por categorías ocupan el cuerpo disponible. La ventana sigue
  a la selección (`conWindow`); si no cabe todo, una fila arriba y/o abajo
  dice cuántas quedan («↑/↓ N más»), y la de arriba lleva la categoría de la
  primera fila visible. Sin sitio para indicadores, esa categoría se queda
  arriba igualmente.
- **Escribiendo:** lista por relevancia, sin cabeceras. Sin salida previa usa
  todo el cuerpo; con resultados reserva hasta siete filas a las sugerencias
  (como máximo la mitad del cuerpo), dejando sitio para leer la salida.
  Bajo la lista va la descripción envuelta SOLO si en su fila no cabe, y
  siempre la línea de qué hará Enter; nunca deja la lista con menos de dos
  filas. Una búsqueda sin coincidencias lo dice explícitamente; los
  argumentos de un comando válido siguen mostrando su gramática.
- **`help`:** el mismo catálogo con las descripciones ENVUELTAS, impreso en la
  salida al ancho del momento; un uso que no cabe en su columna baja a su
  propia fila en vez de pegarse a la descripción (defecto de la tabla fija de
  22 celdas, captura del dueño).

Columnas: `conColumns` mide el uso más largo de TODO el catálogo, limitado a lo
que deja 18 celdas a la descripción; por debajo de 20 celdas de uso se pasa al
modo compacto (uso solo, descripción de la elegida debajo). Bajo su cabecera,
cada categoría se alinea con su propio uso más largo (`conGroupColumn`), como
las tarjetas de la ayuda. Al filtrar manda la columna global, para que la
descripción no salte mientras se escribe.

Identidad: las cabeceras repiten la forma del título del marco (`─ Título ─`)
y no son bandas, porque la banda (`selected`) es la fila elegida y tiene que
ser la única. Esa fila lleva `❯`, el glifo del prompt (Enter la escribe ahí), y
el marcador funciona sin color. El nombre va en accent negrita y los argumentos
atenuados; la tecla equivalente, a la derecha y atenuada, es lo primero que se
omite si falta sitio. Una fila no disponible se atenúa con su motivo. El borde muestra cuántas coincidencias hay o cuál se eligió. El pie
se envuelve por acciones enteras y resalta la tecla de cada una.

`clip()` recorta también un texto de EXACTAMENTE w celdas (truncate reserva la
de la `…`); la paleta usa `conFit` donde eso pasaría siempre: la columna de uso,
las cabeceras y la salida. La entrada reserva la celda del cursor, que
`textinput` dibuja después de las `Width` celdas del valor. La geometría se resuelve
en `computeLayout` mediante `computeConsoleLayout`: hasta 132×38 celdas,
con margen exterior cuando hay sitio y dos celdas interiores desde 60 de
ancho. El marco permanece estable entre catálogo, filtro, selección y salida.
El cuerpo reserva entrada, dos filas de ayudas, separador, scan y salida.
Una cabecera separa sugerencias y resultados cuando hay espacio; el borde
inferior muestra el rango de filas al desplazarse. PgUp/PgDn y Ctrl+Home/End
conservan su scroll. No cambia el reparto de los paneles principales.
La confirmación de borrado consume también respuestas vacías o mal entrecomilladas
como cancelación. `get pick` deriva a `openGet`/`runGetSearch`, que ya daban la
selección previa de Ctrl+G, en vez de interpretar «pick» como consulta de descarga.

## Acceso a guardar la cola (UX-06)

`save_queue` (Ctrl+S por defecto) abre la consola con `playlist save ` y el
cursor al final, desde la pantalla principal o Ahora suena. No captura la cola
ni escribe al abrir: el Enter con nombre ejecuta la operación compartida con
CLI (`internal/playlist`). La copia local filtrada de la TUI nunca es la fuente.
Como al cerrar la paleta existente, Escape vuelve a la pantalla principal;
conserva selección y filtro. `HelpRows` usa la tecla resuelta, y el pie de la
cola ofrece el acceso cuando hay pistas y espacio, incluso sin coincidencias.
El resultado positivo recarga la biblioteca local; `refresh` despierta a las
otras TUIs. El error de pista sin indexar separa `maly scan` en una línea para
que una ruta larga no esconda el remedio.


**Reproducir después (UX-08).** La acción `play_next` se resuelve desde Keys,
con Ctrl+N por defecto; no cambia la mezcla defaults ← preset ← overrides.
Biblioteca recoge las rutas del nodo, cola convierte el índice visible filtrado
a su entrada real, y canciones/select/archivos descargados mandan la ruta del
ítem. Nunca se resuelve por su etiqueta. Crea entradas nuevas, incluso desde
la propia cola. En descargas se conserva el bloqueo durante carga/error de
indexación. Los selectores permanecen abiertos; ayudas y pies usan la tecla
resuelta. Playlists conserva su Ctrl+N local para crear. Consola usa el comando
compartido `playnext` y el panel marca la primera pendiente por NextPosition,
con independencia de selección, actual y color. Sin nuevo modal ni reparto
de pantalla: `computeLayout` sigue siendo la única fuente.


**Deshacer eliminación (UX-09).** `undo_remove` (`u` por defecto) funciona en
la pantalla principal; no captura texto de filtro ni entradas de modales.
Solo envía `undo` si Status tiene UndoToken y lo copia a Request.Value. Sin él,
explica que no hay recuperación vigente; nunca manda una petición genérica
que pudiera afectar una eliminación todavía no observada. El pie prioriza
la tecla resuelta después de ayuda/salida mientras hay token, incluso con cola
vacía o filtrada y a 40 columnas. La ayuda explica su caducidad. En consola,
`undo` pide la última vigente del demonio, con la misma gramática sin argumentos
que la CLI. Los mensajes de éxito distinguen recuperación y reproducción.


## Ajustes de escritorio (1.22.11)

`HelpRows` alimenta seis grupos, compartidos con la CLI. `helpView` los divide en
columnas de tarjetas con cabeceras del estilo contrastado de selección y teclas
resaltadas; `computeLayout` resuelve su geometría pura mediante `helpLayout`.
`helpScroll` recorre las filas de contenido con contador visible. El color es
redundante: títulos, bordes y negrita conservan la jerarquía en NO_COLOR.

`consoleOutput` envuelve el historial original antes de recortarlo por altura;
`conScroll` cuenta filas visuales desde el final. `ansi.Cut` conserva el estilo
de cada tramo aunque el borde reinicie ANSI entre filas. Se normaliza VS15 solo
sobre la copia de presentación, antes de medirla, sin cambiar el historial.
Ctrl+Home usa el total envuelto y el render acota tras un cambio de tamaño.

`downloadExec` implementa `tea.ExecCommand`: mantiene stdin y salida directa al
terminal, copiando stdout/stderr a un buffer con mutex, máximo 16 KiB. Cuando
falla una pista o playlist, las últimas 40 líneas se sanean con `safetext`
antes de incorporarlas a la consola. ANSI se descarta en esta copia; CR separa
filas de progreso. No se interpreta el texto humano ni se persiste un log.
La clasificación del resultado sigue en `getter.Collect` y el plan de playlist.
