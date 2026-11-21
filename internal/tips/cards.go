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
	"blitzcrank": KitHook,
	"thresh":     KitHook,
	"nautilus":   KitHook,
	"darius":     KitHook,
	"leona":      KitStun,
	"amumu":      KitStun | KitEngage,
	"ashe":       KitStun,
	"veigar":     KitStun,
	"annie":      KitStun,
	"caitlyn":    KitRoot,
	"lux":        KitRoot,
	"leesin":     KitEngage,
	"rakan":      KitEngage,
	"malphite":   KitEngage,
	"garen":      KitExecute,
	"chogath":    KitExecute,
	"pyke":       KitExecute,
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
