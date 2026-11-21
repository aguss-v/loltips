# 0004. Nunca loguear el token, y cargar el mínimo dato posible

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

El lockfile contiene un token de autenticación que da acceso completo a la LCU
API del usuario: su cuenta, sus partidas, su lista de amigos, y la capacidad de
actuar en su nombre. Es un secreto real, aunque sea local y temporal.

El riesgo no es teórico ni sofisticado. Es el de siempre: un `log.Printf("%v",
creds)` agregado en una sesión de debug, que queda en el código y un día termina
en la salida de consola, en un archivo de log, o en el reporte de bug que un
usuario pega en un issue público.

Aparte, la respuesta de `/lol-champ-select/v1/session` trae mucho más de lo que
LolTips necesita: `puuid`, `summonerId` y nombres de **las otras nueve personas**
de la partida. Nada de eso hace falta para mostrar un tip de matchup.

## Alternativas consideradas

**Disciplina y revisión de código.** "Acordate de no loguear el token." Funciona
hasta que no funciona, y el modo de falla es silencioso.

**Un linter que prohíba loguear ciertas variables.** No existe uno confiable
para esto, y las reglas genéricas de secretos buscan literales, no variables.

**Hacer que sea estructuralmente difícil.** Usar el sistema de tipos de Go para
que filtrar el token requiera esfuerzo deliberado, en vez de descuido.

## Decisión

**El token es un campo privado.** En `Credentials`, el token se guarda en un
campo no exportado (`token`, minúscula). Eso da tres cosas gratis:

- `encoding/json` **no puede** serializarlo: los campos no exportados se ignoran.
  Un `json.Marshal(creds)` no lo incluye.
- Nadie fuera del paquete `lcu` puede leerlo sin pasar por `Token()`, que es un
  punto único y auditable.
- `Credentials.String()` y `GoString()` están implementados y **redactan** el
  token, mostrando solo su largo. Así que `%v`, `%+v` y `%#v` son seguros.

Hay un test que falla si el token aparece en cualquiera de esas salidas.

**Los errores no incluyen el contenido del lockfile.** Los mensajes de error de
`ParseLockfile` mencionan la ruta del archivo (útil, no secreta) pero nunca su
contenido, porque el campo 4 es el token. También tiene test.

**Mínimo dato.** Los structs de `models.go` declaran **solo** los campos que se
usan. `encoding/json` ignora en silencio el resto, así que los `puuid`, los
`summonerId` y los nombres de las otras personas de la partida nunca llegan a
estar en memoria. No es solo privacidad: es que no se puede filtrar lo que no se
cargó.

## Consecuencias

**A favor:**

- Filtrar el token requiere escribir código a propósito, no distraerse.
- Los reportes de bug de los usuarios se pueden pegar en un issue público sin
  revisarlos primero.
- Si en el futuro se agrega logging estructurado, el default ya es seguro.
- Agregar un campo nuevo a los structs es una decisión consciente.

**En contra:**

- Debuggear la autenticación es más incómodo: para ver el token hay que
  modificar el código a mano. Es exactamente la intención.
- Los structs parciales son una fuente de confusión para quien contribuya: puede
  parecer que la LCU no manda un dato cuando en realidad solo no lo declaramos.
  Mitigado con un comentario en `models.go` que lo dice explícitamente.

**Se extiende a las fases siguientes:** cuando se agreguen las API keys de los
proveedores de LLM, van al **Windows Credential Manager**, nunca a un archivo de
configuración. El `.gitignore` ya excluye `.env`, `*.key`, `*.pem`,
`credentials.json` y `config.local.*` como segunda línea de defensa.
