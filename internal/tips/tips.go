// Package tips traduce una champ select en consejos concretos.
//
// El modelo esta en [ADR 0012]: la unidad de un tip no es el par de campeones
// sino el par (campeon enemigo, relacion con vos). "Esquiva la Q de Blitzcrank
// cuando no tengas minions adelante" es el mismo consejo seas Jinx o Caitlyn,
// asi que los datos se indexan por campeon y relacion, no por matchup.
//
// Todo lo que habla de campeones se indexa por el **alias** de Riot
// ("LeeSin", "MonkeyKing"), nunca por el nombre: el nombre viene en el idioma
// del cliente y una tabla indexada asi se rompe con el cliente en espaniol.
//
// [ADR 0012]: docs/adr/0012-tips-por-relacion-no-por-carril.md
package tips

import (
	"github.com/aguss-v/loltips/internal/lcu"
)

// Relation es el vinculo entre un enemigo y vos, y es lo que decide si un tip
// aplica: lo que hay que saber de un Blitzcrank cambia segun si lo tenes
// enfrente en el carril o si esta del otro lado del mapa.
type Relation string

const (
	RelNone Relation = ""

	// RelLane es tu rival directo de carril.
	RelLane Relation = "lane"

	// RelPartner es el acompaniante de tu rival: el support enemigo si sos ADC,
	// y al reves. En bot el 2v2 es la unidad real.
	RelPartner Relation = "partner"

	// RelJungle es el jungla enemigo: ganks, dives, invades.
	RelJungle Relation = "jungle"

	// RelRoamer es un mid o support enemigo que puede rotar a tu carril.
	RelRoamer Relation = "roamer"

	// RelLaner es un carril enemigo visto desde la jungla: a quien podes
	// gankear y quien te castiga si invade.
	RelLaner Relation = "laner"

	// RelTeam no habla de un campeon sino del equipo enemigo entero. Hoy lo
	// usa un solo tip, el del tipo de daño, que es el unico de composicion
	// que se puede afirmar sin IA.
	RelTeam Relation = "team"

	// RelYou es el unico que habla de VOS y no de un rival: que te conviene
	// hacer con tu campeon contra esta composicion. Lleva tu cara en la
	// tarjeta, no la de nadie mas.
	//
	// Sale de los mismos atributos escritos a mano que el resto, asi que no
	// necesita IA ni cuenta: la version con IA de esto es la cuarta linea de
	// la lectura, que es otra cosa y esta marcada como tal.
	RelYou Relation = "you"
)

// relationLabels son las etiquetas cortas que acompañan al tip en pantalla.
//
// Van traducidas igual que los tips: un consejo en inglés con la etiqueta
// "[carril]" es una feature a medio traducir, que es peor que no traducirla.
var relationLabels = map[Lang]map[Relation]string{
	ES: {
		RelNone:    "rival",
		RelTeam:    "composicion",
		RelYou:     "vos",
		RelLane:    "carril",
		RelPartner: "duo",
		RelJungle:  "jungla",
		RelRoamer:  "rotacion",
		RelLaner:   "carril rival",
	},
	EN: {
		RelNone:    "enemy",
		RelTeam:    "comp",
		RelYou:     "you",
		RelLane:    "lane",
		RelPartner: "duo",
		RelJungle:  "jungle",
		RelRoamer:  "roam",
		RelLaner:   "their lane",
	},
}

// Label es la etiqueta corta para mostrar al lado del tip.
func (r Relation) Label(lang Lang) string {
	if byLang, ok := relationLabels[lang]; ok {
		if label, ok := byLang[r]; ok {
			return label
		}
	}
	if label, ok := relationLabels[DefaultLang][r]; ok {
		return label
	}
	return "general"
}

// Advice es un tip listo para mostrar.
type Advice struct {
	Enemy    string // nombre para mostrar, en el idioma del cliente
	Relation Relation

	// Label es la etiqueta de la relacion, ya traducida. Viene resuelta desde
	// acá para que quien muestre el tip no tenga que arrastrar el idioma.
	Label string

	Text string

	// Uncertain marca que la relacion es una conjetura: el campeon se juega en
	// varios carriles y la LCU no dijo cual. Se muestra con un "?" al lado de
	// la etiqueta, porque mostrarlo como certeza seria mentir.
	Uncertain bool
}

