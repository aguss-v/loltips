# 0012. Los tips se arman por relación con cada enemigo, no por matchup de carril

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

El plan original era una base de tips con **clave de cuatro niveles**:
`[mi campeón][mi rol][enemigo][rol enemigo]`. O sea, un modelo de duelo de
carril: Darius contra Garen en top.

Ese modelo está mal, y se ve con un ejemplo: **si sos ADC, tu carril lo define
más el support enemigo que el ADC enemigo.** Un Blitzcrank cambia por completo
cómo tenés que pararte, y no aparece en ninguna celda de
`[Jinx][bottom][Caitlyn][bottom]`. Lo mismo con la jungla: lo que te mata en el
minuto 3 no es tu rival de carril, es el jungla enemigo llegando por detrás de
tu torre. Un tip que solo mira el duelo de carril se pierde justamente lo que te
hace perder la partida.

Aparte, la clave de cuatro niveles explota: 170 campeones × 170 × roles es un
espacio que no se puede llenar a mano ni mantener parche a parche.

## Alternativas consideradas

**Tabla de matchups 1v1** (el plan original). Simple de consultar, pero
incompleta por diseño y con un espacio de datos inmanejable.

**Tabla de composición completa.** Indexar por los cinco campeones enemigos.
El espacio es 170⁵: ni siquiera se plantea.

**Pasarle la composición entera a un LLM y que escriba los tips.** Resuelve el
problema de la composición sin autorar ni un dato, y es el camino más corto a
algo que parece funcionar. Dos problemas serios: un tip inventado, en una
partida, es **peor que no mostrar nada** — alguien va a jugar en base a eso; y
cuesta plata y latencia en cada champ select.

**Fichas por campeón y relación, con overrides por par.** Más trabajo de
modelado, pero datos autorables de a poco y verificables.

## Decisión (propuesta)

**La unidad del tip no es el par de campeones, es `(campeón enemigo, relación
con vos)`.**

La observación que lo habilita: *"esquivá la Q de Blitzcrank cuando no tengas
minions adelante"* es el mismo consejo si sos Jinx o si sos Caitlyn. La enorme
mayoría de los tips útiles son propiedades del campeón enemigo y del rol que
cumple respecto de vos, no de la combinación exacta. Eso baja los datos de
170×170 a unos 170 × un puñado de relaciones.

**Las relaciones:**

| Relación | Qué significa |
| --- | --- |
| `lane` | tu rival directo de carril |
| `jungle` | el jungla enemigo: ganks, dives, invades |
| `partner` | el acompañante de tu rival (el support enemigo si sos ADC, y al revés) |
| `roamer` | mid o support enemigo que puede rotar a tu carril |

**El mapa de relevancia por rol**, ordenado por lo que más importa:

| Tu rol | A quién hay que mirar, por orden |
| --- | --- |
| Top | top enemigo (`lane`), jungla (`jungle`), mid que puede rotar (`roamer`) |
| Jungla | jungla enemigo (`jungle`), support enemigo (`roamer`, visión), los tres carriles (quién es gankeable y quién te castiga) |
| Mid | mid enemigo (`lane`), jungla (`jungle`), support enemigo (`roamer`) |
| ADC | **support enemigo (`partner`)**, ADC enemigo (`lane`), jungla (`jungle`) |
| Support | support enemigo (`lane`), ADC enemigo (`partner`), jungla (`jungle`) |

En la fila del ADC el support enemigo va **primero**, antes que el ADC rival. No
es un detalle de orden: es el reconocimiento de que en bot el 2v2 es la unidad
real, y de que el que te mata en el minuto 2 casi nunca es el ADC.

**Tres capas, en este orden:**

1. **Fichas por campeón y relación.** Qué habilidad esquivar, cuándo tiene su
   pico de poder, cómo gankea. Datos escritos a mano, incrementales.
2. **Overrides por par**, solo donde la interacción específica importa de verdad
   (los pocos matchups con una regla propia). Disperso por diseño: si no hay
   override, se usa la ficha.
3. **El LLM redacta, no inventa.** La capa de IA recibe las fichas que
   aplican y las ordena, resume y adapta al caso. Es la diferencia entre una IA
   que acomoda hechos verificados y una que improvisa consejos de juego.

