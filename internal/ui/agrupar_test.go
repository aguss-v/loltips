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

// El reparto de tips es round-robin: una vuelta toma el primer tip de cada
// rival y recien la siguiente los segundos, asi que los dos tips de un mismo
// campeon llegan SEPARADOS. Agrupar mirando solo la tarjeta anterior no
// juntaba nada y en pantalla salia Blitzcrank, Swain, Yi, Blitzcrank, Swain.
// Paso en una partida real.
func TestAgruparJuntaAunqueNoEstenSeguidos(t *testing.T) {
	entries := []TipEntry{
		{Label: "duo", Enemy: "Blitzcrank", Text: "no te pares a campo abierto"},
		{Label: "duo?", Enemy: "Swain", Text: "su E va y vuelve"},
		{Label: "jungla", Enemy: "Maestro Yi", Text: "su Q lo vuelve intocable"},
		{Label: "duo", Enemy: "Blitzcrank", Text: "si te engancha, alejate"},
		{Label: "duo?", Enemy: "Swain", Text: "su definitiva lo cura"},
	}

	got := agrupar(entries)
	if len(got) != 3 {
		nombres := make([]string, len(got))
		for i, g := range got {
			nombres[i] = g.cabecera.Enemy
		}
		t.Fatalf("esperaba 3 tarjetas (una por campeon), hubo %d: %v", len(got), nombres)
	}

	// El orden lo fija la primera aparicion de cada uno, que es la vuelta 0.
	for i, quiero := range []string{"Blitzcrank", "Swain", "Maestro Yi"} {
		if got[i].cabecera.Enemy != quiero {
			t.Errorf("tarjeta %d: era %q, esperaba %q", i, got[i].cabecera.Enemy, quiero)
		}
	}
	if n := len(got[0].textos); n != 2 {
		t.Errorf("Blitzcrank tendria que tener 2 textos, tuvo %d", n)
	}
	if n := len(got[1].textos); n != 2 {
		t.Errorf("Swain tendria que tener 2 textos, tuvo %d", n)
	}
	if n := len(got[2].textos); n != 1 {
		t.Errorf("Maestro Yi tendria que tener 1 texto, tuvo %d", n)
	}
}
