# 0011. El panel de configuración es Win32 a mano, no un navegador embebido

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

Hace falta una pantalla donde el usuario pueda poner su API key, elegir el
proveedor de tips y, de paso, indicar dónde instaló LoL. Tiene que ser visual:
pedirle a alguien que exporte una variable de entorno no es una opción.

El dato que ordenó la decisión es con qué está hecho el resto del rubro. La
plataforma nativa de Overwolf —donde viven Porofessor y compañía— es
[un wrapper sobre CEF (Chromium Embedded Framework)](https://dev.overwolf.com/ow-native/getting-started/framework-overview),
con las interfaces en JavaScript; Overwolf también tiene
[su propio fork de Electron](https://dev.overwolf.com/ow-electron/getting-started/overview),
y la app de op.gg en su catálogo se llama literalmente
[“op.gg electron app”](https://overwolf.com/app/opgg-electron-app). El propio
cliente de LoL dibuja su interfaz con Chromium embebido: de ahí que exista la
LCU API.

O sea: **toda la categoría renderiza HTML dentro de un Chromium propio**, y lo
paga con 150-400 MB de RAM, un instalador y un servicio de fondo. LolTips apunta
a lo contrario: máquinas con pocos recursos, corriendo al lado del juego, un
solo .exe ([ADR 0008](0008-distribuir-un-solo-exe-sin-instalador.md)).

## Alternativas consideradas

**Panel web local.** El binario levanta HTTP en `127.0.0.1` y sirve HTML
embebido con `go:embed`; se abre en el navegador del usuario. Cero
dependencias y la misma tecnología de interfaz que usa todo el mundo. Dos
problemas: el navegador cuesta lo mismo que un Chromium embebido en la máquina
donde importa, y ese servidor local puede escribir la API key, así que necesita
token de sesión y validación en cada request — superficie de ataque nueva para
una ventana de configuración.

**WebView2.** Ventana propia renderizando HTML con el motor de Edge. Rompe
[ADR 0007](0007-solo-biblioteca-estandar.md) (dependencia, y cgo en varias
opciones, que complica el build cruzado del CI) y asume que el runtime esté
instalado.

**`walk` u otra librería de GUI en Go.** Pesa lo mismo que Win32 a mano, pero es
una dependencia más, poco mantenida, y rompe igual el 0007.

**Flujo interactivo en la terminal.** Trivial y sin superficie nueva, pero no es
visual y no sirve de base para la ventana de tips del roadmap.

**Win32 a mano con `syscall`.** Volumen de código a cambio de peso y de no
sumar dependencias.

## Decisión

El panel es una ventana Win32 creada con `syscall` sobre user32, gdi32 y
comctl32, en `internal/ui`, detrás de `loltips -config`.

Lo que hizo que el volumen de código deje de ser un problema: **la decisión del
ícono en la bandeja ya obliga a tener clase de ventana, ventana oculta, message
loop y `Shell_NotifyIcon`**. Ese costo de entrada ya estaba pagado, así que la
ventana de configuración pasó a ser incremental: controles hijos y `WM_COMMAND`.

Detalles que se siguen de ahí:

- Tamaño fijo y centrada. Es un formulario de tres campos: no hay nada que
  redimensionar, y se ahorra todo el manejo de `WM_SIZE`.
- `IsDialogMessageW` en el message loop, que da Tab entre controles, Enter como
  Guardar y Escape como Cerrar sin escribir manejo de teclado.
- Fuente Segoe UI por `CreateFontW` y escalado por DPI leído de
  `GetDeviceCaps`: sin eso, los controles salen con la fuente de sistema de los
  90 y en pantallas HiDPI quedan minúsculos.
- La API key va al Credential Manager, que es la extensión ya anunciada en
  [ADR 0004](0004-nunca-loguear-el-token-y-minimo-dato.md).
- **Un manifest de Windows embebido como recurso**, para que los controles usen
  la versión 6 de los controles comunes y no se vean como Windows 2000. Se
  versionan el XML (`cmd/loltips/loltips.manifest`, legible y revisable) *y* los
  dos `.syso` generados con `rsrc`, uno por arquitectura.

  La alternativa era generarlos en el CI, y se descartó por una razón concreta:
  el build local y el de release darían binarios distintos, así que quien clone
  el repo y compile vería la ventana con el aspecto viejo y pensaría que rompió
  algo. `rsrc` se eligió sobre `windres` porque soporta arm64 — el release
  compila amd64 y arm64 — y no necesita paquetes del sistema. Es una herramienta
  de build: no entra en `go.mod` ni se linkea, así que el
  [ADR 0007](0007-solo-biblioteca-estandar.md) queda intacto.

  El manifest declara además `asInvoker`, con lo que Windows nunca pide
  permisos de administrador, y DPI awareness a nivel sistema. **No** declara
  `PerMonitorV2` a propósito: el panel calcula su tamaño una vez con el DPI del
  monitor principal, así que con per-monitor quedaría del tamaño equivocado al
  abrirse en un segundo monitor con otra escala.

Consumo medido en Windows 11, binario de debug: **15,7 MB** de working set el
watcher solo, **56,4 MB** con el panel abierto. El grueso es el runtime de Go,
no la ventana.

## Consecuencias

**A favor:**

- Pesa entre 3 y 8 veces menos que cualquier panel sobre Chromium, que es el
  punto en una máquina que además está corriendo LoL.
- Sin dependencias: el 0007 y el 0008 quedan intactos, y sigue siendo un .exe.
- Sin superficie de red nueva: a diferencia del panel web, no hay un servidor
  local que pueda escribir la API key.
- Comparte message loop con el ícono de bandeja que viene después.

**En contra:**

- Es Win32 a mano: ~500 líneas de `syscall`, structs que tienen que calzar byte
  a byte con los de C, y errores que se manifiestan como una ventana que no
  aparece. El layout son coordenadas calculadas, no un motor de layout.
- **No sirve de base para la ventana de tips si esa ventana quiere ser visualmente
  rica.** Dibujar tarjetas de matchup con HTML es mucho más cómodo que con GDI.
  Si eso llega a pesar más que la RAM, hay que volver a discutirlo.
- Hay **dos archivos binarios versionados** (los `.syso`) que nadie puede
  revisar en un diff. Se mitiga versionando al lado el XML del que salen, con el
  comando para regenerarlos en el CONTRIBUTING: cualquiera puede rehacerlos y
  comparar. Pero sigue siendo un blob en un repo que presume de ser auditable.
- Solo Windows, y esta vez en serio: `internal/lcu` es portable, esto no.

**A revisar si:** la ventana de tips de la Fase 2 necesita más de lo que GDI da
cómodamente, o si aparece un reporte de que la ventana no abre en alguna
configuración de Windows.
