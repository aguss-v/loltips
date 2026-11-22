package ui

import "testing"

func TestTElige(t *testing.T) {
	t.Cleanup(func() { SetLang("en") })

	// El default es ingles, igual que el del motor de tips: si alguien ve
	// ingles es porque fallo la deteccion, no porque lo elegimos.
	if got := T("hola", "hello"); got != "hello" {
		t.Errorf("sin SetLang: T devolvio %q, esperaba el ingles", got)
	}

	SetLang("es")
	if got := T("hola", "hello"); got != "hola" {
		t.Errorf("en castellano: T devolvio %q", got)
	}

	// Cualquier codigo que no sea "es" cae en ingles, incluido uno que no
	// existe: un idioma a medio traducir seria peor que el default.
	for _, code := range []string{"en", "", "pt", "es-AR"} {
		SetLang(code)
		if got := T("hola", "hello"); got != "hello" {
			t.Errorf("SetLang(%q): T devolvio %q, esperaba el ingles", code, got)
		}
	}
}
