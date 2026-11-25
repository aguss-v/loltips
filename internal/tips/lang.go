package tips

import "strings"

// Lang es un idioma soportado.
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

// DefaultLang es a lo que se cae cuando no se puede resolver nada. Ingles
// porque es el unico idioma que cualquiera que juegue LoL va a poder leer; si
// alguien ve ingles es porque falló la deteccion, no porque lo elegimos.
const DefaultLang = EN

// Langs son los idiomas con fichas y plantillas completas.
var Langs = []Lang{ES, EN}

// ResolveLang elige el primer idioma soportado de la lista.
//
// Quien llama le pasa, en orden: lo que el usuario configuro a mano, el locale
// del cliente de LoL y el del sistema operativo. El primero que matchee gana.
// Acepta las formas que mandan las distintas fuentes ("es", "es_AR", "es-MX",
// "Spanish").
func ResolveLang(preferences ...string) Lang {
	for _, preference := range preferences {
		if lang, ok := matchLang(preference); ok {
			return lang
		}
	}
	return DefaultLang
}

func matchLang(raw string) (Lang, bool) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return "", false
	}
	// "es_AR", "es-mx" -> "es"
	if i := strings.IndexAny(raw, "_-"); i > 0 {
		raw = raw[:i]
	}

	for _, lang := range Langs {
		if raw == string(lang) {
			return lang, true
		}
	}
	// Nombres en vez de codigos, que es lo que manda alguna API de Windows.
	switch raw {
	case "spanish", "castellano", "español", "espanol":
		return ES, true
	case "english":
		return EN, true
	}
	return "", false
}

// msgID identifica un texto generado. Los tips derivados de atributos no se
// escriben uno por uno: salen de estas plantillas, asi que agregar un idioma
// cuesta traducir esta tabla y no la base de fichas entera.
type msgID int

const (
	msgPressureImmobile msgID = iota
	msgDodgeRoot
	msgDodgeHook
	msgDodgeStun
	msgOutranged
	msgSurviveEarly
	msgNoEscape
	msgPunishLate

	// Los que siguen salen de los numeros con los que Riot describe a cada
	// campeon (ratings.go), no de una tabla nuestra.
	msgDamageMagic
	msgDamagePhysical
	msgGlassCannon
	msgTanky
	msgHurts
	msgLotsOfCC
	msgSlippery
	msgImmobile
	msgTeamMagic
	msgTeamPhysical
	msgTeamPenArmor
	msgTeamPenMagic
	msgTeamPenAny

	// Los de RelYou hablan de VOS, no de un rival: tienen que decir que hacer
	// con tu campeon, no que esperar del de enfrente.
	msgYouLateVsEarly
	msgYouEarlyVsLate
	msgYouNoEscapeVsCC
)

