# 0010. Sanitizar el texto de la LCU en el borde del paquete

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

LolTips muestra tres textos que vienen de la LCU: los nombres de campeón, el
nombre de la cola y del mapa, y la fase del timer. Hoy salen por `fmt.Fprintf` a
una terminal de Windows.

Un string con un `\x1b` adentro no es texto en una terminal: es una **secuencia
de escape**. Con eso se borra la pantalla, se mueve el cursor, se reescribe el
título de la ventana y, en varias terminales, se escribe el portapapeles (OSC
52). Los caracteres de formato Unicode (zero-width, overrides de
bidireccionalidad) son la otra mitad del problema: permiten que lo que se ve no
sea lo que dice el dato.

¿De dónde saldría un string así, si la LCU es el cliente de LoL corriendo en la
misma máquina?

- Con `-skip-cert-check` ([0003](0003-verificar-certificado-y-solo-loopback.md)),
  cualquier proceso local que tome el puerto puede responder lo que quiera.
- Un cliente modificado no es un escenario de película.
- Y sobre todo: en la Fase 2 estos mismos strings van a entrar a un **prompt de
  LLM** y a una UI. Un nombre de campeón que en realidad es una instrucción es
  inyección de prompt, y el lugar para cortarla es antes de que el dato circule.

No es una vulnerabilidad urgente — hoy requiere un flag que el usuario tiene que
pasar a mano — pero es de las que se arreglan barato ahora y caro después.

## Alternativas consideradas

**No hacer nada.** La LCU es local y el certificado ya prueba quién contesta.
Defendible hoy; no en la Fase 2.

**Escapar al imprimir.** El lugar natural, pero hay que acordarse en cada
`printView`, en cada widget de la UI y en cada prompt. El modo de falla es
olvidarse, y es silencioso.

**Validar contra el catálogo de campeones.** Aceptar solo nombres que estén en
`champion-summary.json`. No sirve: el catálogo es justamente una de las fuentes
que hay que limpiar.

**Limpiar al entrar, en el borde del paquete.** Tres puntos de entrada, una
función, y todo lo que consuma `internal/lcu` lo hereda sin enterarse.

## Decisión

`sanitize()` (en `sanitize.go`) saca los caracteres de control y los de formato
Unicode, descarta los bytes UTF-8 inválidos y recorta a 64 caracteres. Se aplica
en los tres únicos lugares por donde el texto de la LCU entra al programa:

| De dónde viene | Dónde se limpia |
| --- | --- |
| nombres de campeón (`champion-summary.json`) | `ChampionCatalog()`, al armar el caché |
| `timer.phase` de champ select | `BuildView()` |
| nombre de cola y de mapa | `GameflowSession.Mode()` |
| la fase del flujo de juego (`gameflow-phase`) | `GameflowPhase()` |

(La cuarta apareció después, revisando la integridad: la fase se imprimía en la
consola y se empezó a mostrar en el tooltip de la bandeja, y no estaba cubierta.
Es exactamente el modo de falla que esta decisión quería evitar — acordarse en
cada lugar — y la razón de que la lista viva en un solo lado.)

`assignedPosition` no pasa por ahí porque ya pasa por `ParsePosition`, que es una
lista blanca y descarta lo que no reconoce.

El tope de 64 caracteres es una decisión aparte, metida en la misma función: el
nombre de campeón más largo ("Nunu & Willump") son 14 caracteres, así que un
valor de 10 KB no es un nombre, y acotarlo evita que rompa la tabla.

## Consecuencias

**A favor:**

- Ningún consumidor de `internal/lcu` —la terminal de hoy, la UI y los prompts
  de la Fase 2— tiene que acordarse de nada.
- Son tres líneas de llamada y una función de 25, con test que recorre cada
  categoría de carácter.

**En contra:**

- Si Riot algún día usa un carácter de formato legítimo en un nombre, lo
  perdemos. Ninguno de los campeones actuales lo necesita.
- Un dato corrupto se muestra "limpio" en vez de fallar fuerte, así que no nos
  vamos a enterar por la pantalla. Es la contracara buscada: preferimos degradar
  antes que cortar, igual que cuando falta el catálogo.
- El tope de 64 recortaría un nombre de cola muy largo. El más largo hoy ronda
  los 30 caracteres.
