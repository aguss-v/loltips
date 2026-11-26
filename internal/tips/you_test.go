package tips

import (
	"strings"
	"testing"

	"github.com/aguss-v/loltips/internal/lcu"
)

// enemigo arma un rival con ficha de atributos y, si se le pasan, con los
// numeros de Riot.
func enemigo(alias string, cc int) lcu.Slot {
	s := lcu.Slot{ChampionAlias: alias, ChampionName: alias, ChampionID: 1}
	if cc > 0 {
		s.Ratings = lcu.Ratings{Damage: 2, Durability: 2, CrowdControl: cc, Mobility: 2}
	}
	return s
}

func TestTuPlanElRelojDeLaPartida(t *testing.T) {
	// Blitzcrank, Leona y Nautilus son SpikeEarly; Thresh es SpikeMid.
	tempranos := []lcu.Slot{
		enemigo("blitzcrank", 0), enemigo("leona", 0),
		enemigo("nautilus", 0), enemigo("thresh", 0),
	}

	// Vos tardio contra mayoria temprana: hay que avisarlo.
	got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeLate, 0}, lcu.Ratings{}, tempranos)
	if len(got) != 1 || !strings.Contains(got[0], "sobrevivir") {
		t.Errorf("tardio contra tempranos: esperaba el aviso del reloj, hubo %q", got)
	}

	// Al reves: vos temprano contra mayoria tardia.
	tardios := []lcu.Slot{
		enemigo("vayne", 0), enemigo("kayle", 0),
		enemigo("jinx", 0), enemigo("veigar", 0),
	}
	got = yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeEarly, 0}, lcu.Ratings{}, tardios)
	if len(got) != 1 || !strings.Contains(got[0], "se alarga") {
		t.Errorf("temprano contra tardios: esperaba el aviso inverso, hubo %q", got)
	}

	// Mismo reloj que ellos: no hay nada que decir. Un consejo que aplica
	// siempre no es un consejo.
	if got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeEarly, 0}, lcu.Ratings{}, tempranos); len(got) != 0 {
		t.Errorf("mismo reloj: esperaba silencio, hubo %q", got)
	}
}

// Con la composicion a medio armar, "casi todos ellos" seria mentira.
func TestTuPlanCallaConPocosEnemigos(t *testing.T) {
	tres := []lcu.Slot{enemigo("blitzcrank", 0), enemigo("leona", 0), enemigo("nautilus", 0)}
	if got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeLate, 0}, lcu.Ratings{}, tres); len(got) != 0 {
		t.Errorf("con 3 enemigos esperaba silencio, hubo %q", got)
	}
}

func TestTuPlanSinEscapeContraMuchoControl(t *testing.T) {
	conCC := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("thresh", 2),
	}

	got := yourPlanAdvice(ES, Attrs{MobLow, ReachLong, SpikeMid, 0}, lcu.Ratings{}, conCC)
	if len(got) != 1 || !strings.Contains(got[0], "control de masas") {
		t.Errorf("sin escape contra mucho CC: esperaba el aviso, hubo %q", got)
	}

	// Con movilidad, el mismo equipo no genera el aviso: podes salir.
	if got := yourPlanAdvice(ES, Attrs{MobHigh, ReachLong, SpikeMid, 0}, lcu.Ratings{}, conCC); len(got) != 0 {
		t.Errorf("con movilidad esperaba silencio, hubo %q", got)
	}

	// Dos de control alto no alcanzan.
	pocoCC := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 1), enemigo("thresh", 1),
	}
	if got := yourPlanAdvice(ES, Attrs{MobLow, ReachLong, SpikeMid, 0}, lcu.Ratings{}, pocoCC); len(got) != 0 {
		t.Errorf("con 2 de CC alto esperaba silencio, hubo %q", got)
	}
}

