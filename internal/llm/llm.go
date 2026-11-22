// Package llm reescribe los tips con un modelo de lenguaje.
//
// La regla que ordena todo el paquete: **el modelo no aporta conocimiento de
// League, reescribe hechos que ya vienen resueltos.** Los hechos salen de
// internal/tips —fichas escritas a mano y comparaciones de atributos— y el
// modelo los adapta al campeon con el que estas jugando. Si el prompt le
// pidiera "deci como jugarle a Morgana", el modelo tendria que *saber*, y ahi
// es donde inventa. Ver [ADR 0012].
//
// De ahi salen las tres reglas del paquete:
//
//  1. **Contrato uno a uno.** Entran N hechos, tienen que salir N lineas en el
//     mismo orden. Las etiquetas, el orden y la marca de conjetura las decide
//     internal/tips y el modelo no las toca. Validar eso es contar lineas, y
//     por eso no hay que parsear nada que el modelo pueda inventar.
//  2. **Si algo no cierra, se descarta todo.** Quien llama ya tiene los tips
//     deterministas en pantalla, asi que no mostrar la version de IA no es una
//     falla: es el comportamiento normal.
//  3. **Nada identificatorio en el prompt.** Solo nombres de campeon y roles.
//     No es disciplina: internal/lcu nunca carga los puuid ni los nombres de
//     las otras personas de la partida, asi que no hay nada que filtrar.
//
// [ADR 0012]: docs/adr/0012-tips-por-relacion-no-por-carril.md
package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/aguss-v/loltips/internal/config"
	"github.com/aguss-v/loltips/internal/secrets"
)

// maxTipRunes es el largo maximo de un tip reescrito. El modelo tiende a
// estirarse si no se le pone un tope, y en champ select no hay tiempo de leer
// un parrafo.
const maxTipRunes = 160

// ErrNoProvider indica que no hay proveedor configurado o que le falta la API
// key. No es un error para mostrar: significa "segui con los tips de siempre".
var ErrNoProvider = errors.New("llm: no hay un proveedor de IA configurado")

// Fact es un tip determinista que el modelo tiene que reescribir.
type Fact struct {
	Label string // "duo", "carril", "jungla?"
	Enemy string
	Text  string
}

// Request es todo lo que el modelo recibe. Que este struct sea tan chico es la
// garantia de privacidad: no hay dónde meter un dato personal.
type Request struct {
	Lang    string // "es" o "en"
	MyChamp string
	MyRole  string
	Facts   []Fact
}

// Rewriter es un proveedor capaz de reescribir tips.
type Rewriter interface {
	// Rewrite devuelve un texto por cada Fact, en el mismo orden. El contexto
	// manda: quien llama le pone un timeout corto.
	Rewrite(ctx context.Context, req Request) ([]string, error)

	// Name identifica al proveedor para los mensajes de diagnostico. Nunca
	// incluye la API key.
	Name() string
}

// New arma el proveedor que corresponda a la configuracion.
//
// La API key se lee recien aca y se le pasa al proveedor, que la usa solo para
// el header de autenticacion. No se guarda en el archivo de configuracion ni
// se loguea en ningun lado (ADR 0004).
func New(settings config.Settings) (Rewriter, error) {
	provider := config.ProviderByID(settings.Provider)

	if !provider.NeedsKey {
		// Modelo local: no hay key y no sale nada de la maquina.
		return newOpenAICompatible(
			provider.ID,
			strings.TrimRight(settings.LocalEndpointOrDefault(), "/"),
			"", settings.Model,
		), nil
	}

	key, err := secrets.Get(secrets.Target(provider.ID))
	switch {
	case errors.Is(err, secrets.ErrNotFound), err == nil && strings.TrimSpace(key) == "":
		return nil, fmt.Errorf("%w: falta la API key de %s", ErrNoProvider, provider.Label)
	case err != nil:
		return nil, fmt.Errorf("llm: no se pudo leer la API key: %w", err)
	}

	switch provider.ID {
	case "anthropic":
		return newAnthropic(key, settings.Model), nil
	case "openai":
		return newOpenAICompatible(provider.ID, "https://api.openai.com", key, settings.Model), nil
	default:
		return nil, fmt.Errorf("%w: proveedor %q desconocido", ErrNoProvider, provider.ID)
	}
}

// FactsFrom es un helper para que quien llama no tenga que armar los Facts a
// mano, pero el paquete no importa internal/tips: recibe los tres campos ya
// desarmados. Asi el motor de tips no sabe nada de IA y este paquete no sabe
// nada de relaciones.
func FactsFrom(labels, enemies, texts []string) []Fact {
	n := len(labels)
	if len(enemies) < n {
		n = len(enemies)
	}
	if len(texts) < n {
		n = len(texts)
	}

	facts := make([]Fact, 0, n)
	for i := 0; i < n; i++ {
		facts = append(facts, Fact{Label: labels[i], Enemy: enemies[i], Text: texts[i]})
	}
	return facts
}

// parseLines valida la respuesta del modelo contra el contrato uno a uno.
//
// Es estricta con la cantidad y tolerante con el formato: si el modelo numera
// las lineas o les agrega la etiqueta entre corchetes, se lo perdona y se lo
// saca. Lo que no se perdona es devolver otra cantidad de tips, porque ahi ya
// no se sabe cual corresponde a cual.
func parseLines(req Request, raw string) ([]string, error) {
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if cleaned := cleanLine(line); cleaned != "" {
			lines = append(lines, cleaned)
		}
	}

	if len(lines) != len(req.Facts) {
		return nil, fmt.Errorf("llm: el modelo devolvio %d lineas y se le pidieron %d", len(lines), len(req.Facts))
	}

	for i, line := range lines {
		if len([]rune(line)) > maxTipRunes {
			lines[i] = string([]rune(line)[:maxTipRunes])
		}
	}
	return lines, nil
}

func cleanLine(line string) string {
	line = strings.TrimSpace(line)

	// Caracteres de control: no deberian venir, pero esto termina en una
	// terminal y en una ventana, igual que el texto de la LCU (ADR 0010).
	line = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, line)

	// Numeracion o viñetas que el modelo agrega por su cuenta.
	line = strings.TrimLeft(line, "-*• \t")
	if i := strings.IndexByte(line, '.'); i > 0 && i <= 2 && isAllDigits(line[:i]) {
		line = strings.TrimSpace(line[i+1:])
	}
	// La etiqueta entre corchetes la pone internal/tips, no el modelo.
	if strings.HasPrefix(line, "[") {
		if end := strings.IndexByte(line, ']'); end > 0 {
			line = strings.TrimSpace(line[end+1:])
		}
	}
	return strings.TrimSpace(line)
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}
