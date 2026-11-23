# 0018. Para aprender a jugar, no para investigar gente

- **Estado:** Aceptada
- **Fecha:** 2026-11-23

## Contexto

LolTips lee del cliente de LoL, y desde ahí se puede llegar bastante más lejos
de lo que hace hoy. La LCU expone el historial de partidas, el rango, las
runas, los hechizos y los nombres de todos los de la partida. La Riot API, con
una clave, expone todavía más de cualquier jugador.

Eso abre una puerta que conviene cerrar a propósito y por escrito: **la
diferencia entre una herramienta de aprendizaje y una de espionaje no es
técnica, es de alcance**. Las dos se construyen igual. Y la frontera se cruza de
a poco, con funciones que una por una parecen razonables: "mostrame el rango del
rival", "mostrame cuántas partidas lleva con ese campeón", "avisame si está en
mala racha".

Hay además un contexto concreto: en marzo de 2025 Riot endureció su política
sobre apps de terceros que dan información del oponente, y en octubre de 2026
empezó a bloquear el acceso a la memoria del juego. Ver
[[politica-de-riot-apps-de-terceros]] en las notas del proyecto.

## Alternativas consideradas

**No escribir nada y decidir función por función.** Es lo que veníamos
haciendo. El problema es que cada pedido llega solo y suena inocente, y sin un
criterio escrito la respuesta depende del día.

**Prohibirlo en el código.** No se puede: cualquier fork saca la restricción en
diez minutos. Lo que sí sirve es que el límite esté dicho, para que cruzarlo sea
una decisión consciente y no un descuido.

**Permitir datos del rival "públicos"** (rango, historial). Es lo que hacen
varias apps del rubro. Queda afuera igual: que sea accesible no lo hace parte
de lo que esta herramienta quiere ser, y es justo lo que la política de Riot
mira con lupa.

## Decisión

LolTips existe para que alguien **entienda la partida que está por jugar**. De
ahí salen los límites, que son parte del contrato con el usuario y están
escritos en el README:

1. **Solo lee.** No toca archivos del juego, no automatiza, no inyecta nada, no
   le manda nada al juego.
2. **Solo lo que el cliente ya te muestra en pantalla**: los campeones elegidos
   y la descripción pública que Riot hace de cada uno. Nada de runas, hechizos,
   rango, historial ni cuentas.
3. **No se investiga a nadie.** Ni la Riot API, ni perfiles, ni estadísticas de
   jugadores. Los nombres propios ni siquiera se cargan en memoria
   ([0004](0004-nunca-loguear-el-token-y-minimo-dato.md)).
4. **Termina cuando arranca la partida.** No lee la partida en vivo ni dibuja
   sobre el juego.
5. **No juega por vos.** Cero automatización.

Un pedido que cruce cualquiera de esos cinco puntos se rechaza, aunque sea
fácil de implementar. Y si Riot considera que esto está fuera de lugar, la
respuesta correcta es cambiarlo o darlo de baja, no buscarle la vuelta.

## Consecuencias

**A favor:**

- El límite está escrito, así que no se cruza por descuido ni por un PR bien
  intencionado.
- El usuario puede verificar lo que decimos: sin la Riot API y sin pedir
  nombres, no hay dónde esconder un perfilado.
- Alinea el proyecto con lo que Riot viene marcando desde 2025, sin depender de
  adivinar su próxima política.

**En contra:**

- **Deja afuera funciones que la gente va a pedir**, y que la competencia
  tiene: rango del rival, maestría con el campeón, historial. Hay que saber
  decir que no.
- Los tips no se pueden personalizar según el nivel del rival, porque no lo
  sabemos. Un consejo contra alguien que recién empieza y contra uno con mil
  partidas es el mismo.

**A revisar si:** Riot publica una política que permita explícitamente algo de
esto, o si cambia de criterio sobre las apps de información del oponente.
