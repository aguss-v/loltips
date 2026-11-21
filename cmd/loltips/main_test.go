package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/aguss-v/loltips/internal/lcu"
	"github.com/aguss-v/loltips/internal/tips"
)

// vistaDePrueba arma una champ select completa: sos Jinx en bot, con un
// Blitzcrank de support enemigo (el que importa), Caitlyn de rival directo y
// Lee Sin en la jungla.
func vistaDePrueba() *lcu.ChampSelectView {
	view := &lcu.ChampSelectView{
		TimerPhase:    "BAN_PICK",
		TimeLeft:      24 * time.Second,
		Mode:          lcu.Mode{Label: "Ranked Solo/Duo (Summoner's Rift)"},
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{CellID: 0, ChampionID: 122, ChampionAlias: "Darius", ChampionName: "Darius", Position: lcu.PosTop, LockedIn: true},
			{CellID: 1, ChampionID: 32, ChampionAlias: "Amumu", ChampionName: "Amumu", Position: lcu.PosJungle, LockedIn: true},
			{CellID: 2, ChampionID: 238, ChampionAlias: "Zed", ChampionName: "Zed", Position: lcu.PosMid, LockedIn: true},
			{CellID: 3, ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx", Position: lcu.PosBot, LockedIn: false, IsLocalPlayer: true},
			{CellID: 4, ChampionID: 412, ChampionAlias: "Thresh", ChampionName: "Thresh", Position: lcu.PosSupport, LockedIn: true},
		},
		Enemies: []lcu.Slot{
			{CellID: 5, ChampionID: 86, ChampionAlias: "Garen", ChampionName: "Garen", LockedIn: true},
			{CellID: 6, ChampionID: 64, ChampionAlias: "LeeSin", ChampionName: "Lee Sin", LockedIn: true},
			{CellID: 7, ChampionID: 45, ChampionAlias: "Veigar", ChampionName: "Veigar", LockedIn: true},
			{CellID: 8, ChampionID: 51, ChampionAlias: "Caitlyn", ChampionName: "Caitlyn", LockedIn: true},
			{CellID: 9, ChampionID: 53, ChampionAlias: "Blitzcrank", ChampionName: "Blitzcrank", LockedIn: false},
		},
	}
	view.You = &view.Allies[3]
	return view
}

func TestPrintViewMuestraLosTips(t *testing.T) {
	var buf bytes.Buffer
	printView(&buf, vistaDePrueba(), tips.ES)
	salida := buf.String()

	// Dejamos la salida en el log para poder mirarla con `go test -v`: es lo
	// único que el usuario ve hoy.
	t.Log("\n" + salida)

	for _, esperado := range []string{
		"CHAMP SELECT",
		"Blitzcrank", // el support enemigo tiene que aparecer en los tips
		"[duo]",      // y con su relación, no como un rival de carril
		"Lee Sin",
		"[jungla]",
		"Vos: Jinx (hover) en BOT",
	} {
		if !strings.Contains(salida, esperado) {
			t.Errorf("la salida no contiene %q", esperado)
		}
	}
}

// La consola de Windows no siempre está en UTF-8, así que todo lo que sale por
// ahí tiene que ser ASCII aunque los datos estén en castellano con acentos.
func TestPrintViewNoImprimeNadaFueraDeASCII(t *testing.T) {
	var buf bytes.Buffer

	view := vistaDePrueba()
	// Nombres y modo con acentos y eñes, como los manda un cliente en español.
	view.Mode.Label = "Clasificatoria Solo/Dúo (Grieta del Invocador)"
	view.Enemies[0].ChampionName = "Nunu y Willump"
	printView(&buf, view, tips.ES)

	for i, r := range buf.String() {
		if r > unicode.MaxASCII {
			t.Fatalf("carácter no ASCII en la posición %d: %q", i, r)
		}
	}
}

func TestAsciiFold(t *testing.T) {
	cases := map[string]string{
		"daño":              "dano",
		"Cuidá dónde pisás": "Cuida donde pisas",
		"engañarte":         "enganarte",
		"Jinx":              "Jinx",
		"":                  "",
	}
	for in, want := range cases {
		if got := asciiFold(in); got != want {
			t.Errorf("asciiFold(%q) = %q, esperaba %q", in, got, want)
		}
	}
}

// El caso que pidió el usuario: Vayne contra Morgana. Casi todos estos tips no
// están escritos a mano, salen de comparar atributos.
func TestPrintViewConTipsDerivados(t *testing.T) {
	view := &lcu.ChampSelectView{
		TimerPhase:    "BAN_PICK",
		TimeLeft:      18 * time.Second,
		Mode:          lcu.Mode{Label: "Ranked Solo/Duo (Summoner's Rift)"},
		RolesAssigned: true,
		Allies: []lcu.Slot{
			{CellID: 3, ChampionID: 67, ChampionAlias: "Vayne", ChampionName: "Vayne",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			{CellID: 5, ChampionID: 25, ChampionAlias: "Morgana", ChampionName: "Morgana", LockedIn: true},
			{CellID: 6, ChampionID: 51, ChampionAlias: "Caitlyn", ChampionName: "Caitlyn", LockedIn: true},
			{CellID: 7, ChampionID: 64, ChampionAlias: "LeeSin", ChampionName: "Lee Sin", LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	var buf bytes.Buffer
	printView(&buf, view, tips.ES)
	t.Log("\n" + buf.String())

	salida := buf.String()
	// La relación con Morgana es una conjetura y tiene que decirlo.
	if !strings.Contains(salida, "duo?") {
		t.Error("falta el '?' que marca que el rol de Morgana es una conjetura")
	}
	if !strings.Contains(salida, "inmovilizacion") {
		t.Error("falta el tip derivado de su CC")
	}
}

// Los tips tienen que sobrevivir al final de la champ select: la pantalla de
// carga es justamente cuando hay tiempo de leerlos.
func TestGameRunning(t *testing.T) {
	siguenValiendo := []lcu.GameflowPhase{
		lcu.PhaseGameStart,
		lcu.PhaseInProgress,
		lcu.PhaseReconnect,
		lcu.PhaseWaitingForStats,
		lcu.PhasePreEndOfGame,
	}
	for _, phase := range siguenValiendo {
		if !gameRunning(phase) {
			t.Errorf("en %q los tips de la partida todavía sirven", phase)
		}
	}

	yaNoValen := []lcu.GameflowPhase{
		lcu.PhaseNone,
		lcu.PhaseLobby,
		lcu.PhaseMatchmaking,
		lcu.PhaseReadyCheck,
		lcu.PhaseChampSelect, // empieza otra selección: los anteriores se van
		lcu.PhaseEndOfGame,
	}
	for _, phase := range yaNoValen {
		if gameRunning(phase) {
			t.Errorf("en %q los tips de la partida anterior ya no sirven", phase)
		}
	}
}
