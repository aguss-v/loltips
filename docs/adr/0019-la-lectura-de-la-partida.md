# 0019. La lectura de la partida: el único lugar donde la IA opina

- **Estado:** Aceptada
- **Fecha:** 2026-11-23

Amplía [0014](0014-la-ia-reescribe-no-opina.md), que sigue vigente para todo
lo demás.

## Contexto

El 0014 dice que el modelo reescribe y no opina, y el motivo sigue siendo
cierto: un modelo al que se le pregunta "cómo le juego a Morgana" **inventa**,
y un tip falso en una partida es peor que no mostrar nada.

Lo que cambió es lo que la gente espera. Después de usarlo, el usuario lo dijo
así: *"si bien está bueno, no hay sugerencias más parecidas a una sesión con
una IA a la que le paso la composición"*. Y tiene razón: hay una pregunta que
los datos no pueden contestar y que es exactamente la que uno le haría a
alguien que sabe — **con estos cinco enfrente, ¿cómo se juega esta partida?**.

Eso no es un hecho sobre un campeón, que es lo que el motor determinista sabe
resolver. Es una lectura de los diez juntos, y ninguna tabla de atributos la
tiene.

## Alternativas consideradas

**Derivarla de los datos, sin modelo.** Es lo que ya hace el tip de
composición ("casi todo su daño es mágico"). Llega hasta donde llegan los
números: sumar tipos de daño se puede, pero "tu equipo gana alargando y el de
ellos quiere pelear temprano" necesita entender qué hace cada campeón, y eso
no está en una escala del 1 al 3.

**Que el mismo prompt de reescritura agregue una línea de composición.** Rompe
el contrato uno a uno, que es justamente lo que hace que validar la respuesta
sea contar líneas. Mezclar lo verificado con lo opinado en la misma lista es
además lo peor para quien lee: no sabría cuál es cuál.

**Dejarlo como estaba.** Honesto y seguro, pero el producto quedaba por debajo
de lo que la misma persona puede conseguir pegando la composición en un chat.

## Decisión

Un camino aparte, `Analyze`, con su propio prompt, que devuelve **tres
oraciones**: cómo gana tu equipo, qué es lo más peligroso del rival, y qué
hacer en los primeros minutos.

Lo que lo hace aceptable:

- **Se muestra separado y marcado.** Tarjeta propia, de otro color, con la
  etiqueta *"lectura con IA"*. Los tips verificados van debajo, en blanco. La
  distinción entre dato y opinión tiene que verse sin leer la etiqueta.
- **Solo habla de lo que le pasamos**: los diez campeones y los números que da
  el cliente. El prompt le prohíbe nombrar campeones que no estén en la lista,
  y le prohíbe builds, runas, números de daño y tiempos de enfriamiento —
  justo lo que un modelo inventa con más seguridad.
- **Es opcional y no bloquea nada.** Sin proveedor configurado no existe. Si
  falla o tarda, no aparece, y los tips deterministas ya están en pantalla.
- **Una sola llamada por composición**, cacheada por la huella de los
  campeones elegidos.
- **Tres líneas.** Con treinta segundos de reloj, un párrafo no se lee.

El 0014 sigue mandando en el camino de los tips: ahí el modelo **no** aporta
conocimiento, y el contrato uno a uno no se toca.

## Consecuencias

**A favor:**

- Contesta la pregunta que la gente hace de verdad, y que el motor
  determinista no puede contestar.
- Verificado contra el proveedor real: 1,8 s y las tres oraciones salen útiles
  y sin nombrar campeones de más.
- No pone en riesgo lo que ya funciona: vive en otra tarjeta y en otro camino
  de código.

**En contra:**

- **Puede equivocarse, y ahí no hay red.** Es el único texto de la pantalla
  que nadie verificó. Por eso está marcado; quien lo lee tiene que poder
  decidir cuánto le cree.
- **Suma una llamada por partida** a quien tenga proveedor configurado.
- El modelo **se pasa del largo pedido casi siempre**, así que hay un recorte
  en la última palabra. Una oración recortada pierde su conclusión.
- La calidad depende del modelo. Con uno chico la lectura es más genérica, y
  no hay forma de detectarlo automáticamente: se nota leyéndola.

**A revisar si:** aparecen lecturas inventadas en partidas reales. En ese
caso, lo primero es acotar más el prompt; si no alcanza, sacar la tarjeta.
