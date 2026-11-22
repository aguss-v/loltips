package tips

import (
	"runtime"
	"strings"
	"testing"
	"unicode"

	"github.com/aguss-v/loltips/internal/lcu"
)

func TestRelationFor(t *testing.T) {
	cases := []struct {
		name         string
		mine, theirs lcu.Position
		want         Relation
	}{
		{"mismo carril", lcu.PosTop, lcu.PosTop, RelLane},
		{"el jungla enemigo es jungla, no carril", lcu.PosJungle, lcu.PosJungle, RelJungle},
		{"jungla enemigo visto desde top", lcu.PosTop, lcu.PosJungle, RelJungle},
		{"el support enemigo es el duo del ADC", lcu.PosBot, lcu.PosSupport, RelPartner},
		{"el ADC enemigo es el duo del support", lcu.PosSupport, lcu.PosBot, RelPartner},
		{"ADC contra ADC es carril", lcu.PosBot, lcu.PosBot, RelLane},
		{"mid que puede rotar a top", lcu.PosTop, lcu.PosMid, RelRoamer},
		{"un carril enemigo visto desde la jungla", lcu.PosJungle, lcu.PosTop, RelLaner},
		{"el ADC enemigo no le importa al top", lcu.PosTop, lcu.PosBot, RelNone},
		{"sin mi rol no hay relacion", lcu.PosUnknown, lcu.PosSupport, RelNone},
		{"sin el rol del enemigo no hay relacion", lcu.PosBot, lcu.PosUnknown, RelNone},
	}

	for _, tc := range cases {
		if got := relationFor(tc.mine, tc.theirs); got != tc.want {
			t.Errorf("%s: relationFor(%q, %q) = %q, esperaba %q", tc.name, tc.mine, tc.theirs, got, tc.want)
		}
	}
}

// La fila que motivó todo el modelo: para el ADC, el support enemigo va antes
// que el ADC rival.
func TestElSupportEnemigoVaPrimeroParaElADC(t *testing.T) {
	order := relevance(lcu.PosBot)
	if len(order) == 0 || order[0] != RelPartner {
		t.Fatalf("relevance(bottom) = %v, esperaba que arranque con %q", order, RelPartner)
	}

	// Y para el support es al revés: su rival de carril es el otro support.
	if order := relevance(lcu.PosSupport); order[0] != RelLane {
		t.Errorf("relevance(utility) = %v, esperaba que arranque con %q", order, RelLane)
	}
}