// MaxAdvice es cuantos tips se muestran.
//
// Es un presupuesto, no un objetivo: diez tips en pantalla durante champ select
// es lo mismo que ninguno, porque no hay tiempo de leerlos.
//
// Siete y no seis desde que existe la tarjeta de [RelYou]. Con seis y cinco
// rivales el reparto quedaba exacto —una linea para vos y una para cada uno—,
// asi que nadie llegaba nunca a un segundo tip. Se vio en una partida real:
// Nami, Kai'Sa, Shaco, Shen y Ahri, y el unico segundo tip de toda la champ
// select fue el de Nami. La septima linea es la que vuelve a dejar que el
// rival mas relevante tenga dos cosas que decir.
const MaxAdvice = 7

// Advise devuelve los tips que aplican a esta champ select, del mas importante
// al menos, en el idioma pedido.
func Advise(v *lcu.ChampSelectView, lang Lang) []Advice {
	if v == nil {
		return nil
	}

	myRole := lcu.PosUnknown
	mine := Attrs{}
	myRatings := lcu.Ratings{}
	if v.You != nil {
		myRole = v.You.Position
		mine = attrsFor(v.You.ChampionAlias)
		myRatings = v.You.Ratings
	}

	// rank convierte el orden de relevancia en algo comparable, y a la vez
	// filtra: una relacion que no esta en el mapa de mi rol no se muestra.
	order := relevance(myRole)
	rank := make(map[Relation]int, len(order))
	for i, rel := range order {
		rank[rel] = i
	}

	// dicho evita que el mismo texto salga dos veces.
	//
	// Hace falta porque las capas genericas hablan de propiedades, no de
	// campeones: si el ADC y el support enemigos pegan los dos daño fisico,
	// los dos generan la misma frase. La misma linea repetida no informa nada
	// y se lee como que el programa esta roto. Ademas rompe la reescritura con
	// IA, que tiende a fusionar dos lineas iguales y devuelve una de menos,
	// incumpliendo el contrato uno a uno.
	dicho := make(map[string]bool, MaxAdvice)
	nuevo := func(text string) bool {
		if text == "" || dicho[text] {
			return false
		}
		dicho[text] = true
		return true
	}

	// Tu plan va PRIMERO de todo, y fuera del reparto por el mismo motivo que
	// los de composicion: no compite con ningun carril porque no habla de un
	// rival. Arriba de los de composicion porque antes de saber que comprar
	// hay que saber si esta partida se juega para adelante o para atras.
	var out []Advice
	for _, text := range yourPlanAdvice(lang, mine, myRatings, v.Enemies) {
		if !nuevo(text) {
			continue
		}
		out = append(out, Advice{
			Enemy:    yourName(v),
			Relation: RelYou,
			Label:    RelYou.Label(lang),
			Text:     text,
		})
	}

	// El tip de composicion va despues y tambien fuera del reparto: no compite
	// con ningun carril porque no habla de un campeon, y es el que mas rinde
	// para alguien que esta empezando.
	if text := teamDamageAdvice(lang, v.Enemies); nuevo(text) {
		out = append(out, Advice{Relation: RelTeam, Label: RelTeam.Label(lang), Text: text})
	}

	// byRelation guarda, por relacion, **una fila por enemigo**. El reparto de
	// mas abajo toma un tip de cada fila por vuelta, asi que agrupar por
	// enemigo es lo que evita que un solo rival se coma el presupuesto.
	byRelation := make(map[Relation][][]Advice, len(order))

	// generic son los enemigos que no pudimos ubicar en la composicion: sin
	// rol de la LCU y sin un carril tipico conocido. Van aparte y solo llenan
	// lo que sobra del presupuesto, para que nunca le ganen a un tip que si
	// sabe de quien habla.
	// Una fila por enemigo, igual que byRelation: el reparto de abajo tiene
	// que poder darle una linea a cada uno antes de darle la segunda a nadie.
	var generic [][]Advice

	for _, enemy := range v.Enemies {
		if enemy.ChampionAlias == "" {
			continue // todavia no sabemos quien es, o no esta en el catalogo
		}

		relation, uncertain := resolveRelation(myRole, enemy, rank)
		if _, relevant := rank[relation]; !relevant {
			// Las fichas primero, tambien aca. No ubicar a un enemigo en la
			// composicion no borra lo que alguien escribio sobre el: una
			// ficha sin relacion fijada —"sus cajas te hacen huir"— vale lo
			// mismo sepamos o no en que carril juega. Esto faltaba, y hacia
			// que las fichas mas especificas no se vieran nunca para los
			// campeones que la LCU no ubica.
			texts := threatsFor(lang, enemy.ChampionAlias, RelNone)
			if len(texts) == 0 {
				texts = ratingAdvice(lang, enemy.Ratings)
			}
			if len(texts) == 0 {
				if text := classAdvice(lang, enemy.ChampionRoles); text != "" {
					texts = []string{text}
				}
			}
			fila := make([]Advice, 0, len(texts))
			for _, text := range texts {
				if !nuevo(text) {
					continue
				}
				fila = append(fila, Advice{
					Enemy:    displayName(enemy),
					Relation: RelNone,
					Label:    RelNone.Label(lang),
					Text:     text,
				})
			}
			if len(fila) > 0 {
				generic = append(generic, fila)
			}
			continue
		}

		// Primero las fichas escritas a mano, que son especificas, y despues
		// lo que se deriva de los atributos. Lo especifico le gana a lo
		// generico cuando hay que recortar.
		theirs := attrsFor(enemy.ChampionAlias)
		texts := threatsFor(lang, enemy.ChampionAlias, relation)

		// Las fichas que se usaron tapan los derivados que dirian lo mismo. Si
		// no aplico ninguna ficha, los derivados salen completos.
		var covered Kit
		if len(texts) > 0 {
			covered = cardsCover[normalizeAlias(enemy.ChampionAlias)]
		}
		texts = append(texts, comparative(lang, mine, theirs, relation, covered)...)

		// Ni ficha ni atributos: es uno de los ~140 campeones sin datos
		// escritos a mano. Lo que sabemos es su clase, y con eso alcanza para
		// no dejarlo sin una linea.
		if len(texts) == 0 {
			texts = ratingAdvice(lang, enemy.Ratings)
		}
		if len(texts) == 0 {
			if text := classAdvice(lang, enemy.ChampionRoles); text != "" {
				texts = []string{text}
			}
		}

		fila := make([]Advice, 0, len(texts))
		for _, text := range texts {
			if !nuevo(text) {
				continue
			}
			fila = append(fila, Advice{
				Enemy:     displayName(enemy),
				Relation:  relation,
				Label:     relation.Label(lang),
				Text:      text,
				Uncertain: uncertain,
			})
		}
		if len(fila) > 0 {
			byRelation[relation] = append(byRelation[relation], fila)
		}
	}

	// Round-robin: una vuelta toma el primer tip de **cada enemigo**, primero
	// los que pudimos ubicar en la composicion y despues los que no, y recien
	// en la vuelta siguiente los segundos.
	//
	// Repartir vence a ordenar cuando el espacio es chico, y la unidad del
	// reparto es el enemigo, no la relacion: con cinco rivales y seis lineas,
	// que uno se lleve dos antes de que otro tenga una deja campeones mudos.
	// Eso es justo lo que mas se nota en pantalla.
	//
	// Los que no pudimos ubicar van despues dentro de cada vuelta, no al
	// final de todo: valen menos que un tip que sabe de quien habla, pero una
	// primera linea suya vale mas que la segunda de otro.
	// Mientras falten picks, como mucho DOS lineas por rival.
	//
	// Sin esto el reparto le daba todo el presupuesto a los pocos enemigos
	// conocidos y despues se lo sacaba: en una partida real, con dos rivales
	// elegidos Pyke se llevo cinco de las siete lineas, y al completarse la
	// composicion se quedo con una. Desde la ventana eso no se ve como "hay
	// tips nuevos", se ve como el texto que estabas leyendo moviendose solo.
	// Lo reporto el usuario mirando la pantalla.
	//
	// El tope es el presupuesto dividido por los rivales que va a HABER, no
	// por los que ya eligieron.
	//
	// Esa division es la clave. Repartir entre los conocidos da de mas y hay
	// que sacarlo despues: con cinco rivales y siete lineas, dos por cabeza
	// son diez, asi que al cuarto pick alguien pierde su segunda linea. En
	// pantalla eso no se lee como "aparecen tips nuevos", se lee como el texto
	// que estabas leyendo moviendose solo. Se vio en tres partidas, primero
	// con cinco lineas para un solo rival y despues con el tope en dos.
	//
	// Dividiendo por el total, cada rival nace con las lineas que va a
	// conservar y los picks siguientes solo agregan. En 5v5 da una; en un modo
	// con menos jugadores da mas, sin tocar nada.
	pasadas := MaxAdvice
	if !CompositionComplete(v) && len(v.Enemies) > 0 {
		pasadas = MaxAdvice / len(v.Enemies)
		if pasadas < 1 {
			pasadas = 1
		}
	}

	for pass := 0; pass < pasadas && len(out) < MaxAdvice; pass++ {
		added := false

		filas := make([][]Advice, 0, len(byRelation)+len(generic))
		for _, relation := range order {
			filas = append(filas, byRelation[relation]...)
		}
		filas = append(filas, generic...)

		for _, fila := range filas {
			if pass >= len(fila) {
				continue
			}
			out = append(out, fila[pass])
			added = true
			if len(out) == MaxAdvice {
				return out
			}
		}
		if !added {
			break // no queda nada en ningun enemigo
		}
	}
	return out
}

