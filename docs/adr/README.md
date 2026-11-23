# Registro de decisiones de arquitectura

Acá vive el **por qué** de LolTips. Cada archivo es una decisión que no era
obvia, con el contexto en el que se tomó y lo que trajo como consecuencia.

El objetivo es concreto: que en seis meses — o cuando se sume otra persona — se
pueda entender por qué el código es así, sin tener que reconstruirlo desde el
historial de git. El código dice *qué* hace; estos documentos dicen *por qué*.

## Las decisiones

| # | Decisión | Estado |
| --- | --- | --- |
| [0001](0001-leer-del-cliente-local-via-lcu.md) | Leer del cliente local vía la LCU API | Aceptada |
| [0002](0002-descubrir-el-lockfile-por-metadata.md) | Descubrir el lockfile por la metadata del Riot Client | Aceptada |
| [0003](0003-verificar-certificado-y-solo-loopback.md) | Verificar el certificado de Riot y restringir a loopback | Aceptada |
| [0004](0004-nunca-loguear-el-token-y-minimo-dato.md) | Nunca loguear el token, y cargar el mínimo dato posible | Aceptada |
| [0005](0005-polling-adaptativo-en-vez-de-websocket.md) | Polling adaptativo en vez del WebSocket de la LCU | Aceptada |
| [0006](0006-deducir-roles-de-los-datos.md) | Deducir la asignación de roles de los datos, no de una tabla de colas | Aceptada |
| [0007](0007-solo-biblioteca-estandar.md) | Solo la biblioteca estándar de Go | Aceptada |
| [0008](0008-distribuir-un-solo-exe-sin-instalador.md) | Distribuir un solo .exe, sin instalador | Aceptada |
| [0009](0009-probar-todos-los-lockfiles.md) | Probar todos los lockfiles, no el primero que parsea | Aceptada |
| [0010](0010-sanitizar-el-texto-de-la-lcu.md) | Sanitizar el texto de la LCU en el borde del paquete | Aceptada |
| [0011](0011-panel-win32-en-vez-de-navegador-embebido.md) | El panel de configuración es Win32 a mano, no un navegador embebido | Aceptada |
| [0012](0012-tips-por-relacion-no-por-carril.md) | Los tips se arman por relación con cada enemigo, no por matchup de carril | Aceptada |
| [0013](0013-derivar-tips-de-atributos.md) | Derivar tips de atributos del campeón, no escribirlos par por par | Aceptada |
| [0014](0014-la-ia-reescribe-no-opina.md) | La IA reescribe, no opina: razonamiento apagado, timeout y fallback | Aceptada |
| [0015](0015-dos-textos-por-cadena-en-vez-de-catalogo.md) | Dos textos por cadena, en vez de un catálogo de traducciones | Aceptada |
| [0016](0016-instalador-opcional-sin-reemplazar-el-exe.md) | El instalador es una opción, no reemplaza al .exe suelto | Aceptada |
| [0017](0017-los-numeros-de-riot-antes-que-una-tabla-nuestra.md) | Los números de Riot antes que una tabla nuestra | Aceptada |
| [0018](0018-para-aprender-no-para-espiar.md) | Para aprender a jugar, no para investigar gente | Aceptada |
| [0019](0019-la-lectura-de-la-partida.md) | La lectura de la partida: el único lugar donde la IA opina | Aceptada |

## Cómo agregar una

1. Copiá [template.md](template.md) a `NNNN-titulo-con-guiones.md`, con el
   número siguiente.
2. Escribilo corto. Si no te cabe en una pantalla, probablemente sean dos
   decisiones.
3. Agregalo a la tabla de arriba.

Escribí el **contexto real**, incluido lo que no sabías en ese momento. Un ADR
que solo dice "elegimos X porque es mejor" no sirve: lo valioso es qué
alternativas había y qué te hizo descartarlas.

## Estados

- **Propuesta** — en discusión, todavía no implementada.
- **Aceptada** — es cómo funciona el código hoy.
- **Reemplazada por NNNN** — ya no vale; el ADR nuevo explica por qué.

**Los ADR no se borran ni se editan para cambiar la decisión.** Si algo cambia,
se escribe uno nuevo que reemplace al viejo y se marca el viejo como
reemplazado. Un registro que se reescribe pierde justamente lo que lo hace útil:
poder ver que algo se intentó y no funcionó.

Corregir una errata o agregar un enlace sí está bien.

## Sobre el formato

Es el formato de [Michael Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions),
la convención más usada en proyectos open source, con los archivos en `docs/adr/`
numerados como `NNNN-titulo-con-guiones.md`. Si querés leer más:
[ADR según Martin Fowler](https://martinfowler.com/bliki/ArchitectureDecisionRecord.html)
y [MADR](https://github.com/adr/madr), una variante con más estructura.
