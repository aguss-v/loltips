package tips

import (
	"strings"
	"testing"

	"github.com/aguss-v/loltips/internal/lcu"
)

func TestClassAdvice(t *testing.T) {
	// Galio es ("tank","mage"): gana tanque, porque lo que cambia lo que tenes
	// que hacer es que aguanta e inicia, no de que tipo es su daño.
	if got := classAdvice(ES, []string{"tank", "mage"}); got != classTips[ES]["tank"] {
		t.Errorf("con dos clases gano la equivocada: %q", got)
	}
	// El orden en que las manda Riot no decide.
	if got := classAdvice(ES, []string{"mage", "tank"}); got != classTips[ES]["tank"] {
		t.Errorf("el orden de la lista no tiene que mandar: %q", got)
	}
	if got := classAdvice(EN, []string{"ASSASSIN"}); got != classTips[EN]["assassin"] {
		t.Errorf("tiene que ser insensible a mayusculas: %q", got)
	}
	// Sin clase conocida no inventamos nada.
	for _, roles := range [][]string{nil, {}, {""}, {"dragon"}} {
		if got := classAdvice(ES, roles); got != "" {
			t.Errorf("classAdvice(%v) = %q, esperaba vacio", roles, got)
		}
	}
}

func TestLasDosTablasDeClasesEstanCompletas(t *testing.T) {
	for _, class := range classOrder {
		for _, lang := range Langs {
			text, ok := classTips[lang][class]
			if !ok || strings.TrimSpace(text) == "" {
				t.Errorf("falta el tip de %q en %q", class, lang)
			}
		}
	}
	for lang, catalog := range classTips {
		if len(catalog) != len(classOrder) {
			t.Errorf("%q tiene %d clases y classOrder tiene %d: alguna no se va a usar nunca",
				lang, len(catalog), len(classOrder))
		}
	}
}

// El caso que motivó todo esto: un equipo enemigo entero de campeones sin
// ficha. Antes la pantalla quedaba vacía, que se lee como "esto no anda".
func TestSinFichasIgualDiceAlgo(t *testing.T) {
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			// Ninguno tiene ficha ni atributos, y ninguno trae rol de la LCU.
			{ChampionID: 103, ChampionAlias: "Ahri", ChampionName: "Ahri",
				ChampionRoles: []string{"mage", "assassin"}, LockedIn: true},
			{ChampionID: 202, ChampionAlias: "Jhin", ChampionName: "Jhin",
				ChampionRoles: []string{"marksman"}, LockedIn: true},
			{ChampionID: 56, ChampionAlias: "Nocturne", ChampionName: "Nocturne",
				ChampionRoles: []string{"assassin", "fighter"}, LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("sin fichas no mostro nada: es justo el caso que el fallback tiene que cubrir")
	}
	for _, a := range advice {
		if strings.TrimSpace(a.Text) == "" {
			t.Errorf("tip vacio para %s", a.Enemy)
		}
		if a.Label == "" {
			t.Errorf("tip sin etiqueta para %s", a.Enemy)
		}
	}
	// Ahri y Nocturne son los dos asesinos: la misma frase dos veces no
	// informa nada y parece un error.
	visto := map[string]bool{}
	for _, a := range advice {
		if visto[a.Text] {
			t.Errorf("texto repetido en pantalla: %q", a.Text)
		}
		visto[a.Text] = true
	}

	t.Logf("%d tips genericos:", len(advice))
	for _, a := range advice {
		t.Logf("  [%s] %s: %s", a.Label, a.Enemy, a.Text)
	}
}

