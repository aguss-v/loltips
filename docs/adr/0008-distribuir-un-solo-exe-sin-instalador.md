# 0008. Distribuir un solo .exe, sin instalador

- **Estado:** Aceptada, ampliada por [0016](0016-instalador-opcional-sin-reemplazar-el-exe.md)
- **Fecha:** 2026-11-21

> El 0016 agrega un instalador **como opción adicional**. Lo que dice este
> documento sigue valiendo: el camino principal es el `.exe` suelto.

## Contexto

El público de LolTips son jugadores de League of Legends, no desarrolladores.
La referencia explícita del proyecto es Blitz: bajás algo, lo abrís, funciona. Si
instalar LolTips requiere leer instrucciones, nadie lo va a usar.

Al mismo tiempo, es un proyecto personal sin fines de lucro, lo que descarta
varias opciones por costo.

## Alternativas consideradas

**Un instalador (MSI, Inno Setup, NSIS).** Es lo que hace Blitz, y da accesos
directos e inicio automático. Pero suma una herramienta de build, un paso de
empaquetado, y pide confianza del usuario para escribir en Program Files y en el
registro. Para un ejecutable que no necesita nada de eso, es desproporcionado —
y la desinstalación limpia es trabajo extra que hay que hacer bien.

**`winget` / Scoop / Chocolatey.** Buena experiencia (`winget install loltips`),
pero solo para quien ya usa un gestor de paquetes, que no es el público. Además
requiere publicar manifiestos y pasar revisión. Tiene sentido **más adelante**,
como opción adicional, no como camino principal.

**Que cada uno lo compile.** Requiere Go instalado. Descartado para el público
general, aunque sigue siendo una opción documentada para quien no quiera confiar
en un binario.

**Un solo `.exe` desde GitHub Releases.** Go compila a un binario estático sin
runtime, sin DLLs y sin redistributables. Es literalmente un archivo.

## Decisión

Publicar un único `loltips.exe` en GitHub Releases, construido por CI desde el
tag. Bajarlo, ponerlo en cualquier carpeta y hacerle doble clic. Desinstalar es
borrar el archivo.

Sin instalador, sin escribir en el registro, sin permisos de administrador, sin
dependencias en el sistema. Se apoya directamente en
[0007](0007-solo-biblioteca-estandar.md): sin dependencias externas, el binario
estático es viable.

Los artefactos del release se construyen en GitHub Actions, no en la máquina de
nadie, y se publican con sus checksums SHA-256 para que se pueda verificar la
descarga.

Compilar desde el código queda documentado en `CONTRIBUTING.md` como alternativa
para quien prefiera no confiar en un binario.

## Consecuencias

**A favor:**

- La instalación son tres pasos y ninguno técnico.
- Nada que ensucie el sistema; desinstalar es borrar un archivo.
- Se puede llevar en un pendrive o probar sin compromiso.
- Los builds son reproducibles desde CI, no "funcionaba en mi máquina".
- Los checksums permiten verificar que el binario es el que publicó el CI.

**En contra:**

- **SmartScreen de Windows va a mostrar el aviso de "aplicación no reconocida"**
  en cada descarga, porque el binario no está firmado. Un certificado de firma de
  código cuesta cientos de dólares al año, lo que no tiene sentido para un
  proyecto sin fines de lucro. Es el costo más real de esta decisión y está
  explicado en el README para que el usuario no se asuste.
- No hay actualización automática: hay que volver a bajar el archivo. Aceptable
  por ahora; si molesta, se puede agregar un aviso de "hay versión nueva" sin
  cambiar el modelo de distribución.
- No hay acceso directo ni inicio con Windows. Se puede resolver desde la app más
  adelante, sin instalador.
- Algunos antivirus marcan binarios de Go sin firmar como sospechosos por
  heurística. No hay mucho que hacer salvo documentarlo.

**A revisar si:** el aviso de SmartScreen resulta ser una barrera real para los
usuarios, o si el proyecto crece lo suficiente para justificar `winget` o una
firma de código.