Se muestran **tres o cuatro tips**, no todos los que apliquen: el valor está en
el orden de prioridad, no en el volumen.

**Las fichas se indexan por el `alias` de Riot, nunca por el nombre.** El
catálogo de campeones que sirve el cliente viene **en el idioma del cliente**:
en una instalación en español, "Nunu & Willump" llega como "Nunu y Willump". Una
tabla indexada por nombre funciona en inglés y no encuentra una sola ficha en
cualquier otro idioma. El alias (`LeeSin`, `MonkeyKing`) es estable, así que
`lcu.Champion` expone los dos: `Name` para mostrar y `Alias` para buscar.

## Al implementarlo

Tres cosas cambiaron respecto de la propuesta, y quedan acá para que el registro
no mienta:

1. **Apareció una quinta relación, `laner`**: un carril enemigo visto desde la
   jungla. La propuesta tenía cuatro y la fila del jungla no entraba en ninguna.
2. **El reparto es round-robin, no un orden.** Con cuatro líneas de presupuesto
   y dos fichas por campeón, ordenar por prioridad hacía que los dos tips del
   support enemigo tapen por completo al jungla que te va a gankear. Ahora sale
   uno de cada relación en orden de prioridad y recién después el segundo de las
   más importantes. Cuando el espacio es chico, repartir vence a ordenar.
3. **La resolución de relaciones no necesita la inferencia de roles completa**
   para la mayoría de los casos, que era lo que parecía bloquear todo: si el
   campeón enemigo tiene un carril inequívoco —un Blitzcrank solo se juega de
   support—, la relación sale de ahí. La inferencia sigue haciendo falta para los
   campeones que se juegan en varios carriles (Lux, Morgana), que por eso no
   están en la tabla de carriles canónicos: hasta que exista, sus fichas no se
   muestran, que es mejor que mostrarlas bajo la relación equivocada.

## Consecuencias

**A favor:**

- Los datos se pueden escribir de a poco y el producto sirve desde la primera
  ficha. Sin ficha no hay tip, y no mostrar nada es un estado aceptable.
- Cada tip puede decir de dónde sale, así que es auditable y corregible.
- Acota a la IA al trabajo en el que no se equivoca (redactar) y la saca del que
  sí (saber de League).
- Modela el juego como es: la composición enemiga, no cinco duelos aislados.

**En contra:**

- **Depende de inferir los roles del equipo enemigo**, que la LCU no da. Deja de
  ser un ítem pendiente del roadmap y pasa a ser un bloqueante: sin saber cuál
  de los cinco es el support, no hay relación `partner` que resolver.
- La tabla de roles típicos por campeón **envejece con cada parche**, y hay
  campeones que se juegan en tres carriles distintos según el meta.
- Las fichas son trabajo de autoría manual, y es ahí donde el producto se gana o
  se pierde. El modelo de datos es la parte fácil.

**A revisar si:** la autoría a mano no escala, o si aparece una fuente de datos
de matchups con licencia usable.

## Addendum (2026-11-27): la relevancia elige, pero no ordena la pantalla

La relevancia de la relación sigue decidiendo **qué** tips entran en el
presupuesto. Lo que ya no decide es **en qué orden se dibujan**.

El motivo es que la relación de un rival cambia sola mientras la champ select
avanza: un campeón que entró como `roamer` pasa a `lane` cuando los picks
siguientes dejan deducir mejor los carriles, y un rival recién elegido puede
nacer con una relación más relevante que la de alguien que ya está en pantalla.
Ordenar por relevancia en cada render hace que las tarjetas se muden solas, y
desde la ventana eso no se lee como "hay información nueva": se lee como que el
texto que estabas leyendo se mueve. El usuario lo reportó tres veces mirando
partidas reales.

Desde `internal/ui/tipswindow_windows.go` (`estabilizar`), la ventana recuerda
el orden en que cada campeón apareció y lo respeta: el que ya está se queda
donde está, y el que llega va al final. El orden deja de ser el ideal y pasa a
ser el único que se puede leer mientras cambia.

Por el mismo motivo, la lectura con IA se dibuja **última**: tarda unos
segundos en llegar, así que arriba empujaba todo hacia abajo justo cuando la
persona había empezado a leer.
