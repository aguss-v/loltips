# Cómo funciona LolTips por dentro

Este documento explica el **cómo**. El **por qué** de cada decisión está en
[adr/](adr/).

Audiencia: alguien que va a modificar `internal/lcu`.

---

## El panorama

```
   cliente de LoL                        LolTips
┌──────────────────┐              ┌──────────────────────┐
│                  │  lockfile    │ lockfile.go          │
│  escribe puerto  │ ───────────> │   descubre y parsea   │
│  y token al      │              │                       │
│  arrancar        │              │ client.go             │
│                  │              │   HTTPS a loopback    │
│  servidor HTTPS  │ <──────────  │   + verifica el cert  │
│  en 127.0.0.1    │  Basic Auth  │                       │
│                  │              │ watch.go              │
│                  │ ───────────> │   pollea la fase      │
└──────────────────┘   JSON       │                       │
                                  │ champselect.go        │
                                  │   normaliza a Slots   │
                                  └──────────────────────┘
```

El cliente de LoL expone una API HTTP local para su propia interfaz: la **LCU
API** (League Client Update API). Es la misma que usan Blitz y op.gg. LolTips
solo lee de ahí.

### Los paquetes

| Paquete | Qué hace | Plataforma |
| --- | --- | --- |
| `internal/lcu` | hablar con el cliente de LoL: lockfile, HTTPS, polling, normalizar champ select | todas (los tests corren en Linux) |
| `internal/config` | preferencias del usuario en `%APPDATA%\LolTips\config.json` | todas |
| `internal/secrets` | API keys en el Credential Manager de Windows | Windows (stub en el resto) |
| `internal/autostart` | arranque con Windows: la clave Run del usuario, apagado salvo que lo pidan | Windows (stub en el resto) |
| `internal/tips` | traduce una champ select en consejos: relaciones, relevancia y fichas | todas |
| `internal/llm` | reescribe los tips con un modelo; Anthropic, OpenAI y modelo local | todas |
| `internal/ui` | el panel de configuración, Win32 a mano | Windows (stub en el resto) |
| `cmd/loltips` | el programa: conexión, reintentos y salida por consola | todas |

Los paquetes de Windows tienen un archivo con `//go:build !windows` que devuelve
`ErrUnsupported`, para que `go build ./...` siga funcionando en el runner de
Linux del CI.

## 1. El lockfile

Al arrancar, el cliente levanta un servidor HTTPS en un puerto aleatorio de
`127.0.0.1` y escribe sus credenciales en un archivo llamado `lockfile`, en la
raíz de la carpeta de instalación. Una sola línea con 5 campos:

```
LeagueClient:21456:54321:xQ9f_K3pA7wL2mN:https
      │        │     │          │          │
      │        │     │          │          └── protocolo
      │        │     │          └───────────── token de autenticación  ← SECRETO
      │        │     └──────────────────────── puerto
      │        └────────────────────────────── PID del proceso
      └─────────────────────────────────────── nombre del proceso
```

**El puerto y el token cambian en cada arranque del cliente.** Por eso hay que
releer el archivo en cada reconexión, y por eso un 401 significa "el cliente se
reinició", no "las credenciales están mal".

### Encontrarlo

La ruta por defecto es `C:\Riot Games\League of Legends\lockfile`, pero mucha
gente instala el juego en otra unidad. `lockfile.go` busca en este orden
([ADR 0002](adr/0002-descubrir-el-lockfile-por-metadata.md)):

1. Las variables de entorno `LOLTIPS_LOCKFILE` o `LOLTIPS_LEAGUE_DIR`. Siempre ganan.
2. La metadata del Riot Client, que es la fuente confiable:
   - `%PROGRAMDATA%\Riot Games\Metadata\league_of_legends.live\league_of_legends.live.product_settings.yaml`
     → clave `product_install_full_path`
   - `%PROGRAMDATA%\Riot Games\RiotClientInstalls.json` → claves de `associated_client`
3. Rutas típicas en C:, D:, E: y F:, como último recurso.

`loltips.exe -paths` muestra el orden resuelto y cuál existe.

`DiscoverAll()` devuelve **todos** los candidatos que parsean, no el primero, y
`cmd/loltips` los prueba uno por uno con un request real hasta que alguno
responda ([ADR 0009](adr/0009-probar-todos-los-lockfiles.md)). Que un lockfile
parsee no prueba nada: puede ser de una instalación vieja, de otra unidad, o de
un cliente que murió sin borrarlo. Quedarse con el primero hacía que LolTips
reportara "lockfile obsoleto" para siempre mientras el cliente real contestaba
en la ruta siguiente.

