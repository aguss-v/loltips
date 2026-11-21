# 0003. Verificar el certificado de Riot y restringir a loopback

- **Estado:** Aceptada
- **Fecha:** 2026-11-21

## Contexto

La LCU se expone por HTTPS, pero con un certificado emitido por la autoridad
certificante propia de Riot (`CN=LoL Game Engineering Certificate Authority`),
no por una CA pública. Peor: **el certificado no está emitido para el nombre
`127.0.0.1`**.

Eso hace que la verificación TLS estándar de Go falle dos veces: no conoce la CA,
y el nombre no coincide.

La receta que circula en tutoriales y en buena parte del ecosistema es poner
`InsecureSkipVerify: true` y seguir. El problema es qué implica: con la
verificación desactivada, LolTips acepta **cualquier** certificado de
**cualquier** proceso que esté escuchando en ese puerto. El puerto es aleatorio
y cambia en cada arranque; un proceso local malicioso que lo ocupe primero recibe
el token de autenticación de la LCU en un header `Authorization`.

Es un riesgo acotado — requiere código ya corriendo en la máquina — pero
evitarlo cuesta poco.

## Alternativas consideradas

**`InsecureSkipVerify: true` a secas.** Lo que hace casi todo el mundo. Simple y
nunca se rompe, pero no verifica nada.

**Verificación TLS estándar con el root de Riot en `RootCAs`.** Lo correcto en
apariencia, pero falla: Go también valida el hostname, y el certificado no
contiene `127.0.0.1` ni en el CN ni en los SAN. Se podría forzar un `ServerName`
con el CN que use el certificado, pero eso ata el código a un detalle que Riot
puede cambiar sin aviso.

**Instalar el certificado de Riot en el almacén de confianza de Windows.** Toca
el sistema del usuario, requiere permisos de administrador y afecta a todas las
aplicaciones. Desproporcionado.

**Verificar la cadena pero no el hostname.** Es el idiom documentado de
`crypto/tls`: `InsecureSkipVerify: true` junto con un `VerifyPeerCertificate`
propio que construye la cadena contra un pool de raíces y omite el `DNSName`.
Verifica lo que importa (quién firmó el certificado) e ignora lo que acá no
aporta nada (el nombre).

## Decisión

Dos candados independientes:

**1. Verificar la cadena contra el root CA de Riot.** El certificado raíz
público de Riot va embebido en el binario con `go:embed`
(`internal/lcu/riotgames.pem`, descargado de
`static.developer.riotgames.com/docs/lol/riotgames.pem`). Un
`VerifyPeerCertificate` propio valida que el certificado del servidor fue emitido
por esa CA, con `ExtKeyUsageServerAuth` y **sin** `DNSName`.

**2. Restringir el transporte a loopback.** El `DialContext` del `http.Transport`
tiene una única dirección permitida: `127.0.0.1:<puerto del lockfile>`. Cualquier
otro destino falla antes de abrir el socket. Los redirects están prohibidos,
porque un redirect es justamente la forma de sacar la conexión de loopback.

El certificado es una **clave pública, no un secreto**: va versionado en el
repositorio a propósito. Esto obligó a una excepción explícita en `.gitignore`,
que ignora `*.pem` por precaución general.

Existe un flag `-skip-cert-check` como válvula de escape, para el día en que Riot
rote su CA y la app deje de conectar antes de que haya una versión nueva. Con ese
flag el candado de loopback **sigue activo**.

## Consecuencias

**A favor:**

- LolTips sabe que está hablando con el cliente de LoL, no con cualquier proceso
  que haya tomado el puerto.
- El token de la LCU nunca se manda a algo que no haya probado ser de Riot.
- No se depende de internet: el certificado va en el binario.
- No se modifica el almacén de confianza del sistema.
- Los dos candados son independientes: si uno falla, el otro sigue.

**En contra:**

- **Si Riot rota su autoridad certificante, LolTips deja de conectar** hasta que
  se publique una versión con el certificado nuevo. Es el costo de verificar. Se
  mitiga con `-skip-cert-check` y con un mensaje de error que dice exactamente
  qué pasó y qué hacer.
- Más código que un booleano, y código de seguridad, que es el peor lugar para
  tener un bug.
- **Sin verificar contra una partida real.** La lógica compila y el certificado
  embebido se valida en los tests, pero al momento de escribir esto no se pudo
  probar un handshake real contra el cliente. Si el certificado de la LCU no
  encadena a este root, la app no conecta y hay que usar `-skip-cert-check`
  mientras se corrige.

**A revisar si:** aparece un reporte de `ErrCertificate` en una instalación
normal. Sería la señal de que el certificado embebido quedó viejo.

El certificado embebido vence el **2043-11-26**. Hay un test que falla si se
vence, para que no sea una sorpresa.
