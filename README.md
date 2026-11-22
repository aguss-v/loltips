# LolTips

**Tips para jugar contra cada campeón enemigo, directo en la pantalla de selección de campeones.**

Mientras elegís campeón, LolTips te dice qué tener en cuenta contra cada rival:
qué habilidad esquivar, cuándo te puede matar, qué no hacer en los primeros
minutos. Gratis, open source y liviano.

> **Versión temprana.** Ya detecta la selección de campeones y te muestra los
> tips en una ventanita al costado. Lo que falta: la base de tips cubre unos
> treinta campeones por ahora, y los tips generados con IA todavía no están.

---

## Instalación

No hay instalador y no hace falta. Es **un solo archivo**:

1. Entrá a [la página de descargas](https://github.com/aguss-v/loltips/releases/latest).
2. Bajá `loltips.exe`.
3. Guardalo donde quieras (el Escritorio está bien) y hacele doble clic.

Eso es todo. No se instala nada, no toca el registro de Windows y no necesita
permisos de administrador. Para desinstalarlo, borrá el archivo.

> **Windows te va a avisar que no reconoce la aplicación.** Es normal: el aviso
> aparece con cualquier programa que no esté firmado con un certificado pago.
> Hacé clic en *Más información* → *Ejecutar de todas formas*. Si preferís no
> confiar en un binario, podés [compilarlo vos mismo](CONTRIBUTING.md) — el
> código está acá y se compila con un solo comando.

## Cómo se usa

1. Hacele doble clic a `loltips.exe`. **No abre ninguna ventana**: queda un
   ícono al lado del reloj, abajo a la derecha.
2. Abrí League of Legends e iniciá sesión. LolTips se conecta solo.
3. Entrá a una partida. Al llegar a la selección de campeones se abre una
   ventanita al costado con los tips, y se va actualizando con cada pick.

La ventana **no te roba el foco**: aparece sin interrumpirte mientras elegís.
Y los tips **no se van cuando arranca la partida**: quedan durante la pantalla
de carga, que es justamente cuando hay tiempo de leerlos. Si la cerraste y
querés volver a verla, clic derecho en el ícono → *Ver los tips*.

Ese mismo menú tiene la configuración y la opción de salir.

Podés dejarlo abierto todo el tiempo: mientras no estés en selección de
campeones casi no consume nada (unos 15 MB de memoria).

### Si preferís la terminal

```powershell
.\loltips.exe -console
```

Así corre en primer plano y escribe la tabla completa con los dos equipos:

```
========================================================================
 CHAMP SELECT - Ranked Solo/Duo (Summoner's Rift) - BAN_PICK - quedan 24s
========================================================================
  ROL  TU EQUIPO             ENEMIGO             ROL
  ---  ---------             -------             ---
  TOP  Darius                Garen               ?
  JGL  Amumu                 Lee Sin             ?
  MID  Zed                   Veigar              ?
  BOT  Jinx (hover)  <- VOS  Caitlyn             ?
  SUP  Thresh                Blitzcrank (hover)  ?

  Vos: Jinx (hover) en BOT

  TIPS
  [duo] Blitzcrank: No te pares a campo abierto: su gancho es el inicio
                    de casi todas sus muertes. Tene minions o pared
                    entre los dos.
  [carril] Caitlyn: Tiene el rango mas largo del carril: de frente no
                    vas a ganar un cambio de golpes.
  [jungla] Lee Sin: Puede gankear desde el nivel 3 y pasa paredes: cuida
                    los costados del carril temprano.

  Nota: la LCU no revela los roles del equipo enemigo.
```

El support enemigo va primero, antes que tu rival directo: en bot el que te mata
en el minuto 2 casi nunca es el otro ADC.

Los campeones enemigos van apareciendo a medida que los van eligiendo.

**Los tips no se van cuando arranca la partida.** Quedan ahí durante la pantalla
de carga, que es justamente cuando hay tiempo de leerlos, y recién se renuevan
en la próxima selección de campeones.

### En qué modos funciona

| Modo | Funciona | Qué esperar |
| --- | --- | --- |
| Ranked y Normal Draft | Sí | es donde mejor anda: muestra roles y picks enemigos |
| Blind pick | Parcial | sin roles, y los picks enemigos recién al final |
| ARAM | Parcial | sin roles (el modo no tiene posiciones) |
| Practice Tool | Sí | solo tu campeón: los bots se agregan al entrar a la partida |
| Partidas personalizadas | Sí | sin roles asignados |
| Co-op vs. IA | Parcial | sin roles, y los campeones de los bots no siempre se muestran |

LolTips te avisa en pantalla cuando el modo no da roles, así no parece un error.

## Preguntas frecuentes

**¿Me pueden banear por usar esto?**
LolTips solo *lee* información que tu propio cliente de LoL ya tiene, usando el
mismo mecanismo que Blitz, op.gg, Porofessor y similares. No modifica archivos
del juego, no automatiza nada, no toca la partida en vivo y no te juega nada por
vos. Dicho eso, no estamos afiliados a Riot Games y no podemos darte garantías
en nombre de ellos.

**¿Manda mis datos a algún servidor?**
Depende de vos, y por defecto no. Los tips salen de una base local: sin tocar
nada, LolTips no se conecta a internet.

Si elegís un proveedor de IA en la configuración, se le manda **solo** la lista
de campeones de la partida y los tips que ya calculó, para que los reescriba.
Nunca tu nombre ni el de las otras personas de la partida: LolTips no los carga
ni siquiera en memoria. Y podés usar un modelo local (Ollama o LM Studio), que
no manda nada afuera.

En la configuración hay un botón **Probar**: hace una llamada de verdad y te
muestra el tip que devolvió, así sabés que funciona antes de entrar a una
partida.

**¿Funciona con el juego en pantalla completa?**
LolTips mira la *pantalla de selección de campeones*, que es parte del cliente,
no de la partida. No se dibuja encima del juego.

**¿Es un overlay?**
No, y no va a serlo. LolTips vive al costado del cliente y solo trabaja en la
selección de campeones: no se dibuja sobre el juego, no lee la partida en vivo y
no te muestra nada que no estés viendo ya en pantalla. Lo que hace es explicarte
lo que significan los campeones que el rival acaba de elegir.

**¿Hace que el juego vaya más lento?**
No debería. Es un programa chico que pregunta algo al cliente una vez por
segundo mientras estás eligiendo campeón, y cada 3 segundos el resto del tiempo.

**¿Mac o Linux?**
Todavía no. Por ahora solo Windows.

## Si algo no funciona

**Pasás el mouse por el ícono y dice "esperando el cliente de LoL".**
Asegurate de que el cliente esté abierto y con la sesión iniciada. LolTips
reintenta cada 3 segundos, así que no hace falta reiniciarlo. El ícono siempre
dice en qué está: esperando, conectado, o en qué parte de la partida estás.

**Dice "lockfile obsoleto".**
Pasa cuando el cliente de LoL se cerró de golpe la última vez. Abrí el cliente
de nuevo y se arregla solo.

**Dice que no encuentra el cliente de LoL.**
Indicale la carpeta vos. Abrí el panel de configuración:

```powershell
.\loltips.exe -config
```

Se abre una ventana con el botón *Buscar...* para elegir la carpeta donde está
`LeagueClient.exe` (y uno de *Detectar*, por si la encuentra sola). Queda
guardada: no hay que repetirlo.

Si preferís la terminal, `.\loltips.exe -paths` lista dónde buscó, y también
podés pasarle la carpeta por variable de entorno:

```powershell
$env:LOLTIPS_LEAGUE_DIR = "D:\mi\ruta\League of Legends"
.\loltips.exe
```

Y si te pasa, [contanos](https://github.com/aguss-v/loltips/issues) dónde lo
tenés instalado así lo detectamos automáticamente en la próxima versión.

**Dice algo sobre el certificado.**
Significa que LolTips no pudo confirmar que está hablando con el cliente de LoL
de verdad. Lo más probable es que Riot haya cambiado su certificado y que haya
que actualizar LolTips: fijate si hay una versión nueva. Como último recurso
existe `-skip-cert-check`, que conecta sin esa verificación.

**Otra cosa.**
[Abrí un issue](https://github.com/aguss-v/loltips/issues) contando qué pasó y
qué dice la ventana. Con eso alcanza.

## Qué viene

- [x] Detectar la selección de campeones y los campeones de la partida
- [x] Panel de configuración: carpeta de LoL, proveedor de tips y API key
- [x] Correr con un ícono en la bandeja, sin ventana de terminal
- [x] Tips según la composición enemiga, no solo contra tu rival de carril
- [ ] Ampliar la base de tips (hoy hay una semilla de campeones)
- [ ] Adivinar los roles de los campeones que se juegan en varios carriles
- [x] Tips reescritos con IA, con el proveedor a elección (incluido uno local)
- [x] Ventana compacta al costado del cliente, nunca encima del juego
- [ ] Tus propias notas por matchup

## Para desarrolladores

- [CONTRIBUTING.md](CONTRIBUTING.md) — cómo compilar, correr los tests y colaborar
- [docs/architecture.md](docs/architecture.md) — cómo funciona por dentro
- [docs/adr/](docs/adr/) — por qué está hecho así: el registro de decisiones de diseño

## Licencia

[MIT](LICENSE). Proyecto personal sin fines de lucro.

LolTips no está afiliado, asociado, autorizado ni respaldado por Riot Games.
League of Legends es una marca registrada de Riot Games, Inc.
