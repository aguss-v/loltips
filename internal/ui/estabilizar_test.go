//go:build windows

package ui

import "testing"

func nombres(entries []TipEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Enemy
	}
	return out
}

func iguales(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// El caso real: primero elige el jungla enemigo y su tarjeta queda arriba.
// Despues elige el rival de carril, que es una relacion MAS relevante, asi que
// los tips llegan con el carril primero. En pantalla eso empujaba al jungla
// hacia abajo mientras la persona lo estaba leyendo.
func TestEstabilizarNoMueveAlQueYaEstaba(t *testing.T) {
	w := &tipsWindow{}

	primero := w.estabilizar([]TipEntry{
		{Enemy: "", Label: "composicion", Text: "casi todo su daño es magico"},
		{Enemy: "Shaco", Label: "jungla", Text: "sus cajas te hacen huir"},
	})
	if got := nombres(primero); !iguales(got, []string{"", "Shaco"}) {
		t.Fatalf("primer render: %v", got)
	}

	// Llegan ordenados por relevancia: el carril antes que la jungla.
	segundo := w.estabilizar([]TipEntry{
		{Enemy: "", Label: "composicion", Text: "casi todo su daño es magico"},
		{Enemy: "Darius", Label: "carril", Text: "su tiron te lleva hacia el"},
		{Enemy: "Shaco", Label: "jungla", Text: "sus cajas te hacen huir"},
	})
	if got := nombres(segundo); !iguales(got, []string{"", "Shaco", "Darius"}) {
		t.Errorf("Darius se metio arriba de Shaco: %v", got)
	}

	// Y el que llega tercero tambien va al final, no al medio.
	tercero := w.estabilizar([]TipEntry{
		{Enemy: "Darius", Label: "carril", Text: "su tiron te lleva hacia el"},
		{Enemy: "Ahri", Label: "roamer", Text: "su encanto te da vuelta"},
		{Enemy: "Shaco", Label: "jungla", Text: "sus cajas te hacen huir"},
		{Enemy: "", Label: "composicion", Text: "casi todo su daño es magico"},
	})
	if got := nombres(tercero); !iguales(got, []string{"", "Shaco", "Darius", "Ahri"}) {
		t.Errorf("tercer render: %v", got)
	}
}

// Dos tips del mismo campeon tienen que quedar pegados y en el orden en que
// vinieron: el reparto ya decidio cual es el mas importante.
func TestEstabilizarConservaElOrdenDeCadaCampeon(t *testing.T) {
	w := &tipsWindow{}
	w.estabilizar([]TipEntry{{Enemy: "Shaco"}, {Enemy: "Darius"}})

	out := w.estabilizar([]TipEntry{
		{Enemy: "Darius", Text: "primero"},
		{Enemy: "Darius", Text: "segundo"},
		{Enemy: "Shaco", Text: "unico"},
	})
	if got := nombres(out); !iguales(got, []string{"Shaco", "Darius", "Darius"}) {
		t.Fatalf("agrupacion rota: %v", got)
	}
	if out[1].Text != "primero" || out[2].Text != "segundo" {
		t.Errorf("se dio vuelta el orden dentro del campeon: %q, %q", out[1].Text, out[2].Text)
	}
}
