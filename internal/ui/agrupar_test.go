//go:build windows

package ui

import "testing"

// Dos tips del mismo campeon van en una tarjeta. Repetir cara y nombre se lee
// como que el programa duplico algo: paso en una partida real.
func TestAgruparJuntaAlMismoCampeon(t *testing.T) {
	entries := []TipEntry{
		{Label: "composicion", Text: "casi todo su daño es magico"},
		{Label: "carril", Enemy: "Malphite", Text: "su ultimate inicia peleas"},
		{Label: "carril", Enemy: "Malphite", Text: "esquiva su aturdimiento"},
		{Label: "rival", Enemy: "Renekton", Text: "su daño es fisico"},
	}

	got := agrupar(entries)
	if len(got) != 3 {
		t.Fatalf("esperaba 3 tarjetas (composicion, Malphite, Renekton), hubo %d", len(got))
	}
	if n := len(got[1].textos); n != 2 || got[1].cabecera.Enemy != "Malphite" {
		t.Errorf("Malphite tendria que ser una tarjeta con 2 textos, fue %q con %d",
			got[1].cabecera.Enemy, n)
	}
	if len(got[0].textos) != 1 || got[0].cabecera.Enemy != "" {
		t.Error("el tip de composicion no habla de un campeon: no se agrupa con nadie")
	}
}

// Dos tips de composicion seguidos no se juntan entre si: no son del mismo
// campeon, son de ninguno.
func TestLosTipsSinCampeonNoSeAgrupan(t *testing.T) {
	got := agrupar([]TipEntry{
		{Label: "composicion", Text: "uno"},
		{Label: "composicion", Text: "otro"},
	})
	if len(got) != 2 {
		t.Errorf("esperaba 2 tarjetas separadas, hubo %d", len(got))
	}
}
