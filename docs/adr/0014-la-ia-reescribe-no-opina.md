# 0014. La IA reescribe, no opina: razonamiento apagado, timeout y fallback

- **Estado:** Aceptada, ampliada por [0019](0019-la-lectura-de-la-partida.md)
- **Fecha:** 2026-11-22

## Contexto

El [ADR 0012](0012-tips-por-relacion-no-por-carril.md) reservó una tercera capa
para el modelo de lenguaje y dejó escrita la regla: *"el LLM redacta, no
inventa"*. Esto es su implementación, y lo que aprendimos al llamar a la API de
verdad.

Dos restricciones mandan sobre todo lo demás:

1. **Un tip falso, en una partida, es peor que no mostrar ningún tip.** Alguien
   va a jugar en base a eso.
2. **El presupuesto de tiempo son los primeros segundos de la selección de
   campeones.** Un consejo que llega en el segundo 18 de 20 no sirve, aunque
   sea mejor.

## Alternativas consideradas

**Pasarle los nombres de los campeones y pedirle los tips.** "Sos Vayne contra
Morgana, dame tres consejos." Es lo más corto de implementar y lo que hace que
el modelo tenga que *saber* de League — exactamente donde inventa. Descartado
por la restricción 1.

**No usar IA.** Defendible: las fichas y la capa derivada ya dan tips útiles. Lo
que se pierde es la adaptación al campeón propio y la redacción natural, que es
donde un modelo chico sí aporta.

**Que reescriba hechos ya resueltos.** Más piezas, pero el modelo trabaja en lo
único que hace sin equivocarse.

## Decisión

**Contrato uno a uno.** Entran N hechos, tienen que salir N líneas en el mismo
orden. Las etiquetas, el orden y la marca de conjetura las decide
`internal/tips` y el modelo no las toca. Validar eso es **contar líneas**, así
que no hay que parsear nada que el modelo pueda inventarse. Si la cantidad no
coincide, se descarta la respuesta entera.

**Razonamiento apagado explícitamente.** No es una optimización de costo: con el
default del modelo, la llamada vuelve así —

```json
"content": [{"type": "thinking", ...}]
"stop_reason": "max_tokens"
"output_tokens_details": {"thinking_tokens": 184}   // de 184 pedidos
```

— es decir, **cero líneas de texto**: se gastó todo el presupuesto pensando. Con
`thinking` en `disabled`, la misma llamada devuelve las dos líneas en **0,95 s**
con 0 tokens de pensamiento. Y conceptualmente es lo correcto: esto es
reescritura, no razonamiento.

**Sin `temperature` para Anthropic.** La API la rechaza con un 400
(`` `temperature` is deprecated for this model ``). No se pierde nada: la
consistencia la dan el prompt acotado y el contrato uno a uno.

**Lo determinista primero, siempre.** Los tips de las fichas se muestran al
instante y la IA los reemplaza después, si llega. Con **2 segundos de debounce**
—durante la selección los picks cambian seguido y la llamada que vale es la
última— y **4 segundos de timeout**. Pasado eso, queda lo que ya estaba en
pantalla.

**El modelo más chico y rápido** de cada proveedor por default. En local,
cualquier modelo de 7-8B alcanza, que es la consecuencia práctica de haber
convertido el problema en una tarea de escritura.

**La key se lee en el momento de la llamada** desde el Credential Manager
([ADR 0004](0004-nunca-loguear-el-token-y-minimo-dato.md)) y solo va al header
de autenticación. Los errores incluyen el mensaje del proveedor —es el que dice
"key inválida" o "sin crédito"— pero nunca los headers.

**El prompt no tiene un solo dato personal**, y no por disciplina: `llm.Request`
no tiene ningún campo donde ponerlo, e `internal/lcu` nunca carga los `puuid` ni
los nombres de las otras personas de la partida. Hay un test que lo verifica.

## Consecuencias

**A favor:**

- El modelo no puede inventar un consejo, porque no se le pide ninguno.
- No puede demorar nada: lo determinista ya está en pantalla.
- No puede empeorar la salida: si la respuesta no cierra, se descarta.
- Sin internet, sin key o con el proveedor caído, el programa funciona igual.
- El prompt fijo va primero, así que el proveedor lo cachea y lo único que se
  paga por partida es el bloque de datos.

**En contra:**

- **El contrato uno a uno prohíbe condensar.** Dos fichas del mismo campeón no
  pueden volverse una línea mejor, porque la validación es por cantidad.
  Levantarlo exige parsear la estructura que devuelva el modelo, con todo lo
  que eso trae.
- Se paga una llamada por selección de campeones, y a veces el modelo no va a
  aportar nada: igual se pagó.
- **Lo único que verifica que el pedido tiene la forma que el proveedor espera
  hoy es un test opt-in** (`LOLTIPS_LLM_E2E=1`), que no corre en el CI porque no
  tiene credenciales. Los otros tests usan un servidor falso que responde lo que
  *nosotros creemos* que responde — y las dos cosas de arriba, el razonamiento y
  la temperatura, no las habría encontrado nunca.

**A revisar si:** aparece un proveedor que no hable ninguno de los dos
protocolos, o si se nota que el modelo no agrega nada sobre el texto
determinista. Lo segundo sería la señal de que conviene apagar la capa y ahorrar
la llamada.
