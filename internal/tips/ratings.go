package tips

import "github.com/aguss-v/loltips/internal/lcu"

// Esta es la capa que hace que LolTips sirva **sin IA y sin internet** para
// cualquier campeon, no solo para los que tienen ficha escrita a mano.
//
// El cliente de LoL describe a cada campeon con numeros del 1 al 3 —daño,
// resistencia, control de masas, movilidad, utilidad— mas el tipo de daño y si
// pega de cerca o de lejos. Los pone Riot y se actualizan con cada parche,
// asi que son mejores que una tabla nuestra en dos sentidos: estan para los
// ~170 campeones y no envejecen.
//
// Lo que NO hacen es reemplazar a las fichas: un numero no sabe que el gancho
// de Blitzcrank se tapa con un minion. Por eso esta capa sale solo cuando no
// hay nada mas especifico que decir.
//
// Las reglas disparan unicamente en los extremos (1 o 3). Un 2 no permite
// afirmar nada: "tiene algo de movilidad" no le sirve a nadie.

// ratingAdvice devuelve lo que se puede afirmar de un campeon mirando solo los
// numeros de Riot, de lo mas util a lo menos.
func ratingAdvice(lang Lang, r lcu.Ratings) []string {
	if !r.Known() {
		return nil
	}

	var out []string
	add := func(id msgID) { out = append(out, message(lang, id)) }

	// Primero lo que cambia que comprar, que es la decision que mas se
	// equivoca quien esta empezando y la que mas tarda en notarse.
	switch r.DamageType {
	case "magic":
		add(msgDamageMagic)
	case "physical":
		add(msgDamagePhysical)
	}

	switch {
	case r.Damage == 3 && r.Durability == 1:
		add(msgGlassCannon)
	case r.Durability == 3 && r.Damage < 3:
		add(msgTanky)
	case r.Damage == 3:
		add(msgHurts)
	}

	if r.CrowdControl == 3 {
		add(msgLotsOfCC)
	}

	switch r.Mobility {
	case 3:
		add(msgSlippery)
	case 1:
		add(msgImmobile)
	}

	// Dos lineas por enemigo es el tope: con cinco rivales y un presupuesto de
	// seis lineas, tres por cabeza significa que hablan dos y el resto queda
	// mudo. Las que se cortan son siempre las menos accionables.
	if len(out) > 2 {
		out = out[:2]
	}
	return out
}

// teamDamageAdvice mira al equipo enemigo COMPLETO y avisa cuando el daño se
// va casi todo para un lado.
//
// Es el unico tip de composicion que no necesita IA, y es justo el que mas
// rinde para alguien que esta empezando: comprar la resistencia que
// corresponde gana mas partidas que cualquier consejo de carril. Pide al menos
// cuatro campeones conocidos para no afirmarlo con medio equipo sin elegir.
func teamDamageAdvice(lang Lang, enemies []lcu.Slot) string {
	var magic, physical, known int
	for _, e := range enemies {
		switch e.Ratings.DamageType {
		case "magic":
			magic++
			known++
		case "physical":
			physical++
			known++
		case "mixed":
			known++
		}
	}
	if known < 4 {
		return ""
	}

	switch {
	case magic >= known-1 && magic >= 4:
		return message(lang, msgTeamMagic)
	case physical >= known-1 && physical >= 4:
		return message(lang, msgTeamPhysical)
	}
	return ""
}

// minTankyForPen es cuantos enemigos resistentes hacen que la penetracion
// rinda mas que seguir sumando daño.
//
// Tres de cinco es el umbral porque es donde deja de ser un problema de un
// rival y pasa a ser una propiedad de la composicion: con dos tanques el
// recurso es esquivarlos, con tres hay que poder atravesarlos.
const minTankyForPen = 3

// penetrationAdvice es el unico tip que habla de que comprar para pegar, y no
// de que comprar para sobrevivir.
//
// Vive en la tarjeta de [RelYou] y no en la de composicion, aunque mire el
// aguante de ellos: lo que decide cual de las dos penetraciones nombrar es TU
// tipo de daño. Con la etiqueta "composicion" se leia como un dato sobre el
// equipo rival, que es justo el problema de encuadre que la tarjeta de RelYou
// vino a arreglar.
//
// No nombra ningun objeto a proposito: los nombres cambian de temporada en
// temporada y ademas cambian con el idioma del cliente, asi que una tabla de
// objetos envejeceria peor que cualquier otra cosa del programa. "Penetracion
// de armadura" sigue siendo cierto dentro de diez parches.
//
// Cual de las dos penetraciones depende de con que pegas vos, no de ellos. Si
// no sabemos tu tipo de daño —pasa cuando el cliente tarda en contestar— el
// consejo igual sirve en su forma generica: lo que no se puede hacer es decir
// "de armadura" cuando pegas magico.
func penetrationAdvice(lang Lang, mine lcu.Ratings, enemies []lcu.Slot) string {
	var tanky, known int
	for _, e := range enemies {
		if !e.Ratings.Known() {
			continue
		}
		known++
		if e.Ratings.Durability == 3 {
			tanky++
		}
	}
	if known < 4 || tanky < minTankyForPen {
		return ""
	}

	switch mine.DamageType {
	case "physical":
		return message(lang, msgTeamPenArmor)
	case "magic":
		return message(lang, msgTeamPenMagic)
	default:
		return message(lang, msgTeamPenAny)
	}
}
