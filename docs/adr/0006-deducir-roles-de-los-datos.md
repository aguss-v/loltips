# 0006. Deducir la asignación de roles de los datos, no de una tabla de colas

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

La base de tips tiene una clave de cuatro niveles:
`[mi campeón][mi rol][campeón enemigo][rol enemigo]`. Así que los roles no son
un adorno: son parte de la clave.

El problema es que no todas las partidas tienen roles:

- **Ranked y Normal Draft** asignan posición a cada jugador de tu equipo
  (`assignedPosition`).
- **Blind pick, ARAM, partidas personalizadas, Practice Tool y co-op vs IA** no
  asignan ninguna.
- Y **en ningún modo** la LCU revela los roles del equipo enemigo:
  `assignedPosition` viene siempre vacío para `theirTeam`.

Hubo además un requisito explícito de que funcione en partidas de entrenamiento,
que son justamente uno de los casos sin roles.

Si la app muestra `?` sin más, parece un bug. Si asume que siempre hay roles, se
rompe o inventa datos.

## Alternativas consideradas

**Una tabla de ids de cola.** Mapear qué `queueId` asigna roles: 420 ranked solo
sí, 430 blind no, 450 ARAM no, 400 draft sí, 0 personalizada no, 830/840/850
co-op vs IA no... Es la solución obvia y es la peor: Riot agrega, rota y retira
colas todo el tiempo (eventos, modos temporales, Arena, Swarm). Cada cola nueva
que no esté en la tabla se clasifica mal, en silencio, y nadie se entera hasta
que un usuario lo reporta.

**Mirar el tipo de cola o el `gameMode`.** Menos valores que mantener, pero el
mismo problema de fondo: una lista blanca de strings que Riot controla y nosotros
adivinamos.

**Preguntarle a los datos.** La sesión de champ select ya dice si hay roles: si
algún aliado tiene `assignedPosition` no vacío, la cola asigna roles. Si ninguno
lo tiene, no.

## Decisión

`ChampSelectView.RolesAssigned` se calcula recorriendo los aliados y viendo si
alguno tiene posición asignada. **Cero conocimiento sobre ids de cola.**

El modo de juego (`/lol-gameflow/v1/session`) se consulta igual, pero **solo para
mostrar contexto** al usuario ("Ranked Solo/Duo", "Practice Tool"), nunca para
decidir lógica. Esa separación es el punto: la etiqueta puede estar incompleta o
equivocada sin que afecte el comportamiento.

Como corolario, **nada asume 5v5**. El Practice Tool arranca con una sola
persona y sin oponentes en esa pantalla; la vista expone `Players()` y la salida
maneja listas de cualquier tamaño, incluida una vacía.

Cuando falta un dato se dice en pantalla, con el motivo:

- sin roles en la partida → "esta partida no asigna roles (personalizada,
  Practice Tool, ARAM o blind)"
- sin oponentes todavía → "en Practice Tool y partidas con bots se agregan al
  entrar a la partida"

## Consecuencias

**A favor:**

- Funciona igual en draft, ranked, ARAM, blind, personalizadas, Practice Tool y
  co-op vs IA, sin una línea por modo.
- No se rompe cuando Riot agrega una cola. Un modo nuevo que asigne roles
  funciona el día uno, sin cambiar código.
- Se testea sin tocar la red: basta una sesión sintética con o sin
  `assignedPosition`.
- El usuario entiende qué falta y por qué, así que no lo reporta como bug.

**En contra:**

- Hay un caso borde: si la LCU llegara a mandar `assignedPosition` vacío en una
  partida que *sí* asigna roles (por ejemplo durante la fase de planificación,
  antes de que se asignen), `RolesAssigned` daría `false` por un rato. El
  síntoma sería un aviso de más, no un dato incorrecto.
- No se puede saber de antemano si una partida *va a* tener roles antes de que la
  LCU los informe.

**Lo que esto no resuelve:** los roles del equipo enemigo siguen siendo
desconocidos, y la clave de la base de tips los necesita. Inferirlos — por orden
de pick, por los roles típicos de cada campeón, y descartando los ya tomados — es
un problema aparte, de la Fase 2. Hasta entonces se muestra `?`, y habrá que
decidir qué hace el sistema cuando la inferencia no sea confiable: caer a un tip
genérico por campeón, o mostrar el matchup sin rol.
