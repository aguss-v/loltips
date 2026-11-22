package lcu

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxLCUStringLen acota el largo de cualquier string que venga de la LCU.
// El nombre de campeon mas largo ("Nunu & Willump") son 14 caracteres y el
// nombre de cola mas largo ronda los 30: 64 es holgado y a la vez evita que un
// valor absurdo rompa la tabla o se coma la pantalla.
const maxLCUStringLen = 64

// sanitize limpia un string que vino de la LCU antes de que lo use el resto
// del programa.
//
// Por que: la LCU es local, pero "local" no es lo mismo que "confiable". Estos
// strings terminan impresos en una terminal, y una secuencia de escape ANSI ahi
// puede borrar la pantalla, mover el cursor, reescribir el titulo de la ventana
// o, en algunas terminales, escribir el portapapeles. Los caracteres de formato
// Unicode (zero-width, overrides de bidi) son el otro lado del mismo problema:
// permiten que lo que se ve no sea lo que dice el dato.
//
// Se limpia en el borde del paquete y no en quien imprime, asi lo heredan gratis
// la terminal de hoy y la UI y los prompts de LLM que vienen despues.
// Ver ADR 0009.
func sanitize(s string) string {
	if s == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(s))

	runes := 0
	for _, r := range s {
		switch {
		case r == utf8.RuneError:
			continue // byte invalido (o U+FFFD literal): no aporta nada
		case unicode.IsControl(r):
			continue // \x1b y compania: de aca salen las secuencias ANSI
		case unicode.Is(unicode.Cf, r):
			continue // zero-width y overrides de bidi: texto que engania
		}
		b.WriteRune(r)
		runes++
		if runes == maxLCUStringLen {
			break
		}
	}

	return strings.TrimSpace(b.String())
}

// maxLCUListLen acota cuantos elementos aceptamos de una lista de la LCU. Un
// campeon tiene una o dos clases; ocho es holgado y evita que una respuesta
// absurda crezca sin limite.
const maxLCUListLen = 8

// sanitizeAll limpia una lista y descarta lo que quedo vacio.
func sanitizeAll(in []string) []string {
	if len(in) == 0 {
		return nil
	}

	out := make([]string, 0, min(len(in), maxLCUListLen))
	for _, s := range in {
		if clean := sanitize(s); clean != "" {
			out = append(out, clean)
			if len(out) == maxLCUListLen {
				break
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
