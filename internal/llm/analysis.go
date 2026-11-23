package llm

import (
	"errors"
	"fmt"
	"strings"
)

// La lectura de la partida: lo unico donde el modelo **opina** en vez de
// reescribir.
//
// El resto del paquete existe para que el modelo no aporte conocimiento de
// League ([ADR 0014]), y eso sigue valiendo para los tips. Pero hay una
// pregunta que los datos no pueden contestar y que es justo la que uno le
// haria a alguien que sabe: *con esta composicion enfrente, ¿como se juega?*
// Eso no sale de una tabla de atributos, porque no es un hecho sobre un
// campeon sino una lectura de los cinco juntos.
//
// Las diferencias con el camino de los tips, que son las que la hacen
// aceptable ([ADR 0019]):
//
//  1. **Va aparte y dice que es una lectura**, no un dato. Los tips
//     deterministas siguen siendo lo primero en pantalla y no dependen de
//     esto.
//  2. **Solo habla de los campeones que le pasamos**, con los numeros que da
//     el cliente. No se le pide que recuerde nada de un parche.
//  3. **Tres lineas como maximo.** Si no entra en tres lineas, no es una
//     lectura: es un ensayo que nadie va a leer con 30 segundos de reloj.
//
// [ADR 0014]: docs/adr/0014-la-ia-reescribe-no-opina.md
// [ADR 0019]: docs/adr/0019-la-lectura-de-la-partida.md

// maxAnalysisLines es cuantas lineas se aceptan de la lectura.
const maxAnalysisLines = 3

// maxAnalysisRunes es el largo de cada linea de la lectura. Es mas que el de
// un tip porque son oraciones, no ordenes: un tip dice "esquiva la W" y esto
// explica como se juega la partida.
//
// El modelo se pasa del largo que se le pide mas o menos siempre, asi que el
// tope real esta por encima del que dice el prompt. Lo que no se puede hacer
// es cortar a mitad de palabra: se lee como que el programa se rompio.
const maxAnalysisRunes = 240

// Champ es un campeon de la partida, tal como se lo describimos al modelo.
//
// Los numeros son los que da el cliente de LoL (del 1 al 3) y no una opinion
// nuestra, asi que el modelo razona sobre los mismos datos que la persona ve
// en su pantalla al elegir campeon.
type Champ struct {
	Name       string
	Role       string // puede estar vacio: la LCU no da los roles enemigos
	Damage     int
	Durability int
	CrowdCtl   int
	Mobility   int
	DamageType string // "magic", "physical", "mixed" o ""
}

// AnalysisRequest es la composicion completa. Igual que Request, no tiene
// donde meter un dato personal: nombres de campeon y nada mas.
type AnalysisRequest struct {
	Lang    string
	MyChamp string
	MyRole  string
	Allies  []Champ
	Enemies []Champ
}

// maxTokensForAnalysis acota la respuesta. Tres lineas de 140 caracteres
// entran holgadas; el margen es para que el modelo no quede cortado a mitad de
// una oracion, que se nota mas que una linea de menos.
const maxTokensForAnalysis = 400

// parseAnalysis valida la respuesta de la lectura.
//
// Es mas tolerante que el contrato uno a uno de los tips —aca no hay un
// numero exacto de lineas que tenga que cerrar— pero igual recorta: si el
// modelo se entusiasma y manda seis lineas, se muestran las tres primeras.
func parseAnalysis(raw string) ([]string, error) {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = cleanLine(line)
		if line == "" {
			continue
		}
		line = recortarEnPalabra(line, maxAnalysisRunes)
		out = append(out, line)
		if len(out) == maxAnalysisLines {
			break
		}
	}
	if len(out) == 0 {
		return nil, errors.New("llm: la lectura vino vacia")
	}
	return out, nil
}

