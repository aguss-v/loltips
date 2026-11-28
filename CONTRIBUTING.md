# Cómo colaborar

Gracias por pasar. Este es un proyecto personal sin fines de lucro, así que no
hay apuro ni proceso pesado: issues y pull requests son bienvenidos.

## Qué necesitás

- **Go 1.22 o superior** ([descarga](https://go.dev/dl/)). Desarrollado con 1.27.
- **Windows 10 u 11.** El código compila en Linux y macOS, pero la detección del
  cliente de LoL usa rutas de Windows.
- **El cliente de LoL**, solo si querés probar contra una partida real. Los tests
  no lo necesitan.

No hay dependencias externas: todo sale de la biblioteca estándar de Go
([por qué](docs/adr/0007-solo-biblioteca-estandar.md)). No hay nada que
instalar más allá de Go.

## Compilar y correr

```powershell
git clone https://github.com/aguss-v/loltips
cd loltips

go build -o bin\loltips.exe .\cmd\loltips
.\bin\loltips.exe

# o sin compilar
go run .\cmd\loltips
```

### Flags útiles para desarrollar

| Flag | Para qué |
| --- | --- |
| `-paths` | lista las rutas candidatas del lockfile y cuál existe; no necesita LoL abierto |
| `-config` | abre el panel de configuración y termina; no necesita LoL abierto |
| `-console` | corre en primer plano con la tabla por consola, en vez del ícono en la bandeja |
| `-once` | imprime el estado actual y termina, en vez de quedarse escuchando |
| `-interval` | refresco durante champ select (default `1s`) |
| `-idle-interval` | sondeo fuera de champ select (default `3s`) |
| `-skip-cert-check` | conecta sin verificar el certificado de Riot; válvula de escape, no para uso normal |

También podés forzar la ubicación del cliente con las variables de entorno
`LOLTIPS_LOCKFILE` o `LOLTIPS_LEAGUE_DIR`.

### Sin ventana de consola

Así se compila el release, y es lo que conviene usar para probar el modo normal:

```powershell
go build -ldflags "-H=windowsgui" -o bin\loltips.exe .\cmd\loltips
```

Así el `.exe` no abre la ventana negra al hacerle doble clic. Los modos de
diagnóstico siguen imprimiendo porque el programa se engancha a la consola del
proceso padre, pero **el shell no espera a un binario del subsistema GUI**: la
salida aparece después del prompt y redirigirla a un archivo puede quedar vacío.
Para eso, `Start-Process -Wait -RedirectStandardOutput`.

Para desarrollar conviene el build normal (sin `-H=windowsgui`) junto con
`-console`: ahí la tabla y los tips salen por la terminal y se ve todo.

Y ojo con una consecuencia de no tener consola: **un error en stderr no se ve en
ningún lado**. Por eso `main` reporta los fallos con un cartel del sistema
(`ui.ShowError`) cuando no quedó enganchado a una consola. Si agregás un camino
de error nuevo, acordate de que puede no haber dónde escribirlo.

### Los archivos `.syso` del manifest

En `cmd/loltips/` hay dos archivos binarios versionados,
`loltips_windows_amd64.syso` y `loltips_windows_arm64.syso`. Son el manifest de
Windows compilado como recurso: el linker de Go los embebe solo cuando compila
para esa arquitectura (lo decide el sufijo del nombre, por eso el build de Linux
los ignora).

Sin ellos el panel usa la versión 5 de los controles comunes y se ve como
Windows 2000. El manifest también declara `asInvoker`, así que Windows nunca
pide permisos de administrador.

**El XML de verdad es [`cmd/loltips/loltips.manifest`](cmd/loltips/loltips.manifest)**, que sí
es legible y revisable. Si lo tocás —o si cambiás el icono— regenerá los dos
`.syso`:

```powershell
cd cmd\loltips
go run github.com/akavel/rsrc@v0.10.2 -manifest loltips.manifest -ico ..\..\internal\ui\loltips.ico -arch amd64 -o loltips_windows_amd64.syso
go run github.com/akavel/rsrc@v0.10.2 -manifest loltips.manifest -ico ..\..\internal\ui\loltips.ico -arch arm64 -o loltips_windows_arm64.syso
```

`rsrc` es una herramienta de build, no una dependencia del binario: no entra en
`go.mod` y no se linkea. Se eligió sobre `windres` porque soporta arm64 y no
necesita instalar paquetes del sistema.

### La captura del README

[`docs/ventana.png`](docs/ventana.png) no se saca con una herramienta de
capturas: se dibuja en memoria, sin abrir ninguna ventana.

```powershell
$env:LOLTIPS_SHOT = "docs\ventana.png"; go test ./internal/ui/ -run TestCapturaParaElReadme -v
```

El test arma una champ select inventada, llama al mismo `dibujarTarjetas` que
usa la ventana de verdad y guarda el bitmap. Sin esto hay que abrir la ventana
y traerla al frente para fotografiarla, y una ventana al frente **saca al juego
del pantalla completa**: pasó una vez, con el usuario en partida.

Los textos de ejemplo están en inglés porque el README está en inglés. Las
miniaturas de los campeones salen de `internal/ui/testdata/<id>.png`, que no
está versionado: si falta, las tarjetas se dibujan sin cara. Para llenarlo,
bajá los iconos del cliente con League abierto:
`/lol-game-data/assets/v1/champion-icons/<id>.png`.

### El icono

Hay **un solo logo en el repo**: [`internal/ui/loltips.ico`](internal/ui/loltips.ico),
con seis medidas (16, 24, 32, 48, 64 y 256).

**No todas las medidas dibujan lo mismo, y es a proposito.** De 48 para arriba
va el logo completo, escudo y la palabra "LOLTIPS" abajo. De 32 para abajo va
el escudo solo: a ese tamanio la palabra entra en cuatro pixeles de alto y
queda una mancha que ensucia el escudo sin aportar nada. Es lo que hace el
propio Windows con sus iconos. Si regeneras el `.ico`, respeta esa division.

Lo usan tres cosas distintas:

- **La bandeja, la barra de tareas y las barras de título** lo leen en caliente:
  [`internal/ui/appicon_windows.go`](internal/ui/appicon_windows.go) lo embebe
  con `go:embed` y arma el `HICON` con `CreateIconFromResourceEx`. Por eso el
  `.ico` vive en `internal/ui/` y no al lado del `main`: `go:embed` solo ve
  archivos de su propia carpeta para abajo.
- **El icono del archivo en el Explorador** sale del `.syso`, no del `go:embed`:
  el Explorador lee la tabla de recursos del `.exe` sin ejecutarlo. Si cambiás
  el `.ico` y no regenerás los `.syso`, el programa se ve bien pero el archivo
  en el disco sigue con el icono viejo.
- **El instalador**, con `SetupIconFile` en `installer/loltips.iss`.

Para verificar que el manifest está surtiendo efecto, mirá de dónde carga
`comctl32.dll` el proceso: tiene que ser de `C:\WINDOWS\WinSxS\...common-controls_...6.0...`
y no de `System32`.

### Textos en los dos idiomas

Todo lo que ve el usuario pasa por `ui.T`, con las dos versiones escritas ahí
mismo ([ADR 0015](docs/adr/0015-dos-textos-por-cadena-en-vez-de-catalogo.md)):

```go
p.button(ui.T("Guardar", "Save"), ...)
```

No hay catálogo ni ids: si agregás una pantalla, escribís el texto dos veces y
listo. El idioma lo fija `ui.SetLang` desde `main`, con el mismo valor que se le
pasa al motor de tips, así que la interfaz y los tips nunca hablan idiomas
distintos.

Dos cosas para tener en cuenta:

- **En los tests hay que ponerlo a mano.** `printView` recibe el idioma de los
  tips por parámetro, pero el de su propia tabla sale del global. En
  `cmd/loltips/main_test.go` está el helper `enEspaniol(t)`.
- **Lo que lee quien desarrolla no se traduce**: el detalle de por qué falló
  cada lockfile, los errores internos. Ahí el castellano está bien.

Para probar la interfaz en inglés sin cambiar el idioma de Windows, poné
`"language": "en"` en `%APPDATA%\LolTips\config.json`, o elegilo en el panel.

### El instalador

Es **opcional**: el camino principal sigue siendo el `.exe` suelto
([ADR 0016](docs/adr/0016-instalador-opcional-sin-reemplazar-el-exe.md)). Se
arma con [Inno Setup 6](https://jrsoftware.org/isdl.php)
(`winget install JRSoftware.InnoSetup`), a partir del binario ya compilado:

```powershell
go build -ldflags "-H=windowsgui" -o bin\loltips.exe .\cmd\loltips
& "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe" /DAppVersion=0.1.0 installer\loltips.iss
```

Queda en `bin\loltips-setup-0.1.0.exe`. Para probarlo sin clicks:

```powershell
.\bin\loltips-setup-0.1.0.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
& "$env:LOCALAPPDATA\Programs\LolTips\unins000.exe" /VERYSILENT /SUPPRESSMSGBOXES
```

Lo que hay que verificar después de desinstalar: que no quede la carpeta, ni el
acceso directo, ni la entrada en *Agregar o quitar programas*, y que **sí** siga
estando `%APPDATA%\LolTips\config.json`.

## Tests

```powershell
go test ./...
```

No necesitan tener LoL abierto: la lógica de champ select se prueba contra
sesiones sintéticas que replican lo que manda la LCU. Antes de abrir un PR:

```powershell
gofmt -l .      # no tiene que listar nada
go vet ./...
go test ./...
```

### Probar la capa de IA contra el proveedor de verdad

Los tests de `internal/llm` usan un servidor falso, así que verifican nuestro
código pero no que el pedido tenga la forma que el proveedor espera **hoy**. Para
eso hay un test opt-in, que gasta plata (o necesita el servidor local prendido):

```powershell
$env:LOLTIPS_LLM_E2E = "1"
go test ./internal/llm/ -run Real -v
```

Usa la configuración y la API key reales, las mismas que usa el programa. No
corre en el CI porque no tiene credenciales.

Vale la pena correrlo cuando toques el formato del pedido: las dos cosas que
rompían la capa al principio —que el razonamiento viene activado por default y
se come todo el presupuesto de tokens, y que `temperature` está deprecado— no
las podía encontrar ningún test con servidor falso.

### Escribir fichas que sirvan

Una ficha genérica puede hacer perder una partida. Pasó: alguien leyó
*"esquivá su aturdimiento: es lo que habilita el resto de su combo"* contra un
Malphite y jugó esperando un combo que no existe — el aturdimiento de Malphite
**es** su definitiva y **es** la pelea entera.

Además de las tres reglas de `cards_es.go`, tres más:

1. **Nombrá la habilidad.** "Su W aturde" se puede mirar en pantalla; "tiene
   control de masas" no.
2. **Decí si es todo o parte**, para que se sepa si hay que esperar algo más.
3. **Decí cuándo**: "con la barra de furia llena", "desde el nivel 6", "cuando
   ya usó la primera mitad de la E".

Y **verificá la habilidad contra el cliente**, no de memoria. El JSON de cada
campeón trae el nombre y el texto de cada hechizo:

```powershell
$lock = (Get-Content "D:\Riot Games\League of Legends\lockfile") -split ":"
$auth = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("riot:" + $lock[3]))
$id = 54  # Malphite
Invoke-RestMethod "https://127.0.0.1:$($lock[2])/lol-game-data/assets/v1/champions/$id.json" `
  -Headers @{Authorization = "Basic $auth"} -SkipCertificateCheck |
  Select-Object -ExpandProperty spells |
  Select-Object spellKey, name, description
```

Cada ficha nueva necesita además su entrada en `attrs.go` —hay un test que lo
exige— y, si ya explica una amenaza del kit, en `cardsCover` de `cards.go`,
para que la capa derivada no repita lo mismo con otras palabras.

### Probar los números de Riot contra el cliente

La capa que hace que **todos** los campeones digan algo sale de un endpoint sin
documentar del cliente ([ADR 0017](docs/adr/0017-los-numeros-de-riot-antes-que-una-tabla-nuestra.md)).
Ningún test con servidor falso se entera si Riot le cambia el nombre a un
campo, así que hay uno opt-in que lo verifica de verdad:

```powershell
$env:LOLTIPS_LCU_E2E = "1"
go test ./internal/lcu/ -run RatingsReales -v
```

Necesita el cliente de LoL abierto. Imprime los números de tres campeones muy
distintos, así se ve de un vistazo si siguen teniendo sentido:

```
Ahri      daño=3 aguante=1 cc=2 movilidad=3  magic     distancia=true
Malphite  daño=1 aguante=3 cc=3 movilidad=1  magic     distancia=false
Jinx      daño=3 aguante=1 cc=2 movilidad=1  physical  distancia=true
```

### Probar el modelo local sin instalar Ollama

El proveedor "modelo local" habla el protocolo de OpenAI, así que alcanza con
levantar algo que responda `GET /v1/models` y `POST /v1/chat/completions` en el
puerto donde escucha Ollama (11434), que es el default:

```go
http.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
    io.WriteString(w, `{"data":[{"id":"nomic-embed-text"},{"id":"llama3.2:3b"}]}`)
})
http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
    io.WriteString(w, `{"choices":[{"message":{"content":"una linea"}}]}`)
})
http.ListenAndServe("127.0.0.1:11434", nil)
```

Con eso se verifica la cadena entera —panel, configuración, descubrimiento del
modelo, pedido y parseo— y además se puede ver en el log del servidor qué
modelo eligió y que no mandó ningún header de autenticación. Poner un modelo de
embeddings primero en la lista es a propósito: es lo que prueba que el filtro
funciona.

### Probar contra una partida real

Lo que los tests no pueden cubrir es el formato exacto de las respuestas de la
LCU. Para eso:

1. `go run .\cmd\loltips`
2. Abrí el cliente de LoL.
3. Entrá a una partida **de draft o ranked** (ahí es donde más información hay).

El **Practice Tool** es la forma más rápida de llegar a una champ select sin
esperar matchmaking ni molestar a nadie, pero ojo: no asigna roles y no tiene
oponentes en esa pantalla, así que no sirve para probar la parte de enemigos.

## Estructura

```
cmd/loltips/        el ejecutable: flags, reconexión, salida por consola
internal/lcu/       todo lo que habla con el cliente de LoL
docs/architecture.md   cómo funciona por dentro
docs/adr/           por qué está hecho así
```

Toda la lógica vive en `internal/`, que Go impide importar desde afuera del
módulo. `cmd/loltips` solo hace *wiring*: si estás agregando lógica ahí,
probablemente vaya en un paquete de `internal/`.

Leé [docs/architecture.md](docs/architecture.md) antes de tocar `internal/lcu`.
Tiene las sutilezas que no son obvias leyendo el código, sobre todo cómo se
resuelve quién pickeó qué.

## Decisiones de diseño

Las decisiones que no son obvias están registradas en
[docs/adr/](docs/adr/) como *Architecture Decision Records*: qué se decidió, en
qué contexto y qué consecuencias tiene. Son cortos.

**Si tu cambio contradice un ADR, eso no es un problema** — las decisiones se
revisan. Lo que pedimos es que lo digas en el PR y que, si se acepta, agregues
un ADR nuevo que reemplace al viejo (sin borrar el viejo). La idea es que en seis
meses se pueda entender por qué el código es así, sin tener que arqueologizar el
historial de git.

Hay una [plantilla](docs/adr/template.md) para copiar.

## Estilo

- `gofmt` manda. No hay discusión de estilo.
- Los comentarios explican **por qué**, no qué. El qué ya está en el código.
- Lógica nueva que no sea trivial viene con un test.
- Nada de dependencias nuevas sin una buena razón, y si la hay, un ADR.

## Qué queda afuera

LolTips es para **entender la partida que estás por jugar**, no para investigar
a la gente que te tocó. Eso marca cinco límites que no se cruzan, aunque sean
fáciles de implementar y aunque la competencia los tenga
([ADR 0018](docs/adr/0018-para-aprender-no-para-espiar.md)):

1. Solo lee: no toca archivos del juego, no automatiza, no inyecta nada.
2. Solo lo que el cliente ya muestra en pantalla: los campeones elegidos y la
   descripción pública de cada uno. Nada de runas, hechizos, rango ni historial.
3. No se investiga a nadie: ni la Riot API, ni perfiles, ni estadísticas de
   jugadores.
4. Termina cuando arranca la partida: no lee la partida en vivo ni dibuja sobre
   el juego.
5. No juega por vos.

Si tu PR cruza alguno, decilo en la descripción: no es un rechazo automático,
pero es una decisión de alcance del proyecto y no un detalle de
implementación.

## Seguridad

Si encontrás algo que filtre el token de autenticación del cliente de LoL, que
mande datos a algún lado sin que el usuario lo sepa, o que permita que algo
distinto del cliente de LoL se haga pasar por él: abrí un issue o escribí
directamente. Esas son las tres cosas que más cuidamos — ver
[0003](docs/adr/0003-verificar-certificado-y-solo-loopback.md) y
[0004](docs/adr/0004-nunca-loguear-el-token-y-minimo-dato.md).