var messages = map[Lang]map[msgID]string{
	ES: {
		msgPressureImmobile: "Es poco móvil: presioná el carril, le cuesta esquivar y le cuesta escapar.",
		msgDodgeRoot:        "Esquivá su inmovilización: ahí arranca todo su daño, sin eso no te toca.",
		msgDodgeHook:        "Esquivá su agarre: no te pares a campo abierto, poné minions o pared en medio.",
		msgDodgeStun:        "Esquivá su aturdimiento: con eso encima no podés responder, y ahí se define el cambio.",
		msgOutranged:        "Te gana de lejos: acercate con cobertura, no camines de frente.",
		msgSurviveEarly:     "Es más fuerte que vos temprano: aguantá los primeros niveles, tu momento llega después.",
		msgNoEscape:         "No tenés escape: no te pares dentro de su alcance de entrada.",
		msgPunishLate:       "Se vuelve más peligroso con el tiempo: aprovechá que ahora sos más fuerte.",

		msgDamageMagic:    "Su daño es mágico: la armadura no te sirve contra él, lo que te salva es resistencia mágica.",
		msgDamagePhysical: "Su daño es físico: comprar armadura le baja mucho lo que te pega.",
		msgGlassCannon:    "Pega muchísimo pero aguanta poco: si lo alcanzás se muere rápido, el problema es llegar.",
		msgTanky:          "Aguanta mucho más de lo que pega: no gastes todo en matarlo a él, no es el que te mata.",
		msgHurts:          "Pega muy fuerte: no te confíes de tu vida, con él no alcanza para tantear.",
		msgLotsOfCC:       "Tiene mucho control de masas: lo peligroso no es su daño, es el tiempo que no te deja moverte.",
		msgSlippery:       "Se escapa muy fácil: no lo persigas con poca vida, es como te matan a vos.",
		msgImmobile:       "Es poco móvil: si lo agarrás fuera de posición, no se va a poder ir.",
		msgTeamMagic:      "Casi todo su daño es mágico: una resistencia mágica temprana te cambia la partida.",
		msgTeamPhysical:   "Casi todo su daño es físico: una armadura temprana te cambia la partida.",
		msgTeamPenArmor:   "Es una composición resistente: contra esto la penetración de armadura te rinde más que seguir sumando daño.",
		msgTeamPenMagic:   "Es una composición resistente: contra esto la penetración mágica te rinde más que seguir sumando poder de habilidad.",
		msgTeamPenAny:     "Es una composición resistente: contra esto la penetración te rinde más que seguir sumando daño.",

		msgYouLateVsEarly:  "Tu campeón recién pega fuerte más adelante y casi todos ellos son fuertes temprano: los primeros minutos son para sobrevivir y farmear, no para pelear.",
		msgYouEarlyVsLate:  "Tu campeón es fuerte ahora y casi todos ellos recién lo son más adelante: si la partida se alarga, la ventaja se te da vuelta.",
		msgYouNoEscapeVsCC: "No tenés cómo salir y ellos tienen mucho control de masas: no camines adelante, que la pelea la empiece otro.",
	},
	EN: {
		msgPressureImmobile: "Low mobility: pressure the lane, it's hard for them to dodge or escape.",
		msgDodgeRoot:        "Dodge the root: that's where all their damage starts, without it they can't touch you.",
		msgDodgeHook:        "Dodge the grab: don't stand in the open, keep minions or a wall in between.",
		msgDodgeStun:        "Dodge the stun: while it's on you, you can't answer, and that decides the trade.",
		msgOutranged:        "They outrange you: close the gap with cover, don't walk in straight.",
		msgSurviveEarly:     "Stronger than you early: survive the first levels, your window comes later.",
		msgNoEscape:         "You have no escape: don't stand inside their engage range.",
		msgPunishLate:       "They get more dangerous over time: use the window where you're stronger.",

		msgDamageMagic:    "Their damage is magic: armor does nothing against them, magic resist is what saves you.",
		msgDamagePhysical: "Their damage is physical: buying armor cuts a lot of what they hit you for.",
		msgGlassCannon:    "Hits very hard but dies fast: if you reach them they go down, the hard part is getting there.",
		msgTanky:          "Survives far more than they hurt: don't spend everything killing them, they're not what kills you.",
		msgHurts:          "Hits very hard: don't trust your health bar, there's no poking at them.",
		msgLotsOfCC:       "Lots of crowd control: the danger isn't their damage, it's the time you can't move.",
		msgSlippery:       "Escapes very easily: don't chase them low, that's how you die.",
		msgImmobile:       "Low mobility: catch them out of position and they can't get away.",
		msgTeamMagic:      "Almost all their damage is magic: early magic resist changes the game for you.",
		msgTeamPhysical:   "Almost all their damage is physical: early armor changes the game for you.",
		msgTeamPenArmor:   "Their comp is tanky: armor penetration does more for you here than stacking more damage.",
		msgTeamPenMagic:   "Their comp is tanky: magic penetration does more for you here than stacking more ability power.",
		msgTeamPenAny:     "Their comp is tanky: penetration does more for you here than stacking more damage.",

		msgYouLateVsEarly:  "Your champion gets strong later and most of them are strong early: the first minutes are for surviving and farming, not fighting.",
		msgYouEarlyVsLate:  "Your champion is strong now and most of them only get there later: if the game drags on, the advantage flips.",
		msgYouNoEscapeVsCC: "You have no escape and they have a lot of crowd control: don't walk in front, let someone else start the fight.",
	},
}

func message(lang Lang, id msgID) string {
	if catalog, ok := messages[lang]; ok {
		if text, ok := catalog[id]; ok {
			return text
		}
	}
	return messages[DefaultLang][id]
}
