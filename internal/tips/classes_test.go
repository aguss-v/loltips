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

// Lo generico nunca le puede ganar a lo especifico: si hay ficha, la ficha va
// primero y el relleno solo ocupa lo que sobra.
func TestLoGenericoVaAlFinal(t *testing.T) {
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
	if last := advice[len(advice)-1]; last.Enemy != "Ahri" || last.Relation != RelNone {
		t.Errorf("el generico tendria que ir ultimo y sin relacion, fue %+v", last)
	}
}
