package tips

import "strings"

// Este archivo es la red de abajo: que decir de un campeon del que no sabemos
// nada.
//
// Las fichas (cards.go) y los atributos (attrs.go) son datos escritos a mano.
// Hoy cubren a todos los campeones, pero se escribieron de a tandas y durante
// meses la pantalla quedaba vacia para la mayoria. Una pantalla vacia en champ
// select no se lee como "no tengo datos de este": se lee como "esto no anda".
// Esta capa es lo que la mantiene llena, y es la que recibe a cada campeon
// nuevo el dia que sale.
//
// Lo unico que sabemos de todos es su **clase segun Riot**, que viene en el
// mismo endpoint del catalogo que ya consultamos. No es una opinion nuestra ni
// algo que invento un modelo: lo clasifico Riot. Alcanza para una frase que es
// cierta para cualquier campeon de esa clase.
//
// Estos tips son deliberadamente generales. No compiten con una ficha: salen
// **solo** cuando no hay nada mejor que mostrar.

// classTips es una frase por clase, en cada idioma.
//
// La regla al escribirlas es la misma que para las fichas, mas una: tiene que
// ser cierta para TODOS los campeones de la clase, no para el tipico. Si hay
// que decir "casi siempre", la frase no sirve.
var classTips = map[Lang]map[string]string{
	ES: {
		"assassin": "Busca pelearte solo y con ventaja: moverte acompañado o con visión le saca casi todo lo que sabe hacer.",
		"marksman": "Pega de lejos y aguanta poco: si llegás hasta él, la pelea ya es tuya; si no, la perdés de a poco.",
		"mage":     "Su daño viene en ráfagas de habilidades: esquivar una sola cambia el resultado del cambio de golpes.",
		"tank":     "Aguanta mucho más de lo que parece: el peligro no es su daño, es lo que llega detrás de él.",
		"fighter":  "Se vuelve más fuerte cuanto más dura la pelea: entrá y salí, no te quedes a cambiar golpes.",
		"support":  "No farmea, así que puede estar en cualquier lado: si no lo ves en su carril, está yendo a otro.",
	},
	EN: {
		"assassin": "Looks to catch you alone and ahead: moving with a teammate or with vision takes away most of what they do.",
		"marksman": "Hits from range and dies fast: if you reach them the fight is yours, if you don't you lose it slowly.",
		"mage":     "Their damage comes in bursts of abilities: dodging a single one decides the trade.",
		"tank":     "Survives far more than it looks: the danger isn't their damage, it's what follows them in.",
		"fighter":  "Gets stronger the longer a fight lasts: get in and get out, don't stay trading.",
		"support":  "Doesn't farm, so they can be anywhere: if they're not in their lane, they're on their way somewhere else.",
	},
}

// classOrder desempata cuando un campeon tiene mas de una clase.
//
// Gana la que mas cambia lo que tenes que hacer: contra un Galio
// ("tank","mage") lo que importa es que aguanta e inicia, no que hace daño
// magico. Riot lista la principal primero casi siempre, pero "casi" no sirve
// para elegir.
var classOrder = []string{"assassin", "marksman", "tank", "fighter", "mage", "support"}

// classAdvice devuelve el tip generico de la clase del campeon, o "" si no
// reconocemos ninguna.
func classAdvice(lang Lang, roles []string) string {
	catalog, ok := classTips[lang]
	if !ok {
		catalog = classTips[DefaultLang]
	}

	known := make(map[string]bool, len(roles))
	for _, role := range roles {
		known[strings.ToLower(strings.TrimSpace(role))] = true
	}

	for _, class := range classOrder {
		if known[class] {
			return catalog[class]
		}
	}
	return ""
}