// relevance es el mapa de relevancia del ADR 0012: a quien hay que mirar segun
// tu rol, en orden de importancia.
func relevance(myRole lcu.Position) []Relation {
	switch myRole {
	case lcu.PosTop, lcu.PosMid:
		return []Relation{RelLane, RelJungle, RelRoamer}

	case lcu.PosBot:
		// El support enemigo PRIMERO, antes que el ADC rival. No es un detalle
		// de orden: en bot el que te mata en el minuto 2 casi nunca es el ADC.
		return []Relation{RelPartner, RelLane, RelJungle}

	case lcu.PosSupport:
		return []Relation{RelLane, RelPartner, RelJungle}

	case lcu.PosJungle:
		return []Relation{RelJungle, RelRoamer, RelLaner}

	default:
		// Sin rol propio (ARAM, blind, personalizadas) no hay relaciones que
		// resolver: solo valen los tips que aplican siempre.
		return []Relation{RelNone}
	}
}

// relationFor decide que es un enemigo respecto de vos.
func relationFor(myRole, enemyRole lcu.Position) Relation {
	if myRole == lcu.PosUnknown || enemyRole == lcu.PosUnknown {
		return RelNone
	}

	switch {
	case enemyRole == lcu.PosJungle:
		// Antes que la igualdad: para un jungla, el jungla enemigo es el jungla
		// enemigo, no un "rival de carril".
		return RelJungle
	case enemyRole == myRole:
		return RelLane
	case isBotDuo(myRole, enemyRole):
		return RelPartner
	case myRole == lcu.PosJungle:
		return RelLaner
	case enemyRole == lcu.PosMid || enemyRole == lcu.PosSupport:
		return RelRoamer
	default:
		return RelNone
	}
}

