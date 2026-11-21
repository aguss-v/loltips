# 0013. Derivar tips de atributos del campeón, no escribirlos par por par

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

El [ADR 0012](0012-tips-por-relacion-no-por-carril.md) bajó el costo de los
datos de 170×170 pares a unos 170 campeones × unas pocas relaciones. Eso alcanza
para los consejos sobre el enemigo —"no te pares a campo abierto contra
Blitzcrank"— pero deja afuera una clase entera de consejo: **el que depende de
quién sos vos**.

El pedido que lo hizo evidente, textual: *"soy Vayne contra Morgana: es lenta,
presionala pero esquivá su CC en forma de inmovilizarte"*.

Ese consejo no es un dato sobre el par (Vayne, Morgana). Son dos cosas
derivables:

- "es lenta" sale de **comparar la movilidad de los dos**;
- "esquivá su inmovilización" sale de que **su kit tiene una raíz**.

Escribirlo como ficha del par significa volver al problema de 170×170, ahora
multiplicado por las relaciones. Y el mismo consejo valdría para Ezreal contra
Morgana, para Kai'Sa contra Veigar, y para cientos de combinaciones más.

## Alternativas consideradas

**Fichas por par para los matchups que importan** (la capa 2 del 0012). Sigue
siendo la respuesta correcta para las interacciones específicas, pero no escala
a "cómo jugarle" en general: la mayoría de los carriles no tiene una regla
propia, tiene una comparación.

**Que lo haga el LLM con los nombres de los campeones.** "Sos Vayne contra
Morgana, dame tres tips." Es lo más corto de implementar y lo más peligroso:
el modelo tendría que *saber* de League, y ahí es donde inventa. Va en contra
de la decisión del 0012 de que la IA redacta y no aporta conocimiento.

**Describir a los campeones y calcular la comparación.** Más modelado, pero los
datos son pocos, estables y verificables.

## Decisión

Una capa intermedia —**1.5**, entre las fichas y los overrides por par— que
describe cada campeón con cuatro atributos y deriva los consejos comparando el
tuyo con el del enemigo.

Los atributos (`internal/tips/attrs.go`):

| Atributo | Valores | Para qué |
| --- | --- | --- |
| `Mobility` | low, medium, high | si lo podés presionar, y si vos podés escapar |
| `Reach` | melee, short, long | quién gana el cambio de golpes de frente |
| `Spike` | early, mid, late | cuándo conviene pelear |
| `Kit` | root, hook, stun, engage, execute, invisible | qué hay que esquivar |

**El cero significa "no sé", y las reglas que necesitan un dato que falta se
saltean solas.** Sin eso, un campeón sin atributos saldría descrito como "poco
móvil y cuerpo a cuerpo" por el valor cero: inventar por omisión.

Las reglas comparativas viven en `compare.go` y están en orden de utilidad: qué
te mata, si tenés escape, dónde tenés ventaja, y cuándo pelear. De las tres
variantes de CC sale **una sola**: tres líneas diciendo "esquivá su CC" no son
tres consejos.

**Lo escrito a mano le gana a lo derivado.** Si un campeón ya tiene ficha, esa
va primero. Y `cardsCover` dice qué amenazas del kit ya explicó la ficha, para
que la capa derivada no repita lo mismo con otras palabras: la ficha del
Blitzcrank ya dice cómo pararse frente al gancho, así que "esquivá su agarre"
no agrega nada. Esa tabla es **una sola y neutral al idioma**: el texto cambia,
lo que cubre no.

**Nada de estilo de juego.** Los atributos son propiedades del campeón, no
preferencias. "Es poco móvil" es verificable; "jugá agresivo" es una opinión y
no entra.

### Y resolvió el idioma casi de regalo

Los textos derivados **no se escriben, se generan de plantillas**. Agregar un
idioma cuesta traducir unas veinte frases en `lang.go`, no la base de fichas
entera. Es la razón por la que la internacionalización entró en el mismo paso:
sin esta capa, cada tip nuevo multiplicaba el trabajo de traducción.

## Consecuencias

**A favor:**

- Cubre a los ~145 campeones que todavía no tienen ficha: sin atributos no hay
  tip, pero los atributos son muchísimo más baratos de escribir que la prosa.
- Los consejos ahora dependen de con qué estás jugando, que era lo que faltaba.
- Los atributos envejecen con los reworks, no con el meta: que Morgana no tenga
  dash es más estable que en qué carril se juega.
- La IA queda todavía más acotada: recibe hechos *y* comparaciones ya resueltas.

**En contra:**

- Los atributos son una simplificación grosera. Un campeón no es cuatro enums,
  y va a haber casos donde la comparación diga algo tibio o apenas incorrecto.
  La defensa es que las reglas son pocas y conservadoras, y que lo escrito a
  mano siempre tiene prioridad.
- **El presupuesto de pantalla es el cuello de botella real.** Con seis líneas y
  tres relaciones relevantes entran dos tips por relación, así que no todo lo
  que aplica se ve. Qué sale depende del orden de prioridad y de `MaxAdvice`;
  son los dos únicos valores que hay que tocar para cambiar el balance.
- Clasificar el kit de un campeón tiene zona gris: un silencio no es un
  aturdimiento pero se parece, y el agarre de Darius no es el de Blitzcrank.

**A revisar si:** aparecen consejos que suenan genéricos o tibios. Sería la
señal de que faltan fichas escritas a mano para esos campeones, no de que la
capa derivada esté mal.
