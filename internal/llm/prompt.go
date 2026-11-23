package llm

import (
	"fmt"
	"strings"
)

// systemPrompt es fijo a proposito, y va primero en la llamada: los
// proveedores cachean el prefijo del prompt, asi que lo unico que se paga en
// cada champ select es el bloque variable, que son unas pocas lineas.
//
// Lo que las reglas protegen, en orden de importancia: que no invente (un tip
// falso en una partida es peor que no mostrar nada), que respete el contrato
// uno a uno (es lo que hace que validar sea contar lineas) y que el texto
// entre en pantalla.
var systemPrompt = map[string]string{
	"es": `Sos un asistente que reescribe consejos de League of Legends para mostrarlos en la pantalla de selección de campeones.

Reglas, todas obligatorias:
- Usá SOLO los hechos del bloque DATOS. No agregues consejos, habilidades, objetos, tiempos ni números que no estén ahí.
- Devolvé exactamente una línea por cada tip del bloque DATOS, en el mismo orden en que vienen.
- Una línea por tip: sin numerar, sin corchetes, sin viñetas, sin preámbulo y sin línea en blanco entre medio.
- Cada línea en imperativo, hasta 120 caracteres, en español rioplatense (de vos, no de tú).
- Podés adaptar el consejo al campeón con el que juega quien lee, y acortarlo o hacerlo más directo. No podés agregarle información que no esté en los datos.
- Si un tip ya está bien como está, devolvelo igual.`,

	"en": `You rewrite League of Legends advice to be shown on the champion select screen.

Rules, all mandatory:
- Use ONLY the facts in the DATA block. Do not add advice, abilities, items, timings or numbers that are not there.
- Return exactly one line per tip in the DATA block, in the same order they are given.
- One line per tip: no numbering, no brackets, no bullets, no preamble, no blank lines in between.
- Each line imperative, up to 120 characters.
- You may adapt the advice to the champion the reader is playing, and make it shorter or more direct. You may not add information that is not in the data.
- If a tip is already fine, return it unchanged.`,
}

// buildPrompt arma el par (sistema, usuario) de la llamada.
func buildPrompt(req Request) (system, user string) {
	lang := req.Lang
	if _, ok := systemPrompt[lang]; !ok {
		lang = "en"
	}

	var b strings.Builder
	if lang == "es" {
		b.WriteString("DATOS\n")
		if req.MyChamp != "" {
			b.WriteString("Juego con: " + req.MyChamp)
			if req.MyRole != "" {
				b.WriteString(", rol " + req.MyRole)
			}
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "\nTips a reescribir (%d, en este orden):\n", len(req.Facts))
	} else {
		b.WriteString("DATA\n")
		if req.MyChamp != "" {
			b.WriteString("Playing as: " + req.MyChamp)
			if req.MyRole != "" {
				b.WriteString(", role " + req.MyRole)
			}
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "\nTips to rewrite (%d, in this order):\n", len(req.Facts))
	}

	for i, fact := range req.Facts {
		// Enemy vacio es el tip de composicion: habla del equipo entero, no de
		// un campeon. El modelo tiene que ver una linea limpia, no un
		// "[composicion] : " con el separador colgando.
		if fact.Enemy == "" {
			fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, fact.Label, fact.Text)
			continue
		}
		fmt.Fprintf(&b, "%d. [%s] %s: %s\n", i+1, fact.Label, fact.Enemy, fact.Text)
	}

	if lang == "es" {
		fmt.Fprintf(&b, "\nDevolvé %d líneas, nada más.", len(req.Facts))
	} else {
		fmt.Fprintf(&b, "\nReturn %d lines, nothing else.", len(req.Facts))
	}

	return systemPrompt[lang], b.String()
}

// maxTokensFor acota la respuesta a lo que puede ocupar el contrato: una linea
// por hecho, de 120 caracteres. Es un tope de costo y a la vez una baranda
// contra que el modelo se vaya de tema.
func maxTokensFor(facts int) int {
	const perTip = 60 // tokens holgados para 120 caracteres
	if facts < 1 {
		facts = 1
	}
	return 64 + facts*perTip
}
