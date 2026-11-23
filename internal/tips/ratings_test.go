package tips

import (
	"strings"
	"testing"

	"github.com/aguss-v/loltips/internal/lcu"
)

func TestRatingAdviceSoloAfirmaEnLosExtremos(t *testing.T) {
	// Todo en 2: no se puede afirmar nada y no hay que decir nada.
	tibio := lcu.Ratings{Damage: 2, Durability: 2, CrowdControl: 2, Mobility: 2}
	if got := ratingAdvice(ES, tibio); len(got) != 0 {
		t.Errorf("con todo en 2 no hay nada cierto que decir, dijo %q", got)
	}

	// Sin datos tampoco.
	if got := ratingAdvice(ES, lcu.Ratings{}); got != nil {
		t.Errorf("sin ratings esperaba nil, fue %q", got)
	}

	// Un mago de ráfaga: daño mágico, frágil y escurridizo.
	ahri := lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 2, Mobility: 3, DamageType: "magic"}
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
				Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "magic"}},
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

// El mismo texto no puede salir dos veces. Las capas genericas hablan de
// propiedades y no de campeones, asi que dos enemigos parecidos generan la
// misma frase: en pantalla se lee como que el programa esta roto, y la IA
// fusiona las dos lineas iguales y devuelve una de menos.
func TestNoRepiteElMismoTexto(t *testing.T) {
	fisico := lcu.Ratings{Damage: 3, Durability: 1, DamageType: "physical"}
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			// Los dos de bot, sin ficha, con el mismo tipo de daño.
			{ChampionID: 202, ChampionAlias: "Jhin", ChampionName: "Jhin",
				Position: lcu.PosBot, LockedIn: true, Ratings: fisico},
			{ChampionID: 555, ChampionAlias: "Pyke2", ChampionName: "Otro",
				Position: lcu.PosSupport, LockedIn: true, Ratings: fisico},
		},
	}
	view.You = &view.Allies[0]

	visto := map[string]bool{}
	for _, a := range Advise(view, ES) {
		if visto[a.Text] {
			t.Errorf("texto repetido: %q", a.Text)
		}
		visto[a.Text] = true
	}
}

// Donde no hay roles (ARAM, blind, personalizadas) todos los enemigos caen en
// la misma relacion. El reparto tiene que seguir dandole voz a cada uno en vez
// de dejar que los dos primeros se coman las seis lineas.
func TestSinRolesHablanTodosLosEnemigos(t *testing.T) {
	enemigos := []lcu.Slot{
		{ChampionID: 103, ChampionAlias: "Ahri", ChampionName: "Ahri",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "magic"}},
		{ChampionID: 1, ChampionAlias: "Annie", ChampionName: "Annie",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 3, DamageType: "magic"}},
		{ChampionID: 54, ChampionAlias: "Malphite", ChampionName: "Malphite",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 1, Durability: 3, CrowdControl: 3, Mobility: 1, DamageType: "magic"}},
		{ChampionID: 56, ChampionAlias: "Nocturne", ChampionName: "Nocturne",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 2, Mobility: 3, DamageType: "physical"}},
		{ChampionID: 64, ChampionAlias: "LeeSin2", ChampionName: "Otro",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 2, Durability: 2, Mobility: 3, DamageType: "physical"}},
	}
	// Sin rol propio: es el caso de ARAM y blind.
	view := &lcu.ChampSelectView{Enemies: enemigos}

	advice := Advise(view, ES)
	for i, a := range advice {
		t.Logf("%d. [%s] %s: %s", i+1, a.Label, a.Enemy, a.Text)
	}

	// La propiedad exacta del reparto: **nadie habla dos veces hasta que todos
	// hablaron una**. Contar cuantos enemigos aparecen no alcanza como
	// verificacion: con la version vieja daban cuatro igual, de casualidad,
	// porque dos de estos campeones tienen ficha y aportan una sola linea.
	hablo := map[string]bool{}
	for i, a := range advice {
		if a.Enemy == "" {
			continue // el tip de composicion no es de nadie
		}
		if !hablo[a.Enemy] {
			hablo[a.Enemy] = true
			continue
		}
		for _, siguiente := range advice[i+1:] {
			if siguiente.Enemy != "" && !hablo[siguiente.Enemy] {
				t.Errorf("%s habla por segunda vez en la linea %d y %s todavia no habia hablado",
					a.Enemy, i+1, siguiente.Enemy)
			}
		}
		break
	}
}

func TestTeamPenetrationAdvice(t *testing.T) {
	tanques := []lcu.Slot{
		{Ratings: lcu.Ratings{Damage: 1, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 2, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 2, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 3, Durability: 1}},
		{Ratings: lcu.Ratings{Damage: 3, Durability: 2}},
	}

	// Cual de las dos penetraciones depende de con que pega QUIEN LEE, no de
	// ellos: decirle "de armadura" a un mago es mandarlo a comprar lo que no
	// le sirve.
	fisico := lcu.Ratings{Damage: 3, Durability: 1, DamageType: "physical"}
	if got := teamPenetrationAdvice(ES, fisico, tanques); got != message(ES, msgTeamPenArmor) {
		t.Errorf("pegando físico contra 3 tanques va penetración de armadura, dijo %q", got)
	}

	magico := lcu.Ratings{Damage: 3, Durability: 1, DamageType: "magic"}
	if got := teamPenetrationAdvice(ES, magico, tanques); got != message(ES, msgTeamPenMagic) {
		t.Errorf("pegando mágico va penetración mágica, dijo %q", got)
	}

	// Sin saber tu tipo de daño el consejo sigue siendo cierto, pero generico.
	if got := teamPenetrationAdvice(ES, lcu.Ratings{}, tanques); got != message(ES, msgTeamPenAny) {
		t.Errorf("sin saber tu daño va la forma genérica, dijo %q", got)
	}

	// Dos tanques son un problema de esos dos, no de la composicion.
	blandos := []lcu.Slot{
		{Ratings: lcu.Ratings{Damage: 1, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 2, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 3, Durability: 1}},
		{Ratings: lcu.Ratings{Damage: 3, Durability: 1}},
		{Ratings: lcu.Ratings{Damage: 3, Durability: 2}},
	}
	if got := teamPenetrationAdvice(ES, fisico, blandos); got != "" {
		t.Errorf("con 2 de 5 resistentes no hay que decir nada, dijo %q", got)
	}

	// Con medio equipo sin elegir no se afirma, igual que el de tipo de daño.
	temprano := []lcu.Slot{
		{Ratings: lcu.Ratings{Damage: 1, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 2, Durability: 3}},
		{Ratings: lcu.Ratings{Damage: 2, Durability: 3}},
		{},
		{},
	}
	if got := teamPenetrationAdvice(ES, fisico, temprano); got != "" {
		t.Errorf("con 3 de 5 elegidos todavía no se puede afirmar, dijo %q", got)
	}
}