func adcView() *lcu.ChampSelectView {
	view := &lcu.ChampSelectView{
		Allies: []lcu.Slot{
			{CellID: 4, ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		// A propósito con Caitlyn primero: si el orden de salida fuera el de
		// los picks, el test no probaría nada.
		Enemies: []lcu.Slot{
			{CellID: 5, ChampionID: 51, ChampionAlias: "Caitlyn", ChampionName: "Caitlyn", LockedIn: true},
			{CellID: 6, ChampionID: 53, ChampionAlias: "Blitzcrank", ChampionName: "Blitzcrank", LockedIn: true},
			{CellID: 7, ChampionID: 64, ChampionAlias: "LeeSin", ChampionName: "Lee Sin", LockedIn: true},
		},
	}
	view.You = &view.Allies[0]
	return view
}

func TestAdvise(t *testing.T) {
	advice := Advise(adcView(), ES)

	if len(advice) == 0 {
		t.Fatal("no devolvió ningún tip")
	}
	if len(advice) > MaxAdvice {
		t.Errorf("devolvió %d tips, el máximo es %d", len(advice), MaxAdvice)
	}

	// El support enemigo primero, aunque Caitlyn aparezca antes en la lista.
	if advice[0].Enemy != "Blitzcrank" || advice[0].Relation != RelPartner {
		t.Errorf("el primer tip es %+v, esperaba Blitzcrank como duo", advice[0])
	}

	// Las tres primeras tienen que ser una de cada relación, en orden de
	// prioridad: es el reparto que evita que el support enemigo, que tiene dos
	// fichas, se coma todo el presupuesto y tape al jungla.
	want := []Relation{RelPartner, RelLane, RelJungle}
	for i, relation := range want {
		if i >= len(advice) {
			t.Fatalf("esperaba al menos %d tips, salieron %d", len(want), len(advice))
		}
		if advice[i].Relation != relation {
			t.Errorf("tip %d: relación %q, esperaba %q (%+v)", i, advice[i].Relation, relation, advice[i])
		}
	}

	// Y el cuarto vuelve a la relación más importante.
	if len(advice) > 3 && advice[3].Relation != RelPartner {
		t.Errorf("el cuarto tip debería volver al duo, fue %q", advice[3].Relation)
	}
}

// El test que justifica indexar por alias: con el cliente en otro idioma los
// nombres cambian, los alias no.
func TestLosTipsSeEncuentranConElClienteEnOtroIdioma(t *testing.T) {
	view := &lcu.ChampSelectView{
		Allies: []lcu.Slot{
			{CellID: 4, ChampionID: 222, ChampionAlias: "Jinx", ChampionName: "Jinx",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			// Alias estable, nombre traducido: es lo que manda un cliente que
			// no está en inglés.
			{CellID: 5, ChampionID: 53, ChampionAlias: "Blitzcrank", ChampionName: "Blitzcrank el Gran Vapor", LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("no encontró los tips: la búsqueda debe ser por alias, no por nombre")
	}
	if advice[0].Enemy != "Blitzcrank el Gran Vapor" {
		t.Errorf("para mostrar hay que usar el nombre del cliente, no el alias: %q", advice[0].Enemy)
	}
}

// Sin rol propio (ARAM, blind) no hay relaciones que resolver, pero los tips
// que aplican siempre tienen que seguir saliendo.
func TestAdviseSinRolPropio(t *testing.T) {
	view := &lcu.ChampSelectView{
		Allies: []lcu.Slot{
			{CellID: 4, ChampionID: 222, ChampionAlias: "Jinx", LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			{CellID: 5, ChampionID: 555, ChampionAlias: "Pyke", ChampionName: "Pyke", LockedIn: true},
			{CellID: 6, ChampionID: 53, ChampionAlias: "Blitzcrank", ChampionName: "Blitzcrank", LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("sin rol propio igual tiene que haber tips: esquivar un agarre no depende del carril")
	}

	junto := ""
	for _, a := range advice {
		junto += a.Text + " "
		if a.Relation != RelNone {
			t.Errorf("sin rol propio no puede haber una relación resuelta: %+v", a)
		}
	}

	// Lo que sí aplica sin saber los roles: la ficha universal y lo que sale
	// del kit del enemigo.
	if !strings.Contains(junto, "ejecuta") {
		t.Error("falta la ficha de Pyke, que aplica en cualquier relación")
	}
	if !strings.Contains(junto, "agarre") {
		t.Error("falta el derivado del kit: esquivar un agarre vale en cualquier modo")
	}

	// Y lo que no: cualquier comparación que dependa de compartir carril.
	if strings.Contains(junto, "poco móvil") {
		t.Error("no puede comparar el carril sin saber los roles")
	}
}

func TestAdviseCasosBorde(t *testing.T) {
	if got := Advise(nil, ES); got != nil {
		t.Errorf("Advise(nil, ES) = %v, esperaba nil", got)
	}

	// Enemigos sin campeón conocido todavía: no hay nada que decir.
	view := &lcu.ChampSelectView{
		Allies:  []lcu.Slot{{CellID: 4, Position: lcu.PosBot, IsLocalPlayer: true}},
		Enemies: []lcu.Slot{{CellID: 5}, {CellID: 6}},
	}
	view.You = &view.Allies[0]
	if got := Advise(view, ES); len(got) != 0 {
		t.Errorf("sin campeones enemigos no deberían salir tips: %+v", got)
	}

	// Un campeón sin ficha no rompe nada.
	view.Enemies = []lcu.Slot{{CellID: 5, ChampionID: 1, ChampionAlias: "NoExisteEsteCampeon", LockedIn: true}}
	if got := Advise(view, ES); len(got) != 0 {
		t.Errorf("un campeón sin ficha no debería producir tips: %+v", got)
	}
}

func TestNormalizeAlias(t *testing.T) {
	cases := map[string]string{
		"LeeSin":     "leesin",
		"MonkeyKing": "monkeyking",
		"Kai'Sa":     "kaisa",
		"Cho'Gath":   "chogath",
		"  Jinx  ":   "jinx",
	}
	for in, want := range cases {
		if got := normalizeAlias(in); got != want {
			t.Errorf("normalizeAlias(%q) = %q, esperaba %q", in, got, want)
		}
	}
}

// El ejemplo que pidió el usuario: Vayne contra Morgana. Ninguno de estos dos
// tips está escrito a mano para ese par — salen de comparar atributos.
func TestComparativaVayneContraMorgana(t *testing.T) {
	view := &lcu.ChampSelectView{
		Allies: []lcu.Slot{
			{CellID: 4, ChampionID: 67, ChampionAlias: "Vayne", ChampionName: "Vayne",
				Position: lcu.PosBot, LockedIn: true, IsLocalPlayer: true},
		},
		Enemies: []lcu.Slot{
			{CellID: 5, ChampionID: 25, ChampionAlias: "Morgana", ChampionName: "Morgana", LockedIn: true},
		},
	}
	view.You = &view.Allies[0]

	advice := Advise(view, ES)
	if len(advice) == 0 {
		t.Fatal("no salió ningún tip")
	}

	junto := ""
	for _, a := range advice {
		junto += a.Text + " "

		// Morgana se juega de support y de mid: la relación es una conjetura y
		// tiene que estar marcada como tal.
		if !a.Uncertain {
			t.Errorf("la relación con Morgana debería estar marcada como conjetura: %+v", a)
		}
	}

	for _, esperado := range []string{"poco móvil", "inmovilización"} {
		if !strings.Contains(junto, esperado) {
			t.Errorf("los tips no mencionan %q: %s", esperado, junto)
		}
	}
}

// Un campeón sin atributos no puede producir consejos inventados: el valor
// cero de Attrs no es "poco móvil y cuerpo a cuerpo", es "no sé".
func TestLaComparativaNoInventaSinAtributos(t *testing.T) {
	desconocido := Attrs{}
	conocido := attrsFor("Morgana")

	// Sin mis atributos, las reglas que me comparan no pueden correr.
	for _, text := range comparative(ES, desconocido, conocido, RelLane, 0) {
		if strings.Contains(text, "poco móvil") {
			t.Errorf("comparó movilidad sin conocer la mía: %q", text)
		}
	}
	// Y sin los del enemigo no sale nada en absoluto.
	if got := comparative(ES, conocido, desconocido, RelLane, 0); len(got) != 0 {
		t.Errorf("sin atributos del enemigo no debería haber tips: %v", got)
	}
}

func TestResolveLang(t *testing.T) {
	cases := []struct {
		name  string
		input []string
		want  Lang
	}{
		{"el primero que matchea gana", []string{"es_AR", "en_US"}, ES},
		{"saltea lo que no reconoce", []string{"", "pt_BR", "es-MX"}, ES},
		{"guiones y guiones bajos", []string{"en-GB"}, EN},
		{"nombre en vez de código", []string{"Spanish"}, ES},
		{"sin nada cae al default", nil, DefaultLang},
		{"nada reconocible cae al default", []string{"ja_JP", "ko_KR"}, DefaultLang},
	}

	for _, tc := range cases {
		if got := ResolveLang(tc.input...); got != tc.want {
			t.Errorf("%s: ResolveLang(%v) = %q, esperaba %q", tc.name, tc.input, got, tc.want)
		}
	}
}

func TestLosTipsCambianDeIdioma(t *testing.T) {
	view := adcView()

	es := Advise(view, ES)
	en := Advise(view, EN)

	if len(es) != len(en) {
		t.Fatalf("distinta cantidad de tips por idioma: es=%d en=%d", len(es), len(en))
	}
	for i := range es {
		if es[i].Text == en[i].Text {
			t.Errorf("tip %d: el texto es idéntico en los dos idiomas: %q", i, es[i].Text)
		}
		if es[i].Enemy != en[i].Enemy {
			t.Errorf("tip %d: el nombre del campeón no se traduce, lo da el cliente", i)
		}
	}
}

// Las fichas son datos escritos a mano: este test es el que evita que un error
// de tipeo o una traducción faltante lleguen a producción.
func TestLasFichasEstanBienFormadas(t *testing.T) {
	if len(cardsByLang) == 0 {
		t.Fatal("no hay ninguna base de fichas")
	}

	for lang, cards := range cardsByLang {
		if len(cards) == 0 {
			t.Errorf("%s: base vacía", lang)
		}

		for alias, fichas := range cards {
			if alias != normalizeAlias(alias) {
				t.Errorf("%s/%s: la clave no está normalizada", lang, alias)
			}

			for i, ficha := range fichas {
				switch {
				case strings.TrimSpace(ficha.Text) == "":
					t.Errorf("%s/%s[%d]: texto vacío", lang, alias, i)
					continue
				case len([]rune(ficha.Text)) > 160:
					t.Errorf("%s/%s[%d]: demasiado largo para leer en champ select", lang, alias, i)
				}

				for _, r := range ficha.Text {
					if unicode.IsControl(r) {
						t.Errorf("%s/%s[%d]: tiene caracteres de control", lang, alias, i)
						break
					}
				}

				if last := ficha.Text[len(ficha.Text)-1]; last != '.' && last != '!' {
					t.Errorf("%s/%s[%d]: debería terminar en punto: %q", lang, alias, i, ficha.Text)
				}

				for _, relation := range ficha.On {
					if relation.Label(lang) == "general" {
						t.Errorf("%s/%s[%d]: relación desconocida %q", lang, alias, i, relation)
					}
				}
			}
		}
	}

	// Paridad entre idiomas: agregar una ficha en uno y olvidarse del otro es
	// el error más fácil de cometer acá.
	base := cardsByLang[DefaultLang]
	for lang, cards := range cardsByLang {
		if lang == DefaultLang {
			continue
		}
		for alias, fichas := range base {
			switch otras, ok := cards[alias]; {
			case !ok:
				t.Errorf("%s: falta %q, que sí está en %s", lang, alias, DefaultLang)
			case len(otras) != len(fichas):
				t.Errorf("%s/%s: tiene %d fichas y %s tiene %d", lang, alias, len(otras), DefaultLang, len(fichas))
			}
		}
		for alias := range cards {
			if _, ok := base[alias]; !ok {
				t.Errorf("%s: tiene %q, que no está en %s", lang, alias, DefaultLang)
			}
		}
	}

	// Y los atributos: si un campeón tiene ficha pero no atributos, se pierden
	// los tips derivados sin que nadie se entere.
	for alias := range base {
		if _, ok := attrs[alias]; !ok {
			t.Errorf("%q tiene ficha pero no atributos", alias)
		}
	}
	for alias := range canonicalLanes {
		if alias != normalizeAlias(alias) {
			t.Errorf("canonicalLanes: la clave %q no está normalizada", alias)
		}
	}
}

func TestSystemLanguage(t *testing.T) {
	got := SystemLanguage()
	t.Logf("idioma del sistema detectado: %q -> %q", got, ResolveLang(got))

	if runtime.GOOS == "windows" && got == "" {
		t.Error("en Windows GetUserDefaultLocaleName siempre debería devolver algo")
	}
}

// Las etiquetas se traducen igual que los tips: un consejo en inglés con la
// etiqueta "[carril]" seria una feature a medio traducir.
func TestLasEtiquetasSeTraducen(t *testing.T) {
	if got := RelJungle.Label(ES); got != "jungla" {
		t.Errorf("en español = %q", got)
	}
	if got := RelJungle.Label(EN); got != "jungle" {
		t.Errorf("en inglés = %q", got)
	}

	// Un idioma desconocido cae al default, no a una etiqueta vacía.
	if got := RelLane.Label(Lang("ja")); got == "" || got == "general" {
		t.Errorf("un idioma desconocido tiene que caer al default, got %q", got)
	}

	// Y el Advice ya la trae resuelta, para que quien muestre no arrastre el idioma.
	advice := Advise(adcView(), EN)
	if len(advice) == 0 {
		t.Fatal("sin tips no se puede verificar")
	}
	for _, a := range advice {
		if a.Label != a.Relation.Label(EN) {
			t.Errorf("Advice.Label = %q, esperaba %q", a.Label, a.Relation.Label(EN))
		}
	}
}