// Sin ficha de tu campeon se pierden las reglas que la necesitan —el reloj y
// el escape— y no se inventa nada en su lugar. La penetracion no entra aca
// porque no depende de los atributos: eso lo cubre
// TestTuPlanIncluyeLaPenetracion.
func TestTuPlanSinAtributosPierdeElRelojYElEscape(t *testing.T) {
	enemigos := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("thresh", 3),
	}
	if got := yourPlanAdvice(ES, Attrs{}, lcu.Ratings{}, enemigos); len(got) != 0 {
		t.Errorf("sin atributos propios esperaba silencio, hubo %q", got)
	}
}

// Los textos tienen que existir en los dos idiomas, igual que todo el resto.
func TestTuPlanHablaLosDosIdiomas(t *testing.T) {
	enemigos := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("thresh", 3),
	}
	mios := Attrs{MobLow, ReachShort, SpikeLate, 0}

	es := yourPlanAdvice(ES, mios, lcu.Ratings{}, enemigos)
	en := yourPlanAdvice(EN, mios, lcu.Ratings{}, enemigos)
	if len(es) != len(en) || len(es) == 0 {
		t.Fatalf("distinta cantidad de tips por idioma: %d vs %d", len(es), len(en))
	}
	for i := range es {
		if es[i] == en[i] {
			t.Errorf("tip %d sin traducir: %q", i, es[i])
		}
	}
}

// Una sola linea aunque apliquen las dos reglas: con cinco rivales y seis
// lineas, dos tips sobre vos dejan a un enemigo mudo. Paso con Jinx contra una
// composicion temprana y con mucho control.
func TestTuPlanNuncaPasaDeUnaLinea(t *testing.T) {
	// Jinx es MobLow y SpikeLate; los cuatro rivales son SpikeEarly con
	// control alto, asi que disparan el reloj Y el de no tener escape.
	enemigos := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("renekton", 3),
	}
	got := yourPlanAdvice(ES, attrsFor("jinx"), lcu.Ratings{}, enemigos)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 linea, hubo %d: %q", len(got), got)
	}
	// Gana el reloj, que cambia como jugas los diez minutos enteros.
	if !strings.Contains(got[0], "sobrevivir") {
		t.Errorf("esperaba que ganara el tip del reloj, fue %q", got[0])
	}
}

// La penetracion es ahora un tip tuyo y no de composicion: lo que decide cual
// de las dos nombrar es TU tipo de daño, no el equipo de enfrente.
func TestTuPlanIncluyeLaPenetracion(t *testing.T) {
	tanque := func(alias string) lcu.Slot {
		return lcu.Slot{ChampionAlias: alias, ChampionName: alias, ChampionID: 1,
			Ratings: lcu.Ratings{Damage: 2, Durability: 3, CrowdControl: 2, Mobility: 1}}
	}
	// Spikes variados y poco control: ni el reloj ni el escape tienen nada que
	// decir, asi que lo que salga es la penetracion.
	resistentes := []lcu.Slot{
		tanque("shen"), tanque("nami"), tanque("ahri"), tanque("kaisa"), tanque("shaco"),
	}
	mios := Attrs{MobMedium, ReachShort, SpikeMid, 0}

	fisico := lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 1, Mobility: 2, DamageType: "physical"}
	got := yourPlanAdvice(ES, mios, fisico, resistentes)
	if len(got) != 1 || got[0] != message(ES, msgTeamPenArmor) {
		t.Errorf("pegando fisico esperaba la penetracion de armadura, hubo %q", got)
	}

	magico := lcu.Ratings{Damage: 3, Durability: 1, CrowdControl: 1, Mobility: 2, DamageType: "magic"}
	got = yourPlanAdvice(ES, mios, magico, resistentes)
	if len(got) != 1 || got[0] != message(ES, msgTeamPenMagic) {
		t.Errorf("pegando magico esperaba la penetracion magica, hubo %q", got)
	}

	// Sin ficha de tu campeon igual sale: a esta regla le alcanza con los
	// numeros que da el cliente, no necesita atributos escritos a mano.
	got = yourPlanAdvice(ES, Attrs{}, fisico, resistentes)
	if len(got) != 1 {
		t.Errorf("sin atributos propios la penetracion tendria que salir igual, hubo %q", got)
	}
}

