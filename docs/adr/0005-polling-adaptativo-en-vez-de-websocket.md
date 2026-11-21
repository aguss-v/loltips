# 0005. Polling adaptativo en vez del WebSocket de la LCU

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

LolTips tiene que detectar cuándo el usuario entra a la selección de campeones y
seguir los picks mientras suceden. Un requisito explícito del proyecto es que sea
liviano: "bajo consumo, similar a Blitz". La app está pensada para quedar abierta
todo el día, y la mayor parte de ese tiempo no pasa nada.

La LCU ofrece dos formas de enterarse de los cambios:

- Un **WebSocket** (protocolo WAMP) que empuja eventos cuando cambia cualquier
  cosa del cliente.
- **Polling** de endpoints HTTP.

## Alternativas consideradas

**WebSocket.** Es la opción "correcta": cero latencia, cero requests
desperdiciados. Pero la LCU usa WAMP, una variante vieja y poco documentada, que
en la práctica implica implementar el subprotocolo a mano o sumar una
dependencia. Además empuja *todos* los eventos del cliente, así que hay que
filtrar bastante, y hay que manejar reconexión, backpressure y el estado inicial
(el WebSocket dice qué cambió, no en qué estado estás al conectarte).

**Polling a intervalo fijo.** Simple, pero obliga a elegir entre reaccionar
rápido (1 s todo el día, con requests al aire la mayor parte del tiempo) o
consumir poco (5 s, y la tabla aparece tarde).

**Polling adaptativo.** Dos endpoints muy baratos, con el intervalo según el
estado: lento cuando no pasa nada, rápido cuando importa.

## Decisión

Pollear `/lol-gameflow/v1/gameflow-phase` con intervalo adaptativo:

- **3 segundos** fuera de la selección de campeones. El endpoint devuelve un
  string suelto (`"Lobby"`), así que el costo es despreciable.
- **1 segundo** dentro de la selección de campeones, donde además se pide la
  sesión completa.

Y **emitir eventos solo cuando cambia algo relevante**:
`ChampSelectView.Fingerprint()` resume lo que importa (cellId, campeón, si está
bloqueado, rol) y se compara con el anterior. El timer corre cada segundo pero
los campeones no, así que la vista se emite unas pocas veces por partida y no 60.

El modo de juego se consulta una sola vez por selección de campeones y se guarda
en `watchState`.

## Consecuencias

**A favor:**

- Mucho menos código, sin dependencias, sin subprotocolo propio.
- El estado inicial es gratis: cada poll trae el estado completo, no un delta.
  Con WebSocket habría que pedirlo igual al conectarse.
- La reconexión es trivial: el próximo poll falla y se vuelve a descubrir el
  lockfile.
- El `Fingerprint` ya resuelve, de paso, el problema de la Fase 4: no regenerar
  tips con un LLM cada vez que corre el timer.

**En contra:**

- Hasta 1 segundo de latencia para ver un pick. Irrelevante para este caso de
  uso: la selección de campeones dura decenas de segundos.
- Requests al aire mientras no pasa nada: uno cada 3 segundos a un endpoint que
  devuelve un string. Medible, pero sin impacto práctico.
- Si en el futuro hiciera falta reaccionar a algo instantáneo (un hover que se
  quiere mostrar al instante), el polling se queda corto.

**A revisar si:** se agregan muchos más datos que haya que seguir en vivo, o si
el consumo resulta perceptible en máquinas modestas. El WebSocket queda como
camino de mejora, no descartado.
