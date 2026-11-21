# 0009. Probar todos los lockfiles, no el primero que parsea

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

[ADR 0002](0002-descubrir-el-lockfile-por-metadata.md) definió el orden de
búsqueda del lockfile y cerró con *"usar el primero que parsee bien"*. Eso
alcanzaba mientras hubiera un solo lockfile por máquina, y no es el caso:

- El cliente borra el lockfile al cerrarse bien, pero si muere de golpe lo deja.
  Un crash viejo, o una instalación que se movió de disco, deja un archivo que
  **parsea perfecto** y apunta a un puerto muerto.
- Se puede tener live y PBE instalados a la vez.
- Las rutas de último recurso (`C:\Riot Games\...`, y lo mismo en D:, E: y F:)
  son carpetas que en Windows puede crear cualquier proceso **sin privilegios**:
  el ACL por defecto de la raíz de `C:` le da "crear carpetas" a
  `Authenticated Users`. Un archivo plantado ahí parsea igual que el real.

Con "el primero que parsea", cualquiera de esos tres casos deja a LolTips
diciendo "lockfile obsoleto" para siempre, mientras el cliente real contesta en
la ruta siguiente de la lista. No es hipotético: apareció en la máquina de
desarrollo, con un lockfile de una sesión anterior en `D:\LOL\...` cuyo PID y
puerto ya no existían.

## Alternativas consideradas

**Elegir por fecha de modificación.** El más nuevo suele ser el bueno, pero
sigue siendo una conjetura: un archivo plantado tiene la fecha que quiera quien
lo planta, y un `mtime` no dice si hay alguien escuchando.

**Verificar que el PID del lockfile exista.** Más barato que conectar, pero los
PID se reciclan, y que el proceso exista no prueba que sea el cliente de LoL ni
que el puerto siga abierto.

**Borrar los lockfiles obsoletos.** No son nuestros archivos.

**Probar cada candidato con un request real.** Ese request ya se hacía, para el
único candidato elegido; ponerlo en un loop no agrega mecanismo nuevo. El
primero que contesta un `gameflow-phase` es, por definición, el cliente que está
corriendo.

## Decisión

`Discover()` pasa a ser **`DiscoverAll()`** y devuelve *todas* las credenciales
que parsean, en orden de prioridad. `cmd/loltips` las prueba una por una hasta
que alguna responda; si ninguna responde, el error lista cada candidato con su
motivo.

La división de responsabilidades no cambia: `internal/lcu` descubre y parsea,
`cmd/loltips` decide a cuál conectarse y cuándo reintentar — el mismo criterio
que ya regía para la reconexión.

Esto corrige **la última cláusula** de la decisión de
[0002](0002-descubrir-el-lockfile-por-metadata.md). El resto de ese ADR
(descubrir la instalación por la metadata del Riot Client) sigue vigente.

## Consecuencias

**A favor:**

- Funciona con dos instalaciones, con live + PBE, y después de un crash del
  cliente.
- Un lockfile plantado en una ruta de último recurso deja de poder bloquear la
  app: es un candidato más que no contesta. Y si contesta, el que decide es el
  certificado de Riot ([0003](0003-verificar-certificado-y-solo-loopback.md)).
- El error dice qué se probó y por qué falló cada uno, que es exactamente lo que
  hace falta para diagnosticar el caso de un usuario a distancia.

**En contra:**

- Arrancar con el cliente cerrado intenta una conexión por candidato en vez de
  una sola. En la práctica hay uno o dos, y el intento falla en milisegundos
  contra un puerto cerrado: `WSAECONNREFUSED` es inmediato, no espera el
  timeout.
- El dial tiene 3 s de timeout. Si un candidato apuntara a un puerto que
  *acepta* la conexión pero no contesta, el arranque se demoraría eso por
  candidato. No se vio en la práctica.

**A revisar si:** aparece una máquina con varios lockfiles válidos a la vez y el
arranque se nota lento.
