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
)

var messages = map[Lang]map[msgID]string{
	ES: {
		msgPressureImmobile: "Es poco móvil: presioná el carril, le cuesta esquivar y le cuesta escapar.",
		msgDodgeRoot:        "Esquivá su inmovilización: ahí arranca todo su daño, sin eso no te toca.",
		msgDodgeHook:        "Esquivá su agarre: no te pares a campo abierto, poné minions o pared en medio.",
		msgDodgeStun:        "Esquivá su aturdimiento: es lo que habilita el resto de su combo.",
		msgOutranged:        "Te gana de lejos: acercate con cobertura, no camines de frente.",
		msgSurviveEarly:     "Es más fuerte que vos temprano: aguantá los primeros niveles, tu momento llega después.",
		msgNoEscape:         "No tenés escape: no te pares dentro de su alcance de entrada.",
		msgPunishLate:       "Se vuelve más peligroso con el tiempo: aprovechá que ahora sos más fuerte.",
	},
	EN: {
		msgPressureImmobile: "Low mobility: pressure the lane, it's hard for them to dodge or escape.",
		msgDodgeRoot:        "Dodge the root: that's where all their damage starts, without it they can't touch you.",
		msgDodgeHook:        "Dodge the grab: don't stand in the open, keep minions or a wall in between.",
		msgDodgeStun:        "Dodge the stun: it's what enables the rest of their combo.",
		msgOutranged:        "They outrange you: close the gap with cover, don't walk in straight.",
		msgSurviveEarly:     "Stronger than you early: survive the first levels, your window comes later.",
		msgNoEscape:         "You have no escape: don't stand inside their engage range.",
		msgPunishLate:       "They get more dangerous over time: use the window where you're stronger.",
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