func isBotDuo(a, b lcu.Position) bool {
	return (a == lcu.PosBot && b == lcu.PosSupport) || (a == lcu.PosSupport && b == lcu.PosBot)
}

// resolveRelation decide que es un enemigo respecto de vos, y si eso es un
// dato o una conjetura.
//
// Esto es lo que hace que los tips funcionen HOY, sin la inferencia de roles
// completa: un Blitzcrank solo se juega de support, asi que no hace falta
// deducir nada para saber que es el support enemigo.
//
// Cuando el campeon se juega en varios carriles se elige el que mas te importa
// segun tu rol —una Morgana enemiga, si vos sos ADC, es mucho mas probable que
// sea el support que el mid— y se devuelve uncertain para que la pantalla lo
// muestre con un "?".
func resolveRelation(myRole lcu.Position, enemy lcu.Slot, rank map[Relation]int) (relation Relation, uncertain bool) {
	// Si la LCU dio el rol, no hay nada que adivinar.
	if enemy.Position != lcu.PosUnknown {
		return relationFor(myRole, enemy.Position), false
	}

	lanes := lanesFor(enemy.ChampionAlias)
	switch len(lanes) {
	case 0:
		return RelNone, false
	case 1:
		return relationFor(myRole, lanes[0]), false
	}

	best, bestRank := RelNone, len(rank)+1
	for _, lane := range lanes {
		candidate := relationFor(myRole, lane)
		if position, relevant := rank[candidate]; relevant && position < bestRank {
			best, bestRank = candidate, position
		}
	}
	if best == RelNone {
		return RelNone, false
	}
	return best, true
}

// CompositionComplete dice si ya se sabe que eligieron todos los enemigos.
//
// Tiene dos usuarios y los dos la necesitan por el mismo motivo: con la
// composicion a medio armar, lo que se muestra todavia va a cambiar. El
// reparto de abajo la usa para no repartir de mas, y cmd/loltips para no
// gastar una llamada a la IA en tips que en diez segundos ya no van a estar.
//
// Un hover cuenta, porque el tip ya es el que corresponde a ese campeon.
func CompositionComplete(v *lcu.ChampSelectView) bool {
	if v == nil || len(v.Enemies) == 0 {
		return false
	}
	for _, e := range v.Enemies {
		if e.ChampionID == 0 {
			return false
		}
	}
	return true
}

// yourName es el nombre de TU campeon, para que la tarjeta de RelYou lleve tu
// cara y tu nombre en vez de los de un rival. Vacio si todavia no elegiste:
// entonces la tarjeta sale sin foto, que es mejor que salir con la de otro.
func yourName(v *lcu.ChampSelectView) string {
	if v == nil || v.You == nil {
		return ""
	}
	return displayName(*v.You)
}

func displayName(s lcu.Slot) string {
	if s.ChampionName != "" {
		return s.ChampionName
	}
	return s.ChampionAlias
}
