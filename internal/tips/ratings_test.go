package tips

import (
	"strings"
	"testing"

	"github.com/aguss-v/loltips/internal/lcu"
)

func TestRatingAdviceSoloAfirmaEnLosExtremos(t *testing.T) {
	// Todo en 2: no se puede afirmar nada y no hay que decir nada.
	tibio := lcu.Ratings{Damage: 2, Durability: 2, CrowdControl: 2, Mobility: 2, Utility: 2}
	if got := ratingAdvice(ES, tibio); len(got) != 0 {
		t.Errorf("con todo en 2 no hay nada cierto que decir, dijo %q", got)
	}

	// Sin datos tampoco.
	if got := ratingAdvice(ES, lcu.Ratings{}); got != nil {
		t.Errorf("sin ratings esperaba nil, fue %q", got)
	}

	// Un mago de ráfaga: daño mágico, frágil y escurridizo.
	ahri := lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 2, Mobility: 3, DamageType: "magic", Ranged: true}
	got := ratingAdvice(ES, ahri)
	if len(got) == 0 {
		t.Fatal("esperaba tips para un caso extremo")
	}
	if !strings.Contains(got[0], "mágico") {
		t.Errorf("el tipo de daño tiene que ir primero, fue %q", got[0])
	}
	if len(got) > 3 {
		t.Errorf("son %d líneas de un solo enemigo: nadie lee eso en champ select", len(got))
	}
	t.Logf("Ahri: %q", got)

	// Un tanque: aguanta, no es que pegue.
	malphite := lcu.Ratings{Damage: 2, Durability: 3, CrowdControl: 3, Mobility: 1, DamageType: "magic"}
	got = ratingAdvice(ES, malphite)
	t.Logf("tanque: %q", got)
	if !contiene(got, message(ES, msgTanky)) {
		t.Error("de un campeón que aguanta 3 y pega 2 hay que decir que aguanta")
	}
	if contiene(got, message(ES, msgGlassCannon)) {
		t.Error("un tanque no es frágil")
	}
}

// El tip que más rinde para alguien que está empezando, y el único de
// composición que no necesita IA.
func TestTeamDamageAdvice(t *testing.T) {
	magos := []lcu.Slot{
		{Ratings: lcu.Ratings{Damage: 3, DamageType: "magic"}},
		{Ratings: lcu.Ratings{Damage: 2, DamageType: "magic"}},
		{Ratings: lcu.Ratings{Damage: 2, DamageType: "magic"}},
		{Ratings: lcu.Ratings{Damage: 1, DamageType: "magic"}},
		{Ratings: lcu.Ratings{Damage: 2, DamageType: "physical"}},
	}
	if got := teamDamageAdvice(ES, magos); got != message(ES, msgTeamMagic) {
		t.Errorf("4 de 5 mágicos tiene que avisarlo, dijo %q", got)
	}

	// Mitad y mitad: no hay nada que afirmar.
	mixto := []lcu.Slot{
		{Ratings: lcu.Ratings{DamageType: "magic"}},
		{Ratings: lcu.Ratings{DamageType: "magic"}},
		{Ratings: lcu.Ratings{DamageType: "physical"}},
		{Ratings: lcu.Ratings{DamageType: "physical"}},
		{Ratings: lcu.Ratings{DamageType: "mixed"}},
	}
	if got := teamDamageAdvice(ES, mixto); got != "" {
		t.Errorf("con el daño repartido no hay que decir nada, dijo %q", got)
	}

	// Con medio equipo sin elegir todavía no se afirma: en champ select los
	// picks van llegando, y un aviso que después se contradice es peor que
	// ninguno.
	temprano := []lcu.Slot{
		{Ratings: lcu.Ratings{DamageType: "magic"}},
		{Ratings: lcu.Ratings{DamageType: "magic"}},
		{},
		{},
		{},
	}
	if got := teamDamageAdvice(ES, temprano); got != "" {
		t.Errorf("con 2 de 5 elegidos no se puede afirmar, dijo %q", got)
	}
}

// El caso completo: un rival sin ficha pero con los números de Riot tiene que
// dar algo mejor que el tip de clase.
func TestLosNumerosDeRiotLeGananAlTipDeClase(t *testing.T) {
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			{ChampionID: 103, ChampionAlias: "Ahri", ChampionName: "Ahri",
				ChampionRoles: []string{"mage", "assassin"}, Position: lcu.PosMid, LockedIn: true,
				Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "magic", Ranged: true}},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("no dijo nada de un campeón del que Riot nos dio los números")
	}
	for _, a := range advice {
		if a.Text == classTips[ES]["assassin"] || a.Text == classTips[ES]["mage"] {
			t.Error("salió el tip genérico de clase habiendo números concretos")
		}
	}
	t.Logf("Ahri con los números de Riot:")
	for _, a := range advice {
		t.Logf("  [%s] %s: %s", a.Label, a.Enemy, a.Text)
	}
}

func contiene(all []string, want string) bool {
	for _, s := range all {
		if s == want {
			return true
		}
	}
	return false
}