// analysisPrompt es fijo, como el de los tips, para que el proveedor lo
// cachee: lo unico que se paga por partida es la composicion.
var analysisPrompt = map[string]string{
	"es": `Sos un jugador con mucha experiencia en League of Legends, explicándole a alguien que recién aprende cómo se juega la partida que tiene enfrente.

Te paso las dos composiciones con los números con los que Riot describe a cada campeón, del 1 al 3: daño, aguante, control de masas y movilidad, más el tipo de daño.

Reglas, todas obligatorias:
- Exactamente 3 líneas, sin numerar, sin viñetas, sin preámbulo y sin línea en blanco entre medio.
- Línea 1: cómo gana esta partida tu equipo, en una oración.
- Línea 2: qué es lo más peligroso del equipo rival, en una oración.
- Línea 3: qué hacer en los primeros minutos, en una oración.
- Hablá SOLO de los campeones que te paso. No menciones ninguno que no esté en la lista.
- Nada de builds exactas, runas, números de daño, porcentajes ni tiempos de enfriamiento: no los tenés y no hay que inventarlos.
- Si de un campeón no estás seguro, hablá de la composición en general y no de él.
- Una oración corta por línea, de hasta 130 caracteres, en español rioplatense (de vos, no de tú) y dirigida a quien lee.`,

	"en": `You are a very experienced League of Legends player, explaining to a beginner how to play the game in front of them.

You get both team compositions with Riot's own 1-to-3 ratings for each champion: damage, durability, crowd control and mobility, plus damage type.

Rules, all mandatory:
- Exactly 3 lines, no numbering, no bullets, no preamble, no blank lines in between.
- Line 1: how your team wins this game, in one sentence.
- Line 2: what is most dangerous about the enemy team, in one sentence.
- Line 3: what to do in the first few minutes, in one sentence.
- Talk ONLY about the champions given to you. Do not mention any champion that is not on the list.
- No exact builds, runes, damage numbers, percentages or cooldowns: you don't have them and must not invent them.
- If you are unsure about a champion, talk about the composition in general instead.
- One short sentence per line, up to 130 characters, addressed to the reader.`,
}

// recortarEnPalabra corta en el ultimo espacio antes del limite, no en el
// medio de una palabra.
func recortarEnPalabra(line string, max int) string {
	runas := []rune(line)
	if len(runas) <= max {
		return line
	}
	corte := string(runas[:max])
	if i := strings.LastIndexAny(corte, " 	"); i > max/2 {
		corte = corte[:i]
	}
	return strings.TrimRight(strings.TrimSpace(corte), ",;:") + "..."
}

func buildAnalysisPrompt(req AnalysisRequest) (system, user string) {
	lang := req.Lang
	if _, ok := analysisPrompt[lang]; !ok {
		lang = "en"
	}

	es := lang == "es"
	var b strings.Builder

	if es {
		b.WriteString("COMPOSICIONES\n")
		if req.MyChamp != "" {
			fmt.Fprintf(&b, "Juego con: %s", req.MyChamp)
			if req.MyRole != "" {
				b.WriteString(", rol " + req.MyRole)
			}
			b.WriteString("\n")
		}
		b.WriteString("\nMi equipo:\n")
		writeChamps(&b, req.Allies, es)
		b.WriteString("\nEquipo rival:\n")
		writeChamps(&b, req.Enemies, es)
		b.WriteString("\nDevolvé 3 líneas, nada más.")
	} else {
		b.WriteString("COMPOSITIONS\n")
		if req.MyChamp != "" {
			fmt.Fprintf(&b, "Playing as: %s", req.MyChamp)
			if req.MyRole != "" {
				b.WriteString(", role " + req.MyRole)
			}
			b.WriteString("\n")
		}
		b.WriteString("\nMy team:\n")
		writeChamps(&b, req.Allies, es)
		b.WriteString("\nEnemy team:\n")
		writeChamps(&b, req.Enemies, es)
		b.WriteString("\nReturn 3 lines, nothing else.")
	}

	return analysisPrompt[lang], b.String()
}

func writeChamps(b *strings.Builder, champs []Champ, es bool) {
	for _, c := range champs {
		if c.Name == "" {
			continue
		}
		b.WriteString("- " + c.Name)
		if c.Role != "" {
			b.WriteString(" (" + c.Role + ")")
		}
		// Los numeros solo si los tenemos: un cero no es "bajo", es "no se".
		if c.Damage > 0 {
			if es {
				fmt.Fprintf(b, ": daño %d, aguante %d, control %d, movilidad %d",
					c.Damage, c.Durability, c.CrowdCtl, c.Mobility)
			} else {
				fmt.Fprintf(b, ": damage %d, durability %d, cc %d, mobility %d",
					c.Damage, c.Durability, c.CrowdCtl, c.Mobility)
			}
			if c.DamageType != "" {
				b.WriteString(", " + c.DamageType)
			}
		}
		b.WriteString("\n")
	}
}
