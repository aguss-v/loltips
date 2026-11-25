package tips

import "github.com/aguss-v/loltips/internal/lcu"

// yourPlanAdvice son los tips que hablan de VOS: que te conviene hacer con tu
// campeon contra esta composicion.
//
// Todo lo demas en este paquete mira a un rival y te dice que esperar de el.
// Esto mira la composicion entera y te dice que hacer con lo que tenes. Es la
// diferencia entre "su gancho te mata" y "no tenes como salir, que entre otro".
//
// Por que contra el equipo y no contra tu rival de carril: eso ya existe en
// [comparative], y ademas cuelga de la tarjeta del enemigo, con su cara. Un
// consejo sobre vos ahi se lee como si hablara de el. Aca la tarjeta lleva tu
// campeon, que es lo que hace que se entienda de quien se esta hablando.
//
// Dos reglas y no diez a proposito: cada una tiene que ser verdad con los
// datos que hay, y la que no se puede afirmar no se dice. Sin atributos
// escritos a mano o sin numeros de Riot, esto devuelve nada, que es un estado
// aceptable.
func yourPlanAdvice(lang Lang, mine Attrs, myRatings lcu.Ratings, enemies []lcu.Slot) []string {
	var out []string

	// Las dos primeras necesitan tu ficha escrita a mano; la de penetracion no,
	// le alcanza con los numeros que da el cliente.
	if mine.known() {
		out = append(out, relojYEscape(lang, mine, enemies)...)
	}

	// 3. Que comprar para pegar. Es la que mas seguido tiene algo para decir,
	//    y la que mas rinde: contra una composicion resistente, seguir sumando
	//    daño rinde menos que poder atravesarla.
	if text := penetrationAdvice(lang, myRatings, enemies); text != "" {
		out = append(out, text)
	}

	// Una sola, aunque apliquen varias.
	//
	// Con cinco rivales y siete lineas de presupuesto, dos tips sobre vos
	// dejan a todos los rivales con una sola. Un campeon mudo en pantalla es
	// lo que mas se nota, y es justo lo que el reparto round-robin existe para
	// evitar: no tiene sentido romperlo desde afuera.
	//
	// El orden de arriba es la prioridad: primero como se juega la partida
	// entera, despues como pararte en una pelea, y al final que comprar.
	if len(out) > 1 {
		out = out[:1]
	}

	return out
}

// relojYEscape son las dos reglas que salen de los atributos escritos a mano.
func relojYEscape(lang Lang, mine Attrs, enemies []lcu.Slot) []string {
	var out []string

	// 1. El reloj de la partida. Para un principiante esto es lo que mas
	//    cambia como juega los primeros diez minutos, y es lo que nadie le
	//    dice: que perder el carril temprano con un campeon tardio no es
	//    perder la partida.
	tempranos, tardios, conAttrs := spikesEnemigos(enemies)
	if conAttrs >= minEnemigosParaReloj {
		switch {
		case mine.Spike == SpikeLate && tempranos >= mayoriaDe(conAttrs):
			out = append(out, message(lang, msgYouLateVsEarly))
		case mine.Spike == SpikeEarly && tardios >= mayoriaDe(conAttrs):
			out = append(out, message(lang, msgYouEarlyVsLate))
		}
	}

	// 2. Si no tenes con que salir y ellos tienen con que agarrarte, eso manda
	//    sobre cualquier plan: no es un consejo de carril, es como pararse en
	//    cada pelea de la partida.
	if mine.Mobility == MobLow && cuentaControlAlto(enemies) >= minCCParaNoEntrar {
		out = append(out, message(lang, msgYouNoEscapeVsCC))
	}

	return out
}

const (
	// minEnemigosParaReloj es cuantos rivales necesitamos con ficha para
	// hablar de "casi todos ellos". Con dos o tres todavia faltan picks y la
	// frase mentiria.
	minEnemigosParaReloj = 4

	// minCCParaNoEntrar son los rivales con control de masas 3 que hacen que
	// no tener escape pase de incomodo a decisivo.
	minCCParaNoEntrar = 3
)

// mayoriaDe es mas de la mitad, redondeando para arriba: 3 de 4, 3 de 5.
func mayoriaDe(n int) int { return n/2 + 1 }

// spikesEnemigos cuenta cuantos rivales pegan fuerte temprano y cuantos tarde,
// mirando solo a los que tienen ficha de atributos: un campeon sin datos no
// vota ni para un lado ni para el otro.
func spikesEnemigos(enemies []lcu.Slot) (tempranos, tardios, conAttrs int) {
	for _, e := range enemies {
		attrs := attrsFor(e.ChampionAlias)
		if !attrs.known() {
			continue
		}
		conAttrs++
		switch attrs.Spike {
		case SpikeEarly:
			tempranos++
		case SpikeLate:
			tardios++
		}
	}
	return tempranos, tardios, conAttrs
}

// cuentaControlAlto cuenta los rivales con el control de masas al maximo segun
// los numeros del propio cliente de LoL. Los que todavia no eligieron no
// cuentan: un 0 no es "poco control", es "no se".
func cuentaControlAlto(enemies []lcu.Slot) int {
	var n int
	for _, e := range enemies {
		if e.Ratings.Known() && e.Ratings.CrowdControl == 3 {
			n++
		}
	}
	return n
}
