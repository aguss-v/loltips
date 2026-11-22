# 0016. El instalador es una opción, no reemplaza al .exe suelto

- **Estado:** Aceptada
- **Fecha:** 2026-11-22

Amplía [0008](0008-distribuir-un-solo-exe-sin-instalador.md), que sigue vigente:
el camino principal sigue siendo un solo `.exe`.

## Contexto

El 0008 descartó el instalador por desproporcionado, y para el binario que
había entonces lo era. Lo que cambió es lo que esperan los usuarios, no el
binario: el público del proyecto instala Blitz, y en Windows "instalar" para
mucha gente significa un asistente con *Siguiente, Siguiente, Finalizar*. Un
`.exe` suelto que hay que guardar en algún lado genera dos preguntas que el
0008 no previó: *¿dónde lo pongo?* y *¿esto está instalado?*.

También quedaron dos contras anotadas en el 0008 que un instalador resuelve
gratis: no hay acceso directo y no hay entrada en *Agregar o quitar programas*.

Lo que **no** cambió: no hay firma de código, así que SmartScreen va a avisar
igual, y con más razón sobre un instalador.

## Alternativas consideradas

**Reemplazar el `.exe` por el instalador.** Es lo que hace la mayoría, pero
pierde lo mejor que tiene hoy la distribución: probarlo sin instalar nada,
llevarlo en un pendrive, y desinstalar borrando un archivo. Para alguien que
desconfía de un binario sin firmar, pedirle que además lo deje instalarse es
pedirle más confianza, no menos.

**MSI.** Es lo que esperan las empresas y lo que sabe desplegar un
administrador. Para una app personal que se instala por usuario es mucho más
ceremonia, y la herramienta (WiX) es bastante más pesada que Inno.

**Pedir administrador e instalar en Program Files.** Es lo "normal", pero
dispara UAC —una pared para este público— y no hace falta: una app por usuario
en `%LOCALAPPDATA%\Programs` funciona igual.

**`winget`.** Sigue teniendo sentido más adelante, como decía el 0008. No
reemplaza a ninguno de los dos: es para quien ya usa un gestor de paquetes.

## Decisión

Publicar **las dos cosas** en cada release: `loltips.exe` y
`loltips-setup-<version>.exe`, hecho con Inno Setup
([`installer/loltips.iss`](../../installer/loltips.iss)).

El instalador no habilita nada que el `.exe` suelto no haga. Solo copia el
binario, crea los accesos directos y registra el desinstalador:

- **Sin administrador** (`PrivilegesRequired=lowest`): instala en
  `%LOCALAPPDATA%\Programs\LolTips`, sin UAC y sin tocar nada del sistema.
- **En los dos idiomas**, como el resto de la interfaz ([0015](0015-dos-textos-por-cadena-en-vez-de-catalogo.md)).
- **Al desinstalar no borra la configuración ni la API key**, que viven en
  `%APPDATA%\LolTips` y en el Credential Manager: quien desinstala para
  actualizar no tiene por qué perder la key. Se borran desde el panel.

No arranca con Windows ni se actualiza solo. Si el instalador hiciera más cosas
que el `.exe`, las dos vías dejarían de ser equivalentes y habría que explicar
cuál conviene.

## Consecuencias

**A favor:**

- Quien espera un instalador lo tiene, y quien no quiere instalar nada sigue
  teniendo un archivo.
- Accesos directos y entrada en *Agregar o quitar programas*, las dos contras
  del 0008.
- La desinstalación es verificable: se probó que no deja carpeta, accesos
  directos ni entrada en el registro.

**En contra:**

- **Dos artefactos que mantener y probar en cada release**, y una herramienta de
  build más (Inno Setup) que no estaba. No entra en el binario, pero sí en el
  CI.
- SmartScreen va a avisar también sobre el instalador, y ahí asusta más.
- El README tiene que explicar dos caminos sin que eso sea una decisión para el
  usuario. Se resuelve recomendando uno y dejando el otro a la vista.
- El `AppId` del `.iss` es el identificador de la app para siempre: cambiarlo
  haría que una versión nueva se instale al lado de la vieja en vez de
  actualizarla.

**A revisar si:** el instalador resulta tener más descargas que el `.exe`, o si
aparece la firma de código y conviene firmar uno solo de los dos.
