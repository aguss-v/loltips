# 0017. Los números de Riot antes que una tabla nuestra

- **Estado:** Aceptada
- **Fecha:** 2026-11-22

## Contexto

Probando contra el cliente de verdad apareció el problema real del motor de
tips, que ningún test mostraba: **había datos escritos a mano para 29
campeones de unos 170**. Contra los otros 140 la pantalla quedaba vacía, y una
pantalla vacía en champ select no se lee como "no tengo datos de este": se lee
como "esto no anda".

Al mismo tiempo, el objetivo pasó a ser explícito: que la app **sirva sin IA y
sin internet**. La capa de IA ([0014](0014-la-ia-reescribe-no-opina.md)) queda
para el análisis más profundo, no para tapar la falta de datos.

Lo que no sabíamos antes de mirar: qué más expone el cliente además del nombre
y el alias de cada campeón.

## Alternativas consideradas

**Escribir a mano los 140 que faltan.** Es lo más específico y lo mejor por
campeón, pero son semanas de trabajo, envejece con cada parche y hay que
hacerlo dos veces, una por idioma. Sigue valiendo la pena para los campeones
más jugados; no sirve como piso.

**Que la IA complete lo que falta.** Es justo lo que el 0014 prohíbe: un modelo
inventando datos de League miente con seguridad, y acá hablamos del campeón que
la persona tiene enfrente. Además no funciona sin internet ni sin API key, que
es lo contrario de lo que se busca.

**Data Dragon** (el CDN de Riot). Tiene todo, pero es un request a internet,
hay que versionarlo contra el parche y rompe el modo offline. También
significaría empaquetar un snapshot que envejece.

**Una frase por clase de campeón** (`mage`, `tank`, `assassin`...), que el
cliente ya da en el catálogo. Cubre los 170 y es cierta, pero es muy general:
todos los asesinos reciben la misma línea.

**Los números con los que Riot describe a cada campeón.** El endpoint
`/lol-game-data/assets/v1/champions/{id}.json` del cliente local trae, por
campeón: `playstyleInfo` (daño, resistencia, control de masas, movilidad y
utilidad, del 1 al 3) y `tacticalInfo` (tipo de daño, y si pega de cerca o de
lejos). Es local, existe para todos y lo mantiene Riot parche a parche.

## Decisión

Usar los números de Riot como la capa base, con cuatro niveles que van de lo
más específico a lo más general. Para cada enemigo sale **el primero que tenga
algo que decir**:

1. **Fichas escritas a mano** (`cards.go`): lo que un número no puede saber,
   como que el gancho de Blitzcrank se tapa con un minion.
2. **Atributos nuestros** (`attrs.go`): la comparación contra **tu** campeón.
3. **Números de Riot** (`ratings.go`): cubre a los ~170.
4. **Clase del campeón** (`classes.go`): la red de abajo.

Las reglas de la capa 3 disparan **solo en los extremos** (1 o 3). Un 2 no
permite afirmar nada, y "tiene algo de movilidad" no le sirve a nadie.

Se agrega además el primer tip de composición que no necesita IA: si cuatro o
cinco enemigos hacen el mismo tipo de daño, avisarlo. Comprar la resistencia
que corresponde gana más partidas que cualquier consejo de carril, y es lo que
más se equivoca quien está empezando.

Si el endpoint falla o el cliente es viejo, los números quedan en cero y los
tips degradan a la capa de abajo. No es un error del que haya que enterarse.

## Consecuencias

**A favor:**

- **Todos los campeones dicen algo**, sin IA, sin internet y sin API key.
- Los datos los mantiene Riot: cuando rehacen a un campeón, los números cambian
  con el parche y nosotros no tocamos nada.
- Son los mismos números que la persona ve en el cliente al elegir campeón, así
  que no contradicen lo que ya tiene en pantalla.
- Las fichas escritas a mano siguen ganando donde existen: esto es un piso, no
  un techo.

**En contra:**

- **Un pedido HTTP por campeón, y cada archivo pesa unos 88 KB** —casi todo
  skins y locuciones que descartamos. Es localhost y se cachea por proceso,
  pero son ~10 pedidos la primera vez que aparece una composición nueva. No hay
  endpoint masivo: `champion-summary.json` no trae `playstyleInfo`.
- **Es un endpoint sin documentar.** Si Riot le cambia el nombre a un campo,
  dejamos de mostrar esta capa en silencio. Por eso hay un test opt-in
  (`LOLTIPS_LCU_E2E=1`) que lo verifica contra el cliente real: es lo único que
  se entera.
- Los tips de esta capa son más genéricos que una ficha. Dos campeones de
  números parecidos reciben líneas parecidas.
- `playstyleInfo` es la opinión de Riot, no una medición. Para "aguanta" o "se
  escapa" alcanza; para algo más fino, no.

**A revisar si:** aparece un endpoint masivo con estos campos, o si los 88 KB
por campeón se vuelven un problema medible.
