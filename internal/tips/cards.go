package tips

// Threat es un tip escrito a mano sobre un campeon enemigo: la capa 1 del
// ADR 0012.
type Threat struct {
	// Text es el consejo, en una linea y en imperativo. Lo que hay que hacer o
	// no hacer, no una descripcion de la habilidad: "no te pares a campo
	// abierto" sirve, "su Q engancha" no.
	Text string

	// On son las relaciones en las que este tip aplica. Vacio = aplica siempre,
	// incluso sin saber los roles (ARAM, blind).
	On []Relation
}

func (t Threat) applies(relation Relation) bool {
	if len(t.On) == 0 {
		return true
	}
	for _, candidate := range t.On {
		if candidate == relation {
			return true
		}
	}
	return false
}

// bot son las dos relaciones del carril inferior: para la mayoria de los tips
// da lo mismo si el enemigo es tu rival directo o su acompaniante, porque el
// 2v2 se juega junto.
var bot = []Relation{RelLane, RelPartner}

// cardsByLang tiene una base de fichas por idioma.
//
// Un archivo por idioma, con las mismas claves y las mismas relaciones: hay un
// test que falla si una base tiene un campeon que la otra no, o si el mismo
// campeon tiene distinta cantidad de fichas. Agregar un idioma es traducir un
// archivo, no tocar el motor.
var cardsByLang = map[Lang]map[string][]Threat{
	ES: cardsES,
	EN: cardsEN,
}

// cardsCover dice que amenazas del kit ya estan explicadas por las fichas
// escritas a mano de un campeon, para que la capa derivada no repita el mismo
// consejo con otras palabras: si la ficha del Blitzcrank ya dice como pararse
// frente al gancho, "esquiva su agarre" no agrega nada.
//
// Va en una tabla aparte y no dentro de cada ficha para no duplicar metadatos
// en cada idioma: el texto cambia, lo que la ficha cubre no. Y es por campeon
// y no por ficha porque es la granularidad que importa: alcanza con saber que
// alguien ya se ocupo de esa amenaza.
//
// Un campeon que NO esta aca recibe los tips derivados completos, que es lo que
// queremos para los ~145 campeones que todavia no tienen ficha.
var cardsCover = map[string]Kit{
	"blitzcrank":  KitHook,
	"thresh":      KitHook,
	"nautilus":    KitHook,
	"darius":      KitHook,
	"leona":       KitStun,
	"amumu":       KitStun | KitEngage,
	"ashe":        KitStun,
	"veigar":      KitStun,
	"annie":       KitStun,
	"caitlyn":     KitRoot,
	"lux":         KitRoot,
	"leesin":      KitEngage,
	"rakan":       KitEngage,
	"malphite":    KitStun | KitEngage,
	"renekton":    KitStun,
	"ekko":        KitStun,
	"shaco":       KitInvisible,
	"ahri":        KitStun,
	"yone":        KitEngage,
	"jax":         KitEngage,
	"aatrox":      KitHook,
	"nami":        KitStun,
	"senna":       KitRoot,
	"braum":       KitStun,
	"alistar":     KitStun | KitEngage,
	"viego":       KitStun | KitExecute,
	"hecarim":     KitEngage,
	"soraka":      KitRoot,
	"garen":       KitExecute,
	"chogath":     KitExecute,
	"pyke":        KitExecute,
	"fizz":        KitStun,
	"akali":       KitInvisible,
	"talon":       KitInvisible,
	"syndra":      KitStun,
	"orianna":     KitStun,
	"sylas":       KitEngage,
	"twistedfate": KitStun,
	"malzahar":    KitStun,
	"khazix":      KitInvisible | KitEngage,
	"vi":          KitStun | KitEngage,
	"nocturne":    KitStun | KitEngage,
	"rengar":      KitInvisible | KitEngage,
	"kayn":        KitEngage,
	"jarvaniv":    KitStun | KitEngage,
	"nunu":        KitStun | KitEngage,
	"fiora":       KitStun,
	"camille":     KitStun | KitEngage,
	"irelia":      KitStun,
	"mordekaiser": KitHook,
	"sett":        KitStun | KitHook,
	"riven":       KitStun | KitEngage,
	"samira":      KitEngage,
	"xayah":       KitRoot,
	"janna":       KitStun,
	"zyra":        KitRoot,
	"bard":        KitStun,
}

// threatsFor devuelve los textos de las fichas de un campeon que aplican a una
// relacion, en el idioma pedido.
func threatsFor(lang Lang, alias string, relation Relation) []string {
	cards, ok := cardsByLang[lang]
	if !ok {
		cards = cardsByLang[DefaultLang]
	}

	var out []string
	for _, threat := range cards[normalizeAlias(alias)] {
		if threat.applies(relation) {
			out = append(out, threat.Text)
		}
	}
	return out
}

// Guia para escribir fichas, que es como se hace mas accionable un tip.
//
// Lo que motivo esta nota: un usuario perdio un carril leyendo "esquiva su
// aturdimiento: es lo que habilita el resto de su combo" contra un Malphite.
// El consejo no era falso, era **generico**: el aturdimiento de Malphite ES su
// definitiva y ES la pelea entera. Pensando que venia un combo detras, jugo
// esperando algo que no existia.
//
// De ahi tres reglas, ademas de las tres de cards_es.go:
//
//  4. **Nombrá la habilidad.** "Su W aturde" se puede mirar en pantalla; "tiene
//     control de masas" no se puede hacer nada con eso.
//
//  5. **Decí si es todo o parte.** Si la definitiva es el combate entero, esa
//     es la informacion: la persona tiene que saber si esperar algo mas o no.
//
//  6. **Decí cuándo.** "Con la barra de furia llena", "desde el nivel 6",
//     "cuando ya usó la primera mitad de la E". Un consejo sin momento no
//     cambia ninguna decision.
//
// Las habilidades se verifican contra la descripcion que da el cliente, no de
// memoria: el JSON de cada campeon trae nombre y texto de cada hechizo. Ver
// CONTRIBUTING.md.