// Cuando aplican el reloj Y la penetracion, gana el reloj: como se juega la
// partida entera manda sobre que comprar.
func TestTuPlanPrefiereElRelojALaPenetracion(t *testing.T) {
	tempranoYTanque := func(alias string) lcu.Slot {
		return lcu.Slot{ChampionAlias: alias, ChampionName: alias, ChampionID: 1,
			Ratings: lcu.Ratings{Damage: 2, Durability: 3, CrowdControl: 2, Mobility: 1}}
	}
	enemigos := []lcu.Slot{
		tempranoYTanque("blitzcrank"), tempranoYTanque("leona"),
		tempranoYTanque("nautilus"), tempranoYTanque("renekton"),
	}
	fisico := lcu.Ratings{Damage: 3, Durability: 1, DamageType: "physical"}

	got := yourPlanAdvice(ES, Attrs{MobHigh, ReachShort, SpikeLate, 0}, fisico, enemigos)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 linea, hubo %d: %q", len(got), got)
	}
	if got[0] != message(ES, msgYouLateVsEarly) {
		t.Errorf("esperaba que ganara el reloj, fue %q", got[0])
	}
}

// Con la composicion a medio armar, ningun rival puede llevarse mas de las
// lineas que va a conservar: repartir de mas entre los pocos conocidos es lo
// que hacia que la lista se reacomodara a medida que entraban los demas.
//
// Sin este tope el reparto le daba todo el presupuesto a los pocos conocidos y
// despues se lo sacaba: en una partida real, con dos rivales elegidos Pyke se
// llevo cinco de las siete lineas y al completarse quedo con una. Desde la
// ventana eso se ve como el texto moviendose solo mientras lo leés.
func TestSinLaComposicionCompletaTopePorRival(t *testing.T) {
	e := func(alias string, id int) lcu.Slot {
		return lcu.Slot{ChampionAlias: alias, ChampionName: alias, ChampionID: id,
			Ratings: lcu.Ratings{Damage: 2, Durability: 2, CrowdControl: 2, Mobility: 2}}
	}
	v := &lcu.ChampSelectView{
		TimerPhase:    "BAN_PICK",
		RolesAssigned: true,
		Allies:        []lcu.Slot{e("vayne", 67)},
		// Dos elegidos y tres sin elegir: composicion incompleta.
		Enemies: []lcu.Slot{e("pyke", 555), e("jinx", 222), {}, {}, {}},
	}
	v.Allies[0].Position = lcu.PosBot
	v.Allies[0].IsLocalPlayer = true
	v.You = &v.Allies[0]

	if CompositionComplete(v) {
		t.Fatal("el caso de prueba tendria que tener la composicion incompleta")
	}

	cuenta := map[string]int{}
	for _, a := range Advise(v, ES) {
		if a.Enemy != "" {
			cuenta[a.Enemy]++
		}
	}
	for quien, n := range cuenta {
		// MaxAdvice / 5 rivales = 1. Mas que eso significa que alguien va a
		// perder lineas cuando entren los que faltan.
		if esperado := MaxAdvice / len(v.Enemies); n > esperado {
			t.Errorf("%s se llevo %d lineas con la composicion incompleta, el tope es %d",
				quien, n, esperado)
		}
	}

	// Y con los cinco adentro si puede haber segundos tips: para eso se subio
	// MaxAdvice a 7.
	for i := 2; i < 5; i++ {
		v.Enemies[i] = e([]string{"", "", "diana", "yone", "locke"}[i], 100+i)
	}
	total := len(Advise(v, ES))
	if total <= 5 {
		t.Errorf("con la composicion completa esperaba mas de una linea por rival, hubo %d", total)
	}
}
