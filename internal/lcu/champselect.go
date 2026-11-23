package lcu

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Slot es un campeon de la partida, ya resuelto y listo para mostrar o para
// usar como clave de un tip. Es la forma normalizada que van a consumir las
// fases siguientes (tips, LLM, UI); nadie fuera de este paquete deberia tener
// que lidiar con los structs crudos de la LCU.
type Slot struct {
	CellID       int
	ChampionID   int    // 0 = todavia no sabemos
	ChampionName string // "" si ChampionID es 0 o no esta en el catalogo

	// ChampionAlias es el identificador estable de Riot ("LeeSin"), que no
	// cambia con el idioma del cliente. Es la clave con la que se buscan los
	// tips; ChampionName es solo para mostrar.
	ChampionAlias string

	// ChampionRoles es la clase segun Riot ("mage", "tank", ...). Es lo que
	// permite decir algo cierto de un campeon que todavia no tiene ficha.
	ChampionRoles []string

	// Ratings son los numeros con los que Riot describe al campeon. Los
	// completa Client.FillRatings; en los tests se arman a mano.
	Ratings Ratings

	// Icon es el retrato cuadrado del campeon en PNG, para que se lo
	// reconozca de un vistazo. Lo completa Client.FillIcons y puede ser nil.
	Icon []byte

	Position      Position // PosUnknown es muy comun para el equipo enemigo
	LockedIn      bool     // false = solo hover, puede cambiar
	IsLocalPlayer bool
}

// Known indica si ya sabemos que campeon es.
func (s Slot) Known() bool { return s.ChampionID > 0 }

// Display es el texto para consola/UI.
func (s Slot) Display() string {
	switch {
	case s.ChampionName != "":
		if !s.LockedIn {
			return s.ChampionName + " (hover)"
		}
		return s.ChampionName
	case s.ChampionID > 0:
		// Campeon nuevo que todavia no esta en el catalogo local.
		return "campeon#" + strconv.Itoa(s.ChampionID)
	default:
		return "-"
	}
}

// ChampSelectView es la foto de un instante de champ select.
type ChampSelectView struct {
	TimerPhase string        // "PLANNING", "BAN_PICK", "FINALIZATION"
	TimeLeft   time.Duration // lo que queda de la fase actual
	Allies     []Slot        // ordenados por rol
	Enemies    []Slot        // ordenados por cellId (no sabemos sus roles)
	You        *Slot         // puntero a tu slot dentro de Allies, o nil

	// Mode lo completa quien llama (ver watch.go). Queda en su valor cero si
	// no se consulto el modo de juego.
	Mode Mode

	// RolesAssigned dice si esta partida asigna posiciones.
	//
	// Se deduce de los datos, no de una lista de ids de cola: si algun aliado
	// tiene posicion asignada, la cola asigna roles. Asi funciona igual en
	// draft, ranked, ARAM, personalizadas, Practice Tool y co-op vs IA, y no
	// se rompe cuando Riot agrega o cambia una cola.
	RolesAssigned bool
}

// Players es la cantidad de campeones que esta partida llegara a tener.
// No asumimos 5v5: el Practice Tool arranca con una sola persona y las
// personalizadas pueden ser de cualquier tamanio.
func (v *ChampSelectView) Players() int {
	if v == nil {
		return 0
	}
	return len(v.Allies) + len(v.Enemies)
}

// BuildView traduce la sesion cruda de la LCU a algo usable.
//
// catalog puede ser nil: en ese caso los nombres quedan vacios y se muestran
// los ids. Preferimos degradar antes que fallar.
func BuildView(s *ChampSelectSession, catalog map[int]Champion) *ChampSelectView {
	if s == nil {
		return nil
	}

	// Indexamos las acciones de tipo "pick" por slot. Nos quedamos con la
	// ultima de cada slot: si alguien cambia el hover, la accion mas reciente
	// de la grilla es la que vale.
	picks := make(map[int]ChampSelectAction, 10)
	for _, turn := range s.Actions {
		for _, a := range turn {
			if a.Type != "pick" {
				continue // los bans no nos interesan en la Fase 1
			}
			picks[a.ActorCellID] = a
		}
	}

	view := &ChampSelectView{
		TimerPhase: sanitize(s.Timer.Phase),
		TimeLeft:   time.Duration(s.Timer.AdjustedTimeLeftInPhase) * time.Millisecond,
	}

	for _, p := range s.MyTeam {
		slot := resolveSlot(p, picks, catalog)
		slot.IsLocalPlayer = p.CellID == s.LocalPlayerCellID
		view.Allies = append(view.Allies, slot)
	}
	for _, p := range s.TheirTeam {
		view.Enemies = append(view.Enemies, resolveSlot(p, picks, catalog))
	}

	// Tu equipo se muestra en orden de rol, que es como lo pensamos al jugar.
	sort.SliceStable(view.Allies, func(i, j int) bool {
		a, b := view.Allies[i], view.Allies[j]
		if a.Position.order() != b.Position.order() {
			return a.Position.order() < b.Position.order()
		}
		return a.CellID < b.CellID
	})
	// Los enemigos no tienen rol confiable: orden estable por cellId, que es
	// el orden de pick.
	sort.SliceStable(view.Enemies, func(i, j int) bool {
		return view.Enemies[i].CellID < view.Enemies[j].CellID
	})

	for i := range view.Allies {
		if view.Allies[i].IsLocalPlayer {
			view.You = &view.Allies[i]
			break
		}
	}

	for _, slot := range view.Allies {
		if slot.Position != PosUnknown {
			view.RolesAssigned = true
			break
		}
	}

	return view
}

// resolveSlot decide, para un slot, cual es el campeon y si ya esta bloqueado.
//
// Hay tres fuentes posibles y este es el orden de confianza:
//
//  1. player.ChampionID  -> pick bloqueado y confirmado
//  2. action.ChampionID   -> pick en curso (Completed dice si ya se bloqueo);
//     es la unica fuente para el equipo enemigo
//  3. player.ChampionPickIntent -> hover, solo para tu propio equipo
func resolveSlot(p ChampSelectPlayer, picks map[int]ChampSelectAction, catalog map[int]Champion) Slot {
	slot := Slot{
		CellID:   p.CellID,
		Position: ParsePosition(p.AssignedPosition),
	}

	if a, ok := picks[p.CellID]; ok && a.ChampionID > 0 {
		slot.ChampionID = a.ChampionID
		slot.LockedIn = a.Completed
	}
	if p.ChampionID > 0 {
		slot.ChampionID = p.ChampionID
		slot.LockedIn = true
	}
	if slot.ChampionID == 0 && p.ChampionPickIntent > 0 {
		slot.ChampionID = p.ChampionPickIntent
		slot.LockedIn = false
	}

	if slot.ChampionID > 0 && catalog != nil {
		champion := catalog[slot.ChampionID]
		slot.ChampionName = champion.Name
		slot.ChampionAlias = champion.Alias
		slot.ChampionRoles = champion.Roles
	}
	return slot
}

// Fingerprint resume el contenido relevante de la vista. Lo usamos para no
// reimprimir (ni mas adelante regenerar tips) cuando el poll trae lo mismo que
// ya vimos: el timer cambia cada segundo, pero los campeones no.
func (v *ChampSelectView) Fingerprint() string {
	if v == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(v.TimerPhase)
	write := func(slots []Slot) {
		for _, s := range slots {
			fmt.Fprintf(&b, "|%d:%d:%t:%s", s.CellID, s.ChampionID, s.LockedIn, s.Position)
		}
	}
	write(v.Allies)
	b.WriteString("#")
	write(v.Enemies)
	return b.String()
}