### Dos trampas

**El lockfile falso.** Hay otro archivo llamado
`league_of_legends.live.lockfile` dentro de `Metadata\`, de 0 bytes. Es del
instalador, no de la LCU. Se descarta por estar vacío.

**El lockfile obsoleto.** *Que el lockfile exista no prueba que el cliente esté
corriendo.* Si el cliente muere de forma abrupta (crash, kill, corte de luz)
nunca lo borra, y queda un archivo con un puerto muerto. Por eso al conectar se
hace un request real de verificación; si el puerto rechaza la conexión se
devuelve `ErrStaleLockfile` y se sigue con el candidato siguiente.

> Detalle de Windows que costó un rato: detectar "conexión rechazada" con
> `errors.Is(err, syscall.ECONNREFUSED)` **no funciona**. En Windows, Go define
> los nombres POSIX de errno con valores placeholder que no coinciden con los de
> Winsock, que devuelve `WSAECONNREFUSED` (10061). Falla en silencio. Ver
> `isConnRefused` y su test de regresión.

## 2. La conexión

```
GET https://127.0.0.1:<puerto>/<endpoint>
Authorization: Basic base64("riot:<token>")
```

El usuario es siempre la cadena literal `riot`; el password es el token del
lockfile.

El cliente presenta un certificado emitido por la autoridad certificante propia
de Riot (`CN=LoL Game Engineering Certificate Authority`), y además no está
emitido para el nombre `127.0.0.1`. Entonces la verificación estándar falla dos
veces: no conoce la CA, y el nombre no coincide.

La solución ([ADR 0003](adr/0003-verificar-certificado-y-solo-loopback.md)) es
verificar lo que importa y solo eso:

- El root CA de Riot va **embebido** en el binario (`riotgames.pem`, con
  `go:embed`). Es una clave pública, no un secreto, y va versionada.
- `InsecureSkipVerify` está en `true`, pero reemplazado por un
  `VerifyPeerCertificate` propio que comprueba la cadena contra ese root e
  **ignora el hostname**. Es el idiom documentado de `crypto/tls` para
  "verificar la cadena pero no el nombre".
- El hostname no aporta nada acá porque el `DialContext` tiene **una única
  dirección permitida**: `127.0.0.1:<puerto del lockfile>`. Cualquier otro
  destino falla antes de abrir el socket.
- Los redirects están prohibidos: un redirect es justamente la forma de sacarnos
  de loopback.

El resultado es que LolTips sabe que está hablando con el cliente de LoL, no con
cualquier proceso que haya tomado ese puerto.

## 3. Los endpoints

| Endpoint | Para qué |
| --- | --- |
| `/lol-gameflow/v1/gameflow-phase` | string suelto: `"Lobby"`, `"ChampSelect"`, `"InProgress"`... |
| `/lol-gameflow/v1/session` | modo de juego: cola, mapa, si es personalizada |
| `/lol-champ-select/v1/session` | la sesión completa: equipos, picks, bans, timer |
| `/lol-game-data/assets/v1/champion-summary.json` | catálogo id → nombre de campeón |

El catálogo sale del cliente, no de Data Dragon por internet: no hay request
externo, no hay que versionar nada contra el parche y funciona offline. Se pide
una vez por sesión y se cachea.

## 4. El polling

`watch.go` pollea con **intervalo adaptativo**
([ADR 0005](adr/0005-polling-adaptativo-en-vez-de-websocket.md)): cada 3 s
cuando no pasa nada, cada 1 s dentro de champ select.

Solo emite un evento cuando cambia algo relevante. El timer corre cada segundo
pero los campeones no, así que `ChampSelectView.Fingerprint()` resume solo lo que
importa (cellId, campeón, si está bloqueado, rol) y se compara con el anterior.
Eso evita reimprimir — y más adelante, evitará regenerar tips al aire.

El modo de juego se consulta una sola vez por champ select y se guarda en
`watchState`.

### Reconexión

`Watch()` **devuelve** el error en vez de reintentar adentro. Es deliberado: si
el cliente de LoL se cerró, las credenciales ya no valen, así que quien llama
tiene que volver a `DiscoverAll()`. Esa lógica vive en `cmd/loltips`, no en el
paquete.

## 5. Resolver quién pickeó qué

Es la parte con más sutilezas. Hay tres fuentes posibles, en este orden de
confianza:

1. `myTeam[i].championId` / `theirTeam[i].championId` — pick bloqueado.
2. La grilla `actions[][]` — pick en curso; `completed` dice si ya se bloqueó.
   **Es la única fuente para el equipo enemigo**, porque en `theirTeam` los
   `championId` llegan en 0 hasta que alguien lockea.
3. `myTeam[i].championPickIntent` — hover, solo visible para tu propio equipo.

Cosas a tener en cuenta:

- `actions` incluye **bans**. Hay que filtrar por `type == "pick"` o un ban del
  slot 0 se va a mostrar como su campeón. Hay un test para eso.
- De cada slot nos quedamos con la **última** acción de pick: si alguien cambia
  el hover, la más reciente es la que vale.
- Tu propio slot se identifica con `localPlayerCellId`. Los `cellId` van de 0 a 4
  en tu equipo y de 5 a 9 en el rival.

`BuildView()` traduce todo eso a una lista de `Slot` ordenada por rol. Es la
forma que van a consumir las fases siguientes (tips, LLM, UI): nadie fuera de
`internal/lcu` debería lidiar con los structs crudos de la LCU.

## 6. Roles y modos de juego

**La LCU no revela los roles del equipo enemigo.** `assignedPosition` viene
vacío para `theirTeam`. Hay que inferirlo: por orden de pick, por los roles
típicos de cada campeón, y descartando los roles ya tomados. Hasta entonces se
muestra `?` en vez de inventarlo.

Para los tips hace falta menos de lo que parece. El
[ADR 0012](adr/0012-tips-por-relacion-no-por-carril.md) resuelve la relación con
cada enemigo usando el **carril canónico del campeón** cuando la LCU no da el
rol: un Blitzcrank solo se juega de support, así que no hay nada que inferir. La
inferencia queda pendiente solo para los campeones que se juegan en varios
carriles —Lux y Morgana son los ejemplos—, y hasta entonces sus fichas no se
muestran.

**Hay modos que tampoco asignan roles a tu propio equipo**: partidas
personalizadas, Practice Tool, ARAM, blind pick, co-op vs IA.
`ChampSelectView.RolesAssigned` se deduce **de los datos** (¿algún aliado tiene
posición?) y no de una lista de ids de cola
([ADR 0006](adr/0006-deducir-roles-de-los-datos.md)), así que funciona igual en
todos y no se rompe cuando Riot agrega una cola nueva.

Nada asume 5v5: el Practice Tool arranca con una sola persona y sin oponentes en
esa pantalla.

## 7. El texto que viene de la LCU

Todo string de la LCU que vaya a mostrarse pasa por `sanitize()`
([ADR 0010](adr/0010-sanitizar-el-texto-de-la-lcu.md)): se le quitan los
caracteres de control y los de formato Unicode, y se recorta a 64 caracteres.

Son tres puntos de entrada, elegidos para que sea difícil olvidarse de uno:

| De dónde viene | Dónde se limpia |
| --- | --- |
| nombres de campeón (`champion-summary.json`) | `ChampionCatalog()`, al armar el caché |
| `timer.phase` de champ select | `BuildView()` |
| nombre de cola y de mapa | `GameflowSession.Mode()` |
| la fase del flujo de juego | `GameflowPhase()` |

El motivo no es desconfiar del cliente de LoL: es que estos strings terminan en
una terminal, y un `\x1b` ahí convierte un nombre de campeón en una secuencia de
escape que borra la pantalla o reescribe el título de la ventana. Se limpia en el
borde del paquete y no en quien imprime, para que la UI y los prompts de la Fase
2 lo hereden gratis.

`assignedPosition` no necesita limpieza: pasa por `ParsePosition`, que es una
lista blanca y descarta cualquier cosa que no reconozca.

## 8. El panel de configuración

`loltips -config` abre una ventana nativa de Windows escrita con `syscall` sobre
user32/gdi32/comctl32, sin dependencias
([ADR 0011](adr/0011-panel-win32-en-vez-de-navegador-embebido.md)). Tiene tres
campos: la carpeta de LoL, el proveedor de tips y la API key.

**La carpeta** se guarda en `config.json` y `CandidateLockfiles()` la pone
primero, justo después de las variables de entorno. El botón *Detectar* reusa el
descubrimiento de `internal/lcu`: busca un lockfile real y, si el cliente está
cerrado, una carpeta que tenga `LeagueClient.exe`.

**La API key no toca el disco.** Va al Credential Manager de Windows con
`CredWriteW`, que es la extensión natural de
[ADR 0004](adr/0004-nunca-loguear-el-token-y-minimo-dato.md). El panel nunca la
vuelve a mostrar: solo dice "configurada, termina en 4f2a", y limpia el campo
después de guardar. `config.json` tiene un test que falla si aparece la palabra
`key`, `token`, `secret` o `password`, para que nadie la guarde ahí por
descuido.

Lo que el almacén del sistema protege y lo que no: una credencial genérica la
puede leer cualquier proceso que corra como el mismo usuario. Sirve contra otros
usuarios de la máquina y contra que la key termine en un archivo de texto que
algún día se sube a un repositorio. No sirve contra malware con tu cuenta.

**El modelo local necesita saber a qué puerto hablarle**, que es algo que el
usuario no tiene por qué adivinar: Ollama escucha en el 11434, LM Studio en el
1234 y llama.cpp en el 8080. Por eso hay un campo de dirección, con
`CheckLocalEndpoint()` validando que sea una URL http(s) con host. No se exige
loopback a propósito: hay gente que corre Ollama en otra máquina de su red.

### El manifest

`cmd/loltips/loltips.manifest` se compila a dos `.syso` (uno por arquitectura,
versionados) que el linker de Go embebe en el `.exe`. Declara tres cosas:

- **Controles comunes versión 6**, que es lo que hace que la ventana se vea como
  una ventana del Windows actual. Sin esto se ve como Windows 2000.
- **`asInvoker`**, con lo que Windows nunca pide permisos de administrador.
- **DPI awareness a nivel sistema**, que es lo que el panel asume. No
  `PerMonitorV2`: el tamaño se calcula una vez con el DPI del monitor principal.

Para verificar que está surtiendo efecto, mirá de dónde carga `comctl32.dll` el
proceso: tiene que venir de `WinSxS\...common-controls_...6.0...`, no de
`System32`. (Esa DLL reporta `FileVersion` 5.82 por compatibilidad incluso
siendo la 6; la ruta es el indicador que vale.)

## 9. La bandeja

**Es el modo por defecto**: `loltips` sin argumentos deja un ícono al lado del
reloj y no abre ninguna ventana. `-console` es el que vuelve al comportamiento
de primer plano con la tabla por consola, que sirve para desarrollar.

El reparto de hilos no es negociable: **el message loop va en la goroutine
principal** porque Windows exige que corra en el hilo que creó la ventana, y el
watcher va en una goroutine aparte porque es el que se bloquea esperando a la
red. Al revés, un request lento congelaría el menú del ícono.

`superviseWatcher` (en `cmd/loltips`) mantiene un watcher corriendo y lo
reinicia entero cuando el panel guarda: si cambió la carpeta de LoL hay que
volver a descubrir el lockfile desde cero, y cortar y arrancar es más simple que
mutar un cliente vivo. Pasa una vez por cada vez que alguien toca Guardar.

Dos trampas de Win32 que el código resuelve y conviene no deshacer:

- **`PostQuitMessage` encola `WM_QUIT` para todo el hilo**, no para una ventana.
  Si el panel lo llamara al cerrarse, mataría también la bandeja. Por eso el
  panel tiene un campo `standalone`: solo `loltips -config` lo llama, y la
  ventana abierta desde la bandeja termina su loop anidado con un flag.
- **`SetTrayStatus` se llama desde la goroutine del watcher**, así que no toca
  Win32: guarda el texto bajo un mutex y avisa con `PostMessage`, que es la
  función de mensajes documentada como thread-safe.

### La ventana de tips

En modo bandeja se abre una ventana al costado del cliente cuando empieza la champ
select, y **queda abierta** hasta que la cerrás. Tres decisiones la definen:

- **No es modal y no corre su propio message loop.** Vive en el de la bandeja,
  que ya está corriendo en el hilo principal. Eso la hace más simple que el
  panel de configuración: se crea, se muestra y la función vuelve enseguida.
- **No roba el foco** (`SW_SHOWNOACTIVATE`). Aparece sola mientras estás
  eligiendo campeón, y sacarte el foco en ese momento sería lo peor que podría
  hacer. Tampoco es *always on top*: eso es una línea más, pero vuelve la
  ventana bastante invasiva.
- **`ShowTips` es segura desde cualquier goroutine**, igual que
  `SetTrayStatus`: guarda el contenido bajo un mutex y le avisa al hilo de la UI
  con `PostMessage`. Crear ventanas tiene que pasar en el hilo del message loop.

El contenido es un control `EDIT` de solo lectura que ocupa la ventana: da el
salto de línea automático y la barra de scroll gratis, y deja copiar un tip con
el mouse. Necesita `\r\n`: con `\n` solo, todo sale en una línea.

En la ventana **no** se aplica `asciiFold`, al contrario que en la consola: es
UTF-16 y los acentos salen bien.

> **El modo `-console` no tiene ventana de tips**, porque no hay message loop
> que pueda mantenerla viva. `ShowTips` ahí es un no-op y los tips salen por la
> terminal.

#### Tres ventanas, un solo hilo

La bandeja, el panel y la ventana de tips comparten el hilo y el message loop, y
eso tiene una trampa que ya nos morió una vez: **`PostQuitMessage` encola
`WM_QUIT` para todo el hilo**, no para una ventana. Si el panel o la ventana de
tips lo llamaran al cerrarse, se llevarían la bandeja puesta. Solo
`loltips -config` lo llama, porque ahí la ventana *es* el programa.

La otra trampa, también encontrada probando: `showPanel()` tiene **dos entradas**
—el flag y el menú de la bandeja— y el registro de la clase de ventana estaba
solo en una. Desde la bandeja, `CreateWindowExW` fallaba con "Cannot find window
class". Por eso el registro vive en `showPanel` y no en `ShowSettings`.

### Sin ventana de consola

El binario se puede compilar con `-ldflags "-H=windowsgui"`, que es lo que evita
la ventana negra al abrirlo con doble clic. Eso tiene un costo: un proceso del
subsistema GUI no tiene consola, así que `-paths` y `-once` no imprimirían nada.
`attachParentConsole()` se engancha a la consola del proceso padre cuando
existe.

La parte sutil está en no pisar lo que ya funciona: si alguien redirigió la
salida a un archivo o a un pipe, el handle heredado **es** válido y hay que
dejarlo. Reemplazarlo por `CONOUT$` mandaría el texto a la consola y el archivo
quedaría vacío. `stdHandleUsable()` distingue los dos casos con `GetFileType`.

Lo que no se puede arreglar desde acá: **los shells no esperan a un binario del
subsistema GUI**. La salida aparece después de que volvió el prompt, y
`loltips -paths > archivo.txt` puede quedar vacío porque el shell cierra antes.
Verificado: con `Start-Process -Wait` el archivo sale completo.

El build de release usa `-H=windowsgui` y el modo bandeja es el default, así que
**el camino normal no tiene consola**. Consecuencia que hay que tener presente al
agregar código: un `fmt.Println` de error no se ve en ningún lado. Por eso
`main` reporta los fallos con un cartel del sistema (`ui.ShowError`) cuando no
quedó enganchado a una consola, y lo mismo el aviso de `-skip-cert-check`, que
es el que no puede pasar desapercibido.

**Consumo medido** en una máquina con Windows 11, con el binario de debug:

| | Working set | Privado |
| --- | --- | --- |
| watcher en consola | 15,7 MB | 44,8 MB |
| bandeja, sin ventana | 14,5 MB | — |
| con el panel abierto | 56,4 MB | 46,2 MB |

El grueso es el runtime de Go, no la ventana: abrirla vuelve residentes las DLLs
de shell y los recursos de GDI, pero casi no agrega memoria privada. Un panel
sobre Chromium embebido arranca en 150 MB y sube.

## 10. Los tips

`internal/tips` convierte una `ChampSelectView` en una lista de `Advice`. El
modelo está en el [ADR 0012](adr/0012-tips-por-relacion-no-por-carril.md); acá
va cómo se usa.

**La unidad de un tip es `(campeón enemigo, relación)`**, no el par de
campeones: "no te pares a campo abierto contra Blitzcrank" es el mismo consejo
seas Jinx o Caitlyn. Hay cinco relaciones —`lane`, `partner`, `jungle`,
`roamer`, `laner`— y cada rol tiene su orden de relevancia. Para el ADC, la
primera es `partner`: el support enemigo, no el ADC rival.

El reparto final es **round-robin** entre relaciones: uno de cada una en orden
de prioridad y recién después el segundo de las más importantes. Con cuatro
líneas de presupuesto, ordenar por prioridad hacía que las dos fichas del
support enemigo taparan al jungla.

### Indexado por alias, no por nombre

**El catálogo de campeones viene en el idioma del cliente.** En una instalación
en español, "Nunu & Willump" llega como "Nunu y Willump", así que una tabla de
fichas indexada por nombre no encuentra nada fuera del inglés. `lcu.Champion`
expone `Name` para mostrar y `Alias` para buscar; las fichas se indexan por el
alias en minúsculas. Hay un test que arma una vista con el nombre traducido y
verifica que los tips se sigan encontrando.

Ojo con los alias que no coinciden con el nombre: Wukong es `MonkeyKing` y
Nunu & Willump es `Nunu`.

### Tres capas, en orden de prioridad

1. **Fichas escritas a mano** (`cards_es.go`, `cards_en.go`): lo específico de
   un campeón en una relación.
2. **Derivado de atributos** (`attrs.go` + `compare.go`,
   [ADR 0013](adr/0013-derivar-tips-de-atributos.md)): cada campeón se describe
   con cuatro atributos — movilidad, alcance, pico de poder y kit — y los
   consejos salen de **comparar el tuyo con el del enemigo**. "Es poco móvil,
   presioná" sale de comparar movilidad; "esquivá su inmovilización" sale de que
   su kit tiene una raíz. Es lo que cubre a los ~145 campeones sin ficha.
3. **El LLM** (todavía sin código) reescribe sobre lo anterior, nunca aporta
   conocimiento propio.

`cardsCover` evita que la capa 2 repita lo que la capa 1 ya dijo: si la ficha
del Blitzcrank explica el gancho, el derivado "esquivá su agarre" se suprime.
Esa tabla es una sola y neutral al idioma, porque el texto cambia pero lo que la
ficha cubre no.

El cero de `Attrs` significa "no sé", y cada regla se saltea sola si le falta un
dato. Sin eso, un campeón sin atributos saldría descrito como "poco móvil y
cuerpo a cuerpo" por el valor cero: inventar por omisión.

### Los tips no desaparecen cuando arranca la partida

`cmd/loltips` guarda la última `ChampSelectView` y **la conserva a propósito
después de que termina la selección**. La pantalla de carga es justamente cuando
hay tiempo de leer los tips, así que tienen que seguir estando.

- `gameRunning()` define hasta cuándo: `GameStart`, `InProgress`, `Reconnect`,
  `WaitingForStats` y `PreEndOfGame`. Mientras la fase sea una de esas, el
  tooltip de la bandeja sigue mostrando el matchup en vez de la fase.
- Al arrancar la partida la vista se **reimprime**, para que los tips queden al
  final de la pantalla y no enterrados bajo las líneas de fase que vienen
  después.
- Se descartan solo al volver al lobby o al empezar otra selección.
- Si la selección terminó sin que arranque la partida fue un dodge, y ahí sí no
  hay nada que conservar. El watcher llama a `OnPhase` **antes** de
  `OnChampSelectEnd`, así que se distingue un caso del otro sin hacer otro
  request.

### Cuando el rol es una conjetura

Un campeón con un solo carril posible es certeza: un Blitzcrank es el support
enemigo. Uno que se juega en varios —Morgana, Lux— es conjetura: se elige el
carril que más te importa según tu rol y el tip sale marcado con un `?` al lado
de la relación (`[duo?]`), igual que la columna de roles de la tabla. Mostrarlo
como certeza sería mentir, y no mostrarlo pierde información útil.

### El idioma

`tips.ResolveLang` elige en este orden: lo que el usuario forzó en la
configuración, **el idioma del cliente de LoL** (`Client.Locale`), y el de
Windows (`GetUserDefaultLocaleName`).

El del cliente le gana al del sistema a propósito: si alguien juega con el juego
en inglés, los nombres de campeón que ve en pantalla son los ingleses, y un tip
en español hablando de "Nunu y Willump" no le sirve. El endpoint del locale
**no está verificado contra un cliente real**, así que si falla devuelve `""` y
la cadena sigue sin romperse.

Los textos derivados salen de plantillas (`lang.go`), así que agregar un idioma
cuesta traducir unas veinte frases más un archivo de fichas — no la base entera.

**La interfaz usa el mismo idioma, por otro camino.** `main` llama a
`ui.SetLang` con el valor que resolvió `ResolveLang`: una vez al arrancar (sin
el cliente, que puede no estar abierto), otra al conectar —ahí ya pesa el idioma
del cliente— y otra al guardar el panel. Los textos de la interfaz no salen de
un catálogo sino de llamadas `ui.T("...", "...")` con las dos versiones en el
lugar donde se usan ([ADR 0015](adr/0015-dos-textos-por-cadena-en-vez-de-catalogo.md)).

El idioma de la interfaz es estado global del paquete `ui` y no un parámetro,
porque un `WndProc` lo llama Windows sin contexto propio. La consecuencia a
tener presente: `printView` recibe el idioma de los tips por parámetro pero el
de su tabla del global. En producción los fija el mismo valor; en un test hay
que ponerlo a mano.

### Las cuatro capas de un tip

Para cada enemigo se busca algo que decir, de lo más específico a lo más
general, y sale **la primera capa que tenga contenido**
([ADR 0017](adr/0017-los-numeros-de-riot-antes-que-una-tabla-nuestra.md)):

| Capa | Archivo | Cubre | De dónde sale |
| --- | --- | --- | --- |
| 1. Fichas | `cards_es.go` / `cards_en.go` | **todos** | escritas a mano |
| 2. Atributos | `attrs.go` + `compare.go` | **todos** | escritos a mano, comparados contra **tu** campeón |
| 3. Números de Riot | `ratings.go` | **todos** | el cliente de LoL |
| 4. Clase | `classes.go` | **todos** | el catálogo del cliente |

Las capas 3 y 4 son las que hacen que la app **sirva sin IA y sin internet**.
La 3 dispara solo en los extremos (un 1 o un 3 en los números de Riot): con un
2 no se puede afirmar nada, y "tiene algo de movilidad" no le sirve a nadie.

El reparto del presupuesto de pantalla es **por enemigo, no por relación**:
una vuelta le da una línea a cada rival —primero a los que se pudieron ubicar
en la composición, después al resto— y recién en la vuelta siguiente reparte
las segundas. Con cinco rivales y seis líneas, que uno se lleve dos antes de
que otro diga algo deja campeones mudos, que es lo que más se nota.

Aparte de las cuatro hay un tip de composición —si casi todo el daño enemigo
es de un tipo, avisarlo— que no habla de un campeón sino del equipo. Va
primero y fuera del reparto por relaciones, con la etiqueta `[composicion]` y
sin nombre de campeón: los dos renderers toleran un `Advice` con `Enemy`
vacío.

Los números de Riot los completa `Client.FillRatings` **antes** de llamar a
`Advise`, y se cachean por proceso: cada campeón se pide una sola vez. Si el
endpoint falla quedan en cero y la capa simplemente no sale.

### Las fichas son datos escritos a mano

`cards.go` es una **semilla**, no la base completa. El programa funciona con lo
que haya: sin ficha no hay tip, y no mostrar nada es un estado aceptable. Dos
reglas al agregar una: que diga qué hacer y no qué hace la habilidad, y que sea
cierto en varios parches. Hay un test que verifica el formato de cada ficha —
largo, puntuación, relaciones válidas, claves normalizadas — porque es data
escrita a mano y un error de tipeo no se nota leyendo.

Los textos van en **castellano correcto, con acentos y eñes**, porque terminan
en una UI y en prompts. El que degrada a ASCII es `printView`, con `asciiFold`:
la consola de Windows no siempre está en UTF-8 y ahí un "daño" sale como basura.
Hay un test que falla si algo no ASCII llega a la salida de consola.

## 11. La capa de IA

`internal/llm` reescribe los tips que ya resolvió `internal/tips`. El por qué
está en el [ADR 0014](adr/0014-la-ia-reescribe-no-opina.md); acá va cómo.

**El modelo nunca aporta conocimiento de League.** Recibe los tips
deterministas como únicos hechos y devuelve uno por cada uno, en el mismo orden.
Las etiquetas, el orden y la marca de conjetura las decide `internal/tips`.

```
tips.Advise()  ──>  llmRequest()  ──>  Rewrite()  ──>  withLines()
  (determinista)      (los hechos)      (el modelo)    (mismo orden,
   ya en pantalla                                        texto nuevo)
