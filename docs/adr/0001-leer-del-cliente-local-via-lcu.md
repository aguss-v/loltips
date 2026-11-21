# 0001. Leer del cliente local vía la LCU API

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

LolTips necesita saber, durante la selección de campeones, qué campeones y roles
hay en la partida: los 10 jugadores, y cuál es el del usuario. Esa información
tiene que llegar en tiempo real, mientras la pantalla está abierta.

Es un proyecto personal sin fines de lucro, y el requisito de no meter al usuario
en problemas con Riot es más importante que cualquier comodidad técnica.

## Alternativas consideradas

**La API pública de Riot (developer.riotgames.com).** No sirve: no expone la
selección de campeones en curso. Está pensada para datos post-partida y perfiles.
Además requiere una API key por desarrollador, con rate limits, y obligaría a
tener un servidor intermedio.

**Leer la memoria del proceso del juego.** Da toda la información, pero es
exactamente lo que Riot considera intrusivo, es lo que detecta Vanguard, y pone
al usuario en riesgo de sanción. Descartado sin discusión.

**Leer la pantalla con OCR / reconocimiento de imagen.** No toca el juego, pero
es frágil (cualquier cambio de interfaz lo rompe), pesado en CPU — contra el
requisito de bajo consumo — y propenso a errores con los nombres de campeones.

**La LCU API.** Es el servidor HTTP que el propio cliente de escritorio levanta
en localhost para su propia interfaz. Es lo que usan Blitz, op.gg, Porofessor y
el resto del ecosistema de apps de terceros. Da exactamente los datos que
necesitamos, en tiempo real, estructurados en JSON.

## Decisión

Obtener todos los datos leyendo la LCU API en `127.0.0.1`, con las credenciales
del lockfile que el cliente escribe al arrancar.

**Solo lectura.** LolTips no hace `POST`, `PUT` ni `PATCH` a la LCU: no pickea,
no banea, no acepta colas, no manda mensajes. No porque la API no lo permita,
sino porque automatizar acciones del jugador es la línea que separa una
herramienta informativa de una que puede ser sancionada.

## Consecuencias

**A favor:**

- Los datos son exactos y estructurados; no hay heurística ni parseo de imágenes.
- No toca el proceso del juego, no modifica archivos y no automatiza nada.
- No necesita API key, ni servidor, ni internet.
- Es el mismo mecanismo que el resto del ecosistema, bien conocido y documentado
  por la comunidad (ver [hextechdocs](https://hextechdocs.dev/getting-started-with-the-lcu-api/)).

**En contra:**

- La LCU **no es una API pública con contrato**. Riot puede cambiar o quitar
  endpoints y campos sin aviso en cualquier parche. Hay que estar dispuesto a
  arreglar cosas.
- Solo funciona con el cliente de escritorio abierto. No hay forma de mostrar
  nada si el cliente está cerrado.
- Ata el proyecto a las plataformas donde corre el cliente (hoy, Windows).
- Hay información que la LCU simplemente no da, como los roles del equipo
  enemigo (ver [0006](0006-deducir-roles-de-los-datos.md)).

**A revisar si:** Riot publica una API oficial para champ select, o empieza a
restringir el acceso de terceros a la LCU.
