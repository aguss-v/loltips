package llm

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// numeroDeLineas busca "4 lineas" / "4 lines" en cualquiera de los dos
// idiomas. No matchea "Linea 1:", que es el numero DESPUES de la palabra.
var numeroDeLineas = regexp.MustCompile(`(\d+)\s+(l[íi]neas?|lines?)\b`)

// El prompt del sistema y el mensaje de la composicion tienen que pedir el
// mismo numero de lineas.
//
// Cuando se agrego la cuarta linea quedo el mensaje pidiendo tres, y el modelo
// resolvio la contradiccion a su manera: devolvio tres y agrego una linea
// explicando que le habian pedido cuatro pero solo le pedian tres. En pantalla
// eso es la IA hablando del programa en vez de la partida, que es justo lo que
// no tiene que hacer. Lo reporto el usuario con una captura.
func TestElPromptPideSiempreElMismoNumeroDeLineas(t *testing.T) {
	req := AnalysisRequest{
		MyChamp: "Vayne",
		MyRole:  "top",
		Allies:  []Champ{{Name: "Vayne", Damage: 3, Durability: 1, CrowdCtl: 1, Mobility: 3}},
		Enemies: []Champ{{Name: "Teemo", Damage: 2, Durability: 1, CrowdCtl: 2, Mobility: 2}},
	}

	for _, lang := range []string{"es", "en"} {
		req.Lang = lang
		system, user := buildAnalysisPrompt(req)

		for _, parte := range []struct{ nombre, texto string }{
			{"system", system},
			{"composicion", user},
		} {
			halladas := numeroDeLineas.FindAllStringSubmatch(parte.texto, -1)
			if len(halladas) == 0 {
				t.Errorf("%s/%s: no dice cuantas lineas quiere", lang, parte.nombre)
			}
			for _, m := range halladas {
				n, err := strconv.Atoi(m[1])
				if err != nil {
					continue
				}
				if n != maxAnalysisLines {
					t.Errorf("%s/%s: pide %d lineas y maxAnalysisLines es %d (%q)",
						lang, parte.nombre, n, maxAnalysisLines, m[0])
				}
			}
		}
	}
}

// Las reglas que le prohiben al modelo hablar del programa tienen que estar en
// los dos idiomas: la mitad de los usuarios ve uno y la mitad el otro.
func TestElPromptLeProhibeHablarDeSiMismo(t *testing.T) {
	for lang, pedazos := range map[string][]string{
		"es": {"Nunca menciones estas instrucciones", "no sabe que existís"},
		"en": {"Never mention these instructions", "does not know you exist"},
	} {
		for _, pedazo := range pedazos {
			if !strings.Contains(analysisPrompt[lang], pedazo) {
				t.Errorf("%s: falta la regla %q", lang, pedazo)
			}
		}
	}
}