```

`tipUpgrader` en `cmd/loltips` es el que hace cumplir las garantías: **2 s de
debounce** (durante la selección los picks cambian seguido y la llamada que vale
es la última, así que la anterior se cancela) y **4 s de timeout**. Si no llega
o la respuesta no cierra, no pasa nada: lo determinista ya está en pantalla
desde el primer segundo.

Dos reglas más, que salieron de mirar una partida real donde se gastaron
**nueve llamadas en una sola champ select**:

- **No se pide nada hasta que la composición enemiga esté completa.** Mientras
  los picks llegan, los tips cambian con cada uno: reescribir textos que en
  diez segundos ya no van a estar es gastar llamadas. Los tips deterministas
  se ven igual desde el primer pick.
- **Lo ya reescrito no se vuelve a pedir** (`tipUpgrader.hecho`, indexado por
  idioma, campeón propio, rol y texto original). Esto no es solo ahorro: sin
  la caché, el mismo tip cambiaba de redacción en cada actualización, delante
  de alguien que lo estaba leyendo. Se aplica **antes** de mostrar, así no hay
  parpadeo entre la versión cruda y la reescrita.

### Dos cosas que solo aparecieron llamando a la API de verdad

1. **El razonamiento viene activado por default** y se come todo el
   `max_tokens` pensando: la respuesta llega con `stop_reason: max_tokens`,
   `thinking_tokens: 184` de 184 pedidos, y **cero líneas de texto**. Hay que
   mandar `thinking: {"type": "disabled"}`. Con eso, la misma llamada tarda
   0,95 s.
2. **`temperature` está deprecado** para esos modelos y la API responde 400.

Los tests con servidor falso no podían encontrar ninguna de las dos: responden
lo que *nosotros creemos* que el proveedor responde. Para eso está el test
opt-in (`LOLTIPS_LLM_E2E=1`), que llama al proveedor configurado de verdad.
Ambas cosas tienen ahora un test de regresión contra el servidor falso.

### Los proveedores

| Proveedor | Protocolo | Autenticación |
| --- | --- | --- |
| Anthropic | `POST /v1/messages` | header `x-api-key` |
| OpenAI | `POST /v1/chat/completions` | `Authorization: Bearer` |
| Modelo local | `POST /v1/chat/completions` | ninguna |

El modelo local y OpenAI comparten implementación porque Ollama y LM Studio
hablan el protocolo de OpenAI.

### Elegir el modelo

El panel tiene un campo **Modelo**, opcional. Si queda vacío:

- con Anthropic se usa `claude-haiku-5-5`, el más rápido y barato, que es lo que
  corresponde para reescribir;
- con el modelo local y con OpenAI **se le pregunta al servidor por su lista**
  (`GET /v1/models`).

Esa lista no se puede tomar como viene. Un servidor local tiene dos o tres
modelos y cualquiera sirve, pero OpenAI devuelve cientos, incluidos los de
embeddings, audio e imágenes, que no pueden contestar un chat. Así que se
descarta lo que claramente no sirve y se prefiere lo que el nombre delata como
chico y rápido (`nano`, `mini`, `haiku`, `8b`...).

Verificado contra un servidor de prueba que devolvía
`[nomic-embed-text, llama3.2:3b]`: eligió el segundo. Tomar "el primero de la
lista" habría intentado pedirle un chat a un modelo de embeddings.

### El botón Probar

Hace una llamada de verdad con la configuración que está en pantalla, y
recorre la cadena entera: la key, el descubrimiento del modelo, el pedido y el
parseo de la respuesta. Usa la key escrita en el campo y, si está vacío, la que
ya estaba guardada: así se puede probar una key antes de guardarla, que es el
orden en que uno quiere hacer las cosas.

**Muestra solo si funciona o no**, y el error cuando no. Antes mostraba el
modelo que contestó y el tip que escribió, con el argumento de que ver un tip
de verdad es la única prueba real; en la práctica es información de desarrollo
y el usuario solo necesita saber si puede seguir. Por eso `llm.Probe` devuelve
nada más que un `error`.

Mientras dura la llamada la ventana se queda quieta, y es deliberado: la
alternativa es marshalar el resultado al hilo de la UI desde otra goroutine, y
para algo que el usuario dispara a mano y tarda unos segundos no vale la
complejidad. Lo que sí hace falta es que el botón diga "Probando...", con un
`UpdateWindow` que fuerce el repintado **antes** de bloquear.

### La API key

Se lee **en el momento de la llamada** y solo va al header. Los errores
incluyen el mensaje del proveedor, porque es el que dice "key inválida" o "sin
crédito", pero nunca los headers; hay un test que falla si la key aparece en un
error.

El panel ataja de antemano la confusión más fácil: elegir un proveedor y pegar
la key de otro. Los prefijos (`sk-ant-`, `sk-proj-`) son públicos y estables, y
sin ese chequeo el síntoma aparece mucho después, como un 401 que no se parece
en nada a la causa. Pasó de verdad durante el desarrollo.

## Qué no está cubierto por los tests

Los tests usan sesiones sintéticas, así que **el formato real de las respuestas
de la LCU no está verificado automáticamente**. Si Riot cambia un nombre de
campo, los tests siguen pasando y la app deja de andar.

Si tocás los structs de `models.go`, probá contra una partida real.
