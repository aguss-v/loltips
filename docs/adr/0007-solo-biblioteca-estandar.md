# 0007. Solo la biblioteca estándar de Go

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

Un requisito del proyecto es usar "solo librerías conocidas y mantenidas". La
lectura literal sería elegir librerías populares; la lectura útil es preguntarse
cuántas hacen falta.

En la Fase 1 hubo tres lugares donde la tentación de sumar una dependencia era
razonable:

- **YAML**, para leer `product_settings.yaml` del Riot Client.
- **Un cliente de LCU ya hecho.** Existen varios en Go.
- **Una librería de CLI** (cobra, urfave/cli) para los flags.

## Alternativas consideradas

**Una librería de LCU existente.** Resolvería el lockfile y la autenticación de
entrada. Pero son proyectos chicos, de mantenimiento irregular, y heredaríamos
sus decisiones justo en las dos cosas que más nos importan: casi todas hacen
`InsecureSkipVerify: true` (ver
[0003](0003-verificar-certificado-y-solo-loopback.md)) y exponen structs
completos con `puuid` y nombres de todos los jugadores (ver
[0004](0004-nunca-loguear-el-token-y-minimo-dato.md)). Son unas 200 líneas de
código que queremos controlar.

**Una librería de YAML** (`gopkg.in/yaml.v3`). Es buena y está mantenida. Pero
se necesita **una clave escalar de nivel raíz** de un archivo. Un escaneo de
líneas de 15 líneas lo resuelve, y evita traer un parser completo.

**Una librería de CLI.** `flag` de la biblioteca estándar cubre cinco flags sin
problema. Cobra tiene sentido con subcomandos, completado y ayuda jerárquica;
acá no hay nada de eso.

## Decisión

Cero dependencias externas. Todo de la biblioteca estándar.

El `go.mod` no tiene bloque `require` y **no hay `go.sum`**.

Esto no es una regla absoluta: es el default. Sumar una dependencia es válido,
pero hay que justificarlo en un ADR. El criterio: ¿resuelve un problema difícil
o solo evita escribir algo corto? Criptografía, parseo de formatos complejos o
la UI son candidatos legítimos. Un parser de YAML para una línea, no.

## Consecuencias

**A favor:**

- Nada que auditar más allá del propio código y la biblioteca estándar de Go.
  Para una app que maneja un token de autenticación, la superficie de
  dependencias *es* superficie de ataque.
- Inmune al typosquatting y a las dependencias comprometidas en la cadena de
  suministro.
- `git clone && go build` funciona sin red y sin caché de módulos.
- Un binario estático de pocos MB que arranca al instante, sin runtime. Es lo que
  hace posible la distribución de un solo archivo
  ([0008](0008-distribuir-un-solo-exe-sin-instalador.md)).
- Nada de mantenimiento por actualizaciones de dependencias ni avisos de
  seguridad de terceros.

**En contra:**

- Hay que escribir cosas que ya existen. El escaneo del YAML es la deuda más
  visible: es frágil ante cambios de formato, aunque alcanza para una clave de
  nivel raíz.
- El escaneo de líneas **no es un parser de YAML**. Si Riot anidara la clave o
  usara un bloque multilínea, deja de funcionar. Es un atajo consciente, no un
  descuido.
- La UI de la Fase 5 probablemente no se pueda hacer sin dependencias. Va a
  necesitar su propio ADR, y ese es el momento de revisar esta decisión.

**A revisar en:** la Fase 5 (interfaz gráfica) y la Fase 4 (clientes de LLM, que
igual pueden ser `net/http` a secas contra APIs REST).
