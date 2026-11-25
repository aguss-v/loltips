package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/aguss-v/loltips/internal/lcu"
	"github.com/aguss-v/loltips/internal/llm"
	"github.com/aguss-v/loltips/internal/tips"
	"github.com/aguss-v/loltips/internal/ui"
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

// enEspaniol pone la interfaz en castellano para el test que sigue.
//
// Hace falta porque los textos de la tabla salen de ui.T, que lee un idioma
// global, y no del parametro lang de printView: ese parametro es el de los
// tips. En produccion no pueden separarse —main llama a ui.SetLang con el
// mismo valor que le pasa a printView— pero un test arranca sin nada puesto.
func enEspaniol(t *testing.T) {
	t.Helper()
	ui.SetLang("es")
	t.Cleanup(func() { ui.SetLang("en") })
}

func TestPrintViewMuestraLosTips(t *testing.T) {
	enEspaniol(t)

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
	enEspaniol(t) // el idioma con acentos es el que puede romper esto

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

// La tabla y los tips tienen que salir en el mismo idioma: una pantalla mitad
// en ingles y mitad en castellano es peor que una sin traducir.
func TestPrintViewSaleEnIngles(t *testing.T) {
	ui.SetLang("en")

	var buf bytes.Buffer
	printView(&buf, vistaDePrueba(), tips.EN)
	salida := buf.String()
	t.Log("\n" + salida)

	for _, esperado := range []string{
		"ROLE", "YOUR TEAM", "<- YOU", // la tabla
		"You: Jinx (hover) in BOT",
		"[duo] ", "[jungle] ", // las etiquetas de los tips
		"24s left",              // el timer
		"Note: the LCU doesn't", // los avisos del final
	} {
		if !strings.Contains(salida, esperado) {
			t.Errorf("la salida en ingles no contiene %q", esperado)
		}
	}
	for _, sobra := range []string{"Vos:", "EQUIPO", "quedan", "Nota:", "[carril", "[jungla"} {
		if strings.Contains(salida, sobra) {
			t.Errorf("quedo texto en castellano: %q", sobra)
		}
	}
}

// El título de la ventana sale de acá, y en Practice Tool, ARAM y
// personalizadas no hay roles: "Vayne en ?" parece un error, no un dato.
func TestWindowTitleForSinRol(t *testing.T) {
	enEspaniol(t)

	sinRol := &lcu.ChampSelectView{
		Mode: lcu.Mode{Label: "Practice Tool"},
		Allies: []lcu.Slot{
			{ChampionID: 67, ChampionAlias: "Vayne", ChampionName: "Vayne",
				Position: lcu.PosUnknown, LockedIn: true, IsLocalPlayer: true},
		},
	}
	sinRol.You = &sinRol.Allies[0]
	if got, want := windowTitleFor(sinRol), "Vayne - Practice Tool"; got != want {
		t.Errorf("sin rol: got %q, esperaba %q", got, want)
	}

	conRol := vistaDePrueba()
	if got := windowTitleFor(conRol); !strings.Contains(got, "en BOT") {
		t.Errorf("con rol: %q tendría que incluir el carril", got)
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

// El caso que pidió el usuario: Vayne contra Morgana, con el rol de ella sin
// confirmar.
//
// Cuando se escribió, Morgana no tenía ficha y los tips salían de comparar
// atributos; de ahí el nombre. Hoy tiene tres escritas a mano y le ganan al
// presupuesto, que es la prioridad de diseño: la ficha primero, lo derivado
// para rellenar. La capa derivada tiene su propio test en
// internal/tips/tips_test.go, así que acá lo que importa es el '?'.
func TestPrintViewConRolConjeturado(t *testing.T) {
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
	enEspaniol(t)

	var buf bytes.Buffer
	printView(&buf, view, tips.ES)
	t.Log("\n" + buf.String())

	salida := buf.String()
	// La relación con Morgana es una conjetura y tiene que decirlo.
	if !strings.Contains(salida, "duo?") {
		t.Error("falta el '?' que marca que el rol de Morgana es una conjetura")
	}
	// Su ficha tiene que estar, y con el orden de la regla 7: lo que te mata
	// primero. En Morgana eso es la definitiva, no el escudo.
	if !strings.Contains(salida, "encadena") {
		t.Error("falta el primer tip de la ficha de Morgana")
	}
	if i, j := strings.Index(salida, "encadena"), strings.Index(salida, "escudo bloquea"); i < 0 || j < 0 || i > j {
		t.Error("la definitiva de Morgana tiene que ir antes que su escudo")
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

// Los botones de carril salen solo donde el cliente no asigna roles. En ranked
// y draft preguntar lo que ya se sabe es ruido.
func TestLosBotonesDeRolSalenSoloSiHacenFalta(t *testing.T) {
	enEspaniol(t)
	elegido := &rolePick{}
	render := func(*lcu.ChampSelectView) {}

	conRoles := vistaDePrueba() // ranked: RolesAssigned true
	if view := tipsViewFor(conRoles, nil, elegido, render, nil); len(view.Roles) != 0 {
		t.Errorf("en draft no hay nada que preguntar, ofrecio %v", view.Roles)
	}

	sinRoles := vistaDePrueba()
	sinRoles.RolesAssigned = false
	view := tipsViewFor(sinRoles, nil, elegido, render, nil)
	if len(view.Roles) != 5 {
		t.Fatalf("esperaba los 5 carriles, fueron %v", view.Roles)
	}
	if view.Selected != -1 {
		t.Errorf("sin elegir todavia, Selected tendria que ser -1, fue %d", view.Selected)
	}

	// Al apretar JGL, el que vuelve a dibujar tiene que verlo marcado.
	view.OnRole(1)
	if got := elegido.get(); got != lcu.PosJungle {
		t.Errorf("guardo %q y esperaba la jungla", got)
	}
	if view := tipsViewFor(sinRoles, nil, elegido, render, nil); view.Selected != 1 {
		t.Errorf("el boton apretado tiene que quedar marcado, Selected fue %d", view.Selected)
	}
}

// Lo que dice la LCU es un dato; lo que elige el usuario, una suplencia. El
// dato gana siempre.
func TestElRolDelClienteLeGanaAlElegido(t *testing.T) {
	elegido := &rolePick{}
	elegido.set(lcu.PosTop)

	conRol := vistaDePrueba() // sos Jinx en BOT, segun la LCU
	elegido.aplicar(conRol)
	if conRol.You.Position != lcu.PosBot {
		t.Errorf("piso el rol que dio el cliente: quedo %q", conRol.You.Position)
	}

	sinRol := vistaDePrueba()
	sinRol.You.Position = lcu.PosUnknown
	elegido.aplicar(sinRol)
	if sinRol.You.Position != lcu.PosTop {
		t.Errorf("sin rol del cliente tendria que valer el elegido, quedo %q", sinRol.You.Position)
	}
}

// La miniatura tiene que aparecer tambien mientras el enemigo esta en hover,
// que es casi toda la champ select: ahi es cuando mas se miran las caras.
func TestLaMiniaturaLlegaAunqueEsteEnHover(t *testing.T) {
	v := vistaDePrueba()
	// Blitzcrank es el ultimo enemigo y esta en hover (LockedIn false).
	blitz := &v.Enemies[4]
	blitz.Icon = []byte("png-falso")
	if blitz.Display() == blitz.ChampionName {
		t.Fatalf("este test asume que %q esta en hover", blitz.ChampionName)
	}

	advice := tips.Advise(v, tips.ES)
	entries := entriesFrom(v, advice)

	for _, e := range entries {
		if e.Enemy == blitz.ChampionName {
			if len(e.Icon) == 0 {
				t.Error("el tip de un campeon en hover quedo sin miniatura")
			}
			if e.ChampionID != blitz.ChampionID {
				t.Errorf("id de la miniatura: %d, esperaba %d", e.ChampionID, blitz.ChampionID)
			}
			return
		}
	}
	t.Fatalf("no hubo ningun tip de %s", blitz.ChampionName)
}

// Probandolo en una partida real salieron NUEVE llamadas a la IA en una sola
// champ select: cada pick nuevo mandaba a reescribir todo otra vez. Y el texto
// de un tip cambiaba de redaccion sola entre actualizacion y actualizacion,
// delante de alguien que lo estaba leyendo.
func TestNoVuelveAPedirLoYaReescrito(t *testing.T) {
	u := &tipUpgrader{parent: context.Background(), client: rewriterQueNuncaDeberiaCorrer{}}

	req := llm.Request{
		Lang: "es", MyChamp: "Vayne", MyRole: "TOP",
		Facts: []llm.Fact{
			{Label: "carril", Enemy: "Malphite", Text: "esquiva su aturdimiento"},
			{Label: "rival", Enemy: "Renekton", Text: "su daño es fisico"},
		},
	}
	// Como si una llamada anterior ya los hubiera reescrito.
	u.hecho = map[string]string{
		clave(req, req.Facts[0]): "Esquivá el aturdimiento de Malphite.",
		clave(req, req.Facts[1]): "Contra Renekton, comprá armadura.",
	}

	u.schedule(req, func([]string) { t.Error("no tenia que aplicar nada") })
	if u.timer != nil {
		t.Error("programo una llamada aunque ya estaba todo reescrito")
	}

	// Y lo guardado se aplica antes de mostrar, sin pedir nada.
	advice := []tips.Advice{{Enemy: "Malphite", Text: "esquiva su aturdimiento"},
		{Enemy: "Renekton", Text: "su daño es fisico"}}
	got := u.conLoYaReescrito(req, advice)
	if got[0].Text != "Esquivá el aturdimiento de Malphite." {
		t.Errorf("no aplico la version guardada: %q", got[0].Text)
	}
	if advice[0].Text == got[0].Text {
		t.Error("modifico el original en vez de devolver una copia")
	}
}

type rewriterQueNuncaDeberiaCorrer struct{}

func (rewriterQueNuncaDeberiaCorrer) Name() string { return "no-deberia-correr" }
func (rewriterQueNuncaDeberiaCorrer) Rewrite(context.Context, llm.Request) ([]string, error) {
	panic("se llamo a la IA cuando no hacia falta")
}

func (rewriterQueNuncaDeberiaCorrer) Analyze(context.Context, llm.AnalysisRequest) ([]string, error) {
	panic("se pidio la lectura cuando no hacia falta")
}

// La IA se pide con la composicion completa, no con los picks a medio llegar.
func TestComposicionCompleta(t *testing.T) {
	completa := vistaDePrueba()
	if !tips.CompositionComplete(completa) {
		t.Error("con los cinco enemigos elegidos tendria que estar completa")
	}

	aMedias := vistaDePrueba()
	aMedias.Enemies[2].ChampionID = 0
	if tips.CompositionComplete(aMedias) {
		t.Error("con un enemigo sin elegir no esta completa")
	}

	if tips.CompositionComplete(&lcu.ChampSelectView{}) {
		t.Error("sin enemigos no hay composicion que analizar")
	}
}

// La huella de la composicion NO puede moverse cuando alguien bloquea su pick
// ni cuando cambia la fase: cada cambio de huella es otra llamada al modelo, y
// la lectura desaparece de pantalla hasta que la nueva vuelve. Con los diez
// campeones ya elegidos, nada de eso cambia como se juega la partida.
func TestHuellaComposicionIgnoraLockInYFase(t *testing.T) {
	base := huellaComposicion(vistaDePrueba())

	bloqueada := vistaDePrueba()
	for i := range bloqueada.Enemies {
		bloqueada.Enemies[i].LockedIn = true
	}
	bloqueada.TimerPhase = "FINALIZATION"
	bloqueada.TimeLeft = 0
	if got := huellaComposicion(bloqueada); got != base {
		t.Errorf("bloquear los picks y cambiar de fase movio la huella:\n%q\n%q", base, got)
	}

	// Pero un campeon distinto si: es otra partida para la IA.
	otro := vistaDePrueba()
	otro.Enemies[0].ChampionID = 266
	if huellaComposicion(otro) == base {
		t.Error("cambiar un campeon enemigo tendria que mover la huella")
	}

	// Y un carril distinto tambien: la lectura habla de los roles.
	movido := vistaDePrueba()
	movido.Enemies[0].Position = lcu.PosMid
	if huellaComposicion(movido) == base {
		t.Error("cambiar un carril tendria que mover la huella")
	}
}
