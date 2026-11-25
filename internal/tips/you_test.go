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
	got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeLate, 0}, tempranos)
	if len(got) != 1 || !strings.Contains(got[0], "sobrevivir") {
		t.Errorf("tardio contra tempranos: esperaba el aviso del reloj, hubo %q", got)
	}

	// Al reves: vos temprano contra mayoria tardia.
	tardios := []lcu.Slot{
		enemigo("vayne", 0), enemigo("kayle", 0),
		enemigo("jinx", 0), enemigo("veigar", 0),
	}
	got = yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeEarly, 0}, tardios)
	if len(got) != 1 || !strings.Contains(got[0], "se alarga") {
		t.Errorf("temprano contra tardios: esperaba el aviso inverso, hubo %q", got)
	}

	// Mismo reloj que ellos: no hay nada que decir. Un consejo que aplica
	// siempre no es un consejo.
	if got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeEarly, 0}, tempranos); len(got) != 0 {
		t.Errorf("mismo reloj: esperaba silencio, hubo %q", got)
	}
}

// Con la composicion a medio armar, "casi todos ellos" seria mentira.
func TestTuPlanCallaConPocosEnemigos(t *testing.T) {
	tres := []lcu.Slot{enemigo("blitzcrank", 0), enemigo("leona", 0), enemigo("nautilus", 0)}
	if got := yourPlanAdvice(ES, Attrs{MobMedium, ReachShort, SpikeLate, 0}, tres); len(got) != 0 {
		t.Errorf("con 3 enemigos esperaba silencio, hubo %q", got)
	}
}

func TestTuPlanSinEscapeContraMuchoControl(t *testing.T) {
	conCC := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("thresh", 2),
	}

	got := yourPlanAdvice(ES, Attrs{MobLow, ReachLong, SpikeMid, 0}, conCC)
	if len(got) != 1 || !strings.Contains(got[0], "control de masas") {
		t.Errorf("sin escape contra mucho CC: esperaba el aviso, hubo %q", got)
	}

	// Con movilidad, el mismo equipo no genera el aviso: podes salir.
	if got := yourPlanAdvice(ES, Attrs{MobHigh, ReachLong, SpikeMid, 0}, conCC); len(got) != 0 {
		t.Errorf("con movilidad esperaba silencio, hubo %q", got)
	}

	// Dos de control alto no alcanzan.
	pocoCC := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 1), enemigo("thresh", 1),
	}
	if got := yourPlanAdvice(ES, Attrs{MobLow, ReachLong, SpikeMid, 0}, pocoCC); len(got) != 0 {
		t.Errorf("con 2 de CC alto esperaba silencio, hubo %q", got)
	}
}

// Sin ficha de tu campeon no hay plan: menos consejos, nunca inventados.
func TestTuPlanSinTusAtributosNoDiceNada(t *testing.T) {
	enemigos := []lcu.Slot{
		enemigo("blitzcrank", 3), enemigo("leona", 3),
		enemigo("nautilus", 3), enemigo("thresh", 3),
	}
	if got := yourPlanAdvice(ES, Attrs{}, enemigos); len(got) != 0 {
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

	es := yourPlanAdvice(ES, mios, enemigos)
	en := yourPlanAdvice(EN, mios, enemigos)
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
	got := yourPlanAdvice(ES, attrsFor("jinx"), enemigos)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 linea, hubo %d: %q", len(got), got)
	}
	// Gana el reloj, que cambia como jugas los diez minutos enteros.
	if !strings.Contains(got[0], "sobrevivir") {
		t.Errorf("esperaba que ganara el tip del reloj, fue %q", got[0])
	}
}
