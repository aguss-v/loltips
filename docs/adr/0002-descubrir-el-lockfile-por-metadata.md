# 0002. Descubrir el lockfile por la metadata del Riot Client

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

Para conectarse a la LCU hace falta leer el `lockfile`, que el cliente escribe
en la raíz de su carpeta de instalación. La ruta por defecto es
`C:\Riot Games\League of Legends\lockfile`.

El problema apareció en la primera prueba real: en la máquina de desarrollo, LoL
está instalado en `D:\LOL\Riot Games\League of Legends`. **Ninguna de las 17
rutas por defecto que probamos primero servía.** Y es un caso común: mucha gente
pone los juegos en un disco aparte.

## Alternativas consideradas

**Probar rutas conocidas en varias unidades.** Fue el primer intento. Falló de
inmediato contra una instalación real. Siempre va a haber una carpeta que no
previmos.

**Pedirle la ruta al usuario.** Funciona siempre, pero arruina la experiencia:
el objetivo es que la app se abra y funcione, sin configuración. Sirve como
último recurso, no como camino principal.

**Buscar el archivo recorriendo los discos.** Lento, con picos de I/O, y en
discos grandes puede tardar minutos. Contra el requisito de bajo consumo.

**Leer la ruta del proceso en ejecución.** `LeagueClientUx.exe` tiene la ruta en
su línea de comandos. Es confiable, pero requiere APIs de Windows para enumerar
procesos y leer su command line — más código específico de plataforma, y solo
funciona si el cliente ya está abierto.

**Leer la metadata que deja el Riot Client.** El instalador escribe en
`%PROGRAMDATA%\Riot Games` dónde instaló cada juego:

- `Metadata\league_of_legends.live\league_of_legends.live.product_settings.yaml`
  tiene la clave `product_install_full_path`.
- `RiotClientInstalls.json` lista las carpetas de juego en `associated_client`.

Está siempre en la misma ubicación, no depende de que el cliente esté corriendo,
y es un par de `ReadFile`.

## Decisión

Buscar el lockfile en este orden, y usar el primero que parsee bien:

1. Las variables de entorno `LOLTIPS_LOCKFILE` o `LOLTIPS_LEAGUE_DIR`, si están
   definidas. Siempre ganan: son la vía de escape para instalaciones raras.
2. La metadata del Riot Client (`product_settings.yaml` y
   `RiotClientInstalls.json`), para live y PBE.
3. Las rutas típicas en C:, D:, E: y F:, como último recurso.

> **Nota:** la cláusula "usar el primero que parsee bien" la corrige
> [0009](0009-probar-todos-los-lockfiles.md): se prueban todos los candidatos
> hasta que uno responda. El orden de búsqueda de acá sigue vigente.

El YAML se lee con un escaneo de líneas, no con una librería de YAML: es una sola
clave escalar de nivel raíz y no justifica una dependencia
(ver [0007](0007-solo-biblioteca-estandar.md)).

## Consecuencias

**A favor:**

- Funciona con el juego instalado en cualquier unidad o carpeta.
- No requiere que el cliente esté abierto para saber dónde está instalado.
- Barato: unos pocos `ReadFile` y un `Stat` por candidato.
- `loltips.exe -paths` muestra el orden resuelto, así que diagnosticar el caso
  de un usuario es una sola línea de salida.

**En contra:**

- Depende del formato de archivos internos de Riot, que pueden cambiar. Mitigado
  por los dos fallbacks y el override por variable de entorno.
- El escaneo de líneas del YAML es frágil ante cambios de formato (por ejemplo,
  si la clave pasara a estar anidada). Para una clave de nivel raíz es aceptable.

**Trampa descubierta:** hay un archivo llamado
`league_of_legends.live.lockfile` dentro de `Metadata\`, de 0 bytes, que es del
instalador y **no** es el lockfile de la LCU. Se descarta por estar vacío.