// Lo especifico le gana a lo generico, pero **dentro de la misma vuelta**: la
// primera linea de un enemigo que no pudimos ubicar vale mas que la segunda de
// uno que si. Cada rival dice algo antes de que alguno repita.
func TestLoEspecificoVaPrimeroEnCadaVuelta(t *testing.T) {
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			{ChampionID: 103, ChampionAlias: "Ahri", ChampionName: "Ahri",
				ChampionRoles: []string{"mage"}, LockedIn: true},
			{ChampionID: 53, ChampionAlias: "Blitzcrank", ChampionName: "Blitzcrank",
				ChampionRoles: []string{"tank"}, Position: lcu.PosSupport, LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) < 2 {
		t.Fatalf("esperaba tips de los dos, hubo %d", len(advice))
	}
	if advice[0].Enemy != "Blitzcrank" {
		t.Errorf("primero tendria que ir el que tiene ficha, fue %q", advice[0].Enemy)
	}
	// Y segundo Ahri, no el segundo tip de Blitzcrank: con el espacio que hay,
	// que un rival quede sin decir nada es peor que decir dos cosas de otro.
	if advice[1].Enemy != "Ahri" || advice[1].Relation != RelNone {
		t.Errorf("segundo tendria que ir el generico de Ahri, fue %+v", advice[1])
	}
}

// El caso que se vio en una partida real: cinco rivales y seis lineas, pero
// uno con ficha se llevaba dos antes de que otros tuvieran una, y la ultima
// composicion quedaba sin aparecer.
func TestConCincoRivalesHablanLosCinco(t *testing.T) {
	enemigos := []lcu.Slot{
		// Con ficha y ubicado: es el que antes se comia dos lineas.
		{ChampionID: 54, ChampionAlias: "Malphite", ChampionName: "Malphite",
			Position: lcu.PosTop, LockedIn: true,
			Ratings: lcu.Ratings{Damage: 1, Durability: 3, CrowdControl: 3, Mobility: 1, DamageType: "magic"}},
		{ChampionID: 58, ChampionAlias: "Renekton", ChampionName: "Renekton",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 2, DamageType: "physical"}},
		{ChampionID: 35, ChampionAlias: "Shaco", ChampionName: "Shaco",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "physical"}},
		{ChampionID: 245, ChampionAlias: "Ekko", ChampionName: "Ekko",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "magic"}},
		{ChampionID: 99, ChampionAlias: "Lux", ChampionName: "Lux",
			LockedIn: true, Ratings: lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 3, DamageType: "magic"}},
	}
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 67, ChampionAlias: "Vayne", ChampionName: "Vayne",
				Position: lcu.PosTop, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: enemigos,
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	hablaron := map[string]bool{}
	for _, a := range advice {
		if a.Enemy != "" {
			hablaron[a.Enemy] = true
		}
	}
	for _, e := range enemigos {
		if !hablaron[e.ChampionName] {
			t.Errorf("%s quedo sin ningun tip", e.ChampionName)
		}
	}
	for i, a := range advice {
		t.Logf("%d. [%s] %s: %s", i+1, a.Label, a.Enemy, a.Text)
	}
}

// Una ficha escrita a mano vale aunque no sepamos en que carril juega el
// enemigo. Faltaba: a los que no se podian ubicar solo se les consultaban las
// capas genericas, asi que los consejos mas especificos no se veian nunca.
func TestLaFichaValeAunqueNoSepamosElCarril(t *testing.T) {
	view := &lcu.ChampSelectView{
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{ChampionID: 67, ChampionAlias: "Vayne", ChampionName: "Vayne",
				Position: lcu.PosTop, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			// Shaco tiene fichas sin relacion fijada, y aca no hay forma de
			// ubicarlo: la LCU no da el rol enemigo.
			{ChampionID: 35, ChampionAlias: "Shaco", ChampionName: "Shaco", LockedIn: true,
				Ratings: lcu.Ratings{Damage: 3, Durability: 1, Mobility: 3, DamageType: "physical"}},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("no dijo nada de un campeon que tiene ficha")
	}
	fichas := threatsFor(ES, "Shaco", RelNone)
	if len(fichas) == 0 {
		t.Fatal("este test necesita que Shaco tenga fichas sin relacion fijada")
	}
	if advice[0].Text != fichas[0] {
		t.Errorf("primero tendria que ir la ficha escrita a mano.\n  fue:      %q\n  esperaba: %q",
			advice[0].Text, fichas[0])
	}
}
