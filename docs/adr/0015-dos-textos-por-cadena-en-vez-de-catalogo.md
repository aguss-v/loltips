# 0015. Dos textos por cadena, en vez de un catálogo de traducciones

- **Estado:** Aceptada
- **Fecha:** 2026-11-22

## Contexto

Los tips ya salían en el idioma del cliente de LoL desde
[0012](0012-tips-por-relacion-no-por-carril.md), pero **el resto del programa
estaba solo en castellano**: el panel, el menú de la bandeja, la ventana de
tips y la tabla de la consola. Eran unas cincuenta cadenas.

Esa mezcla era peor que no traducir nada: alguien con el cliente en inglés
recibía el tip en inglés con el botón *Guardar* al lado. El README incluso tenía
que aclararlo.

La restricción de siempre: [solo biblioteca estándar](0007-solo-biblioteca-estandar.md),
así que `golang.org/x/text` y los formatos tipo gettext quedaban afuera salvo
que la decisión valiera una dependencia.

## Alternativas consideradas

**Un catálogo con ids** (`map[Lang]map[msgID]string`, como el de las plantillas
de tips en `internal/tips/lang.go`). Es lo estándar, y es lo correcto cuando los
textos se repiten o cuando los traduce alguien que no toca el código. Acá no
pasa ninguna de las dos: cada cadena aparece una sola vez, y quien traduce es
quien programa. A cambio pedía inventar y mantener cincuenta identificadores, y
habilitaba el error clásico de que una clave quede sin traducir en un idioma y
el texto aparezca vacío o en el idioma equivocado.

**Archivos de recursos** (`.json` o `.ini` por idioma, embebidos con
`go:embed`). Mismo problema de ids, más un parseo, más la posibilidad de que el
archivo y el código se desincronicen. Tiene sentido cuando alguien traduce sin
compilar; hoy nadie lo hace.

**Los recursos de Windows** (tablas STRINGTABLE por idioma en el `.syso`). Es la
forma nativa y la resuelve el sistema solo, pero obliga a generar recursos para
cada idioma y no sirve para la salida por consola, que también hay que traducir.

**Dejar la interfaz en inglés solamente.** Más simple que todo lo anterior, pero
el público del proyecto es hispanohablante y hoy la usa en castellano.

## Decisión

Una función `ui.T(es, en string) string` que elige según un idioma global, con
**las dos versiones del texto escritas en el lugar donde se usa**:

```go
p.button(T("Guardar", "Save"), ...)
```

No hay ids, no hay catálogo y no hay forma de dejar una cadena a medio traducir:
si falta una versión, no compila. Al leer el código se ve exactamente lo que va
a decir la pantalla.

El idioma lo fija `ui.SetLang` con el mismo valor que ya resuelve el motor de
tips —lo que el usuario eligió, si no el idioma del cliente de LoL, si no el de
Windows— así que la interfaz y los tips no pueden hablar idiomas distintos. El
panel suma un selector para forzarlo, porque quien juega en un idioma y lee en
otro existe.

El default es el inglés, igual que en los tips: si alguien ve inglés es porque
falló la detección, no porque lo elegimos.

## Consecuencias

**A favor:**

- Traducir una pantalla nueva es escribir el texto dos veces, y se ve en el
  diff: no hay un archivo aparte que se olvide.
- Imposible que una cadena quede sin traducir, porque el compilador la exige.
- Cero dependencias y cero archivos de recursos.
- La consola, la bandeja y las ventanas usan el mismo mecanismo.

**En contra:**

- **No escala a un tercer idioma.** Con tres, `T` deja de alcanzar y hay que
  pasar a un mapa por idioma, tocando los cincuenta llamados. Está anotado como
  `shortcut:` en `internal/ui/strings.go`.
- El idioma es estado global del paquete, no un parámetro. Es lo que permite que
  un `WndProc` —que Windows llama sin contexto propio— sepa en qué idioma
  escribir, pero significa que `printView` recibe el idioma de los tips por
  parámetro y el de su tabla del global. En producción no pueden separarse
  porque los fija el mismo valor; en los tests hay que acordarse de ponerlo, y
  por eso hay un helper que lo hace.
- Las etiquetas ya creadas de una ventana abierta no se retraducen. Al cambiar
  el idioma desde el panel, el panel se cierra y se vuelve a abrir solo.
- Los mensajes de diagnóstico (el detalle de por qué falló cada lockfile, los
  errores internos) siguen en castellano: los lee quien desarrolla, no el
  usuario.

**A revisar si:** aparece un tercer idioma, o si alguien que no programa se
ofrece a traducir.
