package lcu

import "strings"

// GameflowPhase es el estado del flujo de juego del cliente.
type GameflowPhase string

const (
	PhaseNone            GameflowPhase = "None"
	PhaseLobby           GameflowPhase = "Lobby"
	PhaseMatchmaking     GameflowPhase = "Matchmaking"
	PhaseReadyCheck      GameflowPhase = "ReadyCheck"
	PhaseChampSelect     GameflowPhase = "ChampSelect"
	PhaseGameStart       GameflowPhase = "GameStart"
	PhaseInProgress      GameflowPhase = "InProgress"
	PhaseReconnect       GameflowPhase = "Reconnect"
	PhaseWaitingForStats GameflowPhase = "WaitingForStats"
	PhasePreEndOfGame    GameflowPhase = "PreEndOfGame"
	PhaseEndOfGame       GameflowPhase = "EndOfGame"
)

// ChampionSummary es una entrada de /lol-game-data/assets/v1/champion-summary.json.
type ChampionSummary struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`  // "Lee Sin"
	Alias string   `json:"alias"` // "LeeSin"
	Roles []string `json:"roles"` // ["fighter", "assassin"], la clase segun Riot
}

// Champion es lo que sabemos de un campeon, ya limpio.
type Champion struct {
	// Name es para mostrar, y viene en el idioma del cliente: en una
	// instalacion en espaniol, "Nunu & Willump" llega como "Nunu y Willump".
	Name string

	// Alias es el identificador estable de Riot ("LeeSin", "MonkeyKing"), igual
	// en todos los idiomas. Es la clave correcta para cualquier dato nuestro
	// que hable de campeones: una tabla indexada por Name se rompe en cuanto
	// alguien juega con el cliente en otro idioma.
	Alias string

	// Roles es la clase del campeon segun Riot ("mage", "tank", "assassin",
	// "marksman", "fighter", "support"), en ingles y en todos los idiomas.
	//
	// Es lo unico que sabemos de los ~140 campeones que todavia no tienen
	// ficha escrita a mano, y alcanza para un tip generico que sea CIERTO: lo
	// clasifico Riot, no nosotros.
	Roles []string
}

// championDetail es lo que nos interesa de
// /lol-game-data/assets/v1/champions/{id}.json. El archivo real trae 88 KB de
// skins, locuciones y descripciones de habilidades; declaramos cuatro campos.
type championDetail struct {
	Tactical struct {
		Difficulty int    `json:"difficulty"` // 1 a 3
		DamageType string `json:"damageType"` // "kMagic", "kPhysical", "kMixed"
		AttackType string `json:"attackType"` // "ranged", "melee"
	} `json:"tacticalInfo"`
	Playstyle struct {
		Damage       int `json:"damage"`
		Durability   int `json:"durability"`
		CrowdControl int `json:"crowdControl"`
		Mobility     int `json:"mobility"`
		Utility      int `json:"utility"`
	} `json:"playstyleInfo"`
}

// Ratings es como Riot describe a un campeon, en numeros del 1 al 3.
//
// Sale del cliente, no de una tabla nuestra, asi que **existe para los ~170
// campeones** y no envejece con los parches: cuando Riot rehace a alguien,
// estos numeros cambian con el parche. Es lo que permite decir algo cierto de
// un campeon del que nadie escribio una ficha, y sin internet.
//
// Cero significa "no sabemos": si el endpoint falla o el cliente es viejo,
// todo queda en cero y los tips derivados de aca simplemente no salen.
type Ratings struct {
	Damage       int // cuanto daño hace
	Durability   int // cuanto aguanta
	CrowdControl int // cuanto control de masas tiene
	Mobility     int // cuanto se mueve
	Utility      int // cuanto le da al equipo

	// DamageType es "magic", "physical", "mixed" o "". Es el dato que decide
	// que resistencia comprar, que es la decision que mas se equivoca quien
	// esta empezando.
	DamageType string

	Ranged bool // ataca a distancia
}

// Known dice si el cliente nos contesto algo util.
func (r Ratings) Known() bool { return r.Damage > 0 || r.Durability > 0 }

// ChampSelectSession es la respuesta de /lol-champ-select/v1/session.
//
// La respuesta real trae muchisimos campos mas (puuid, summonerId, nombres,
// skins, hechizos, intercambios...). Declaramos solo lo que necesitamos:
// encoding/json ignora en silencio lo que no esta en el struct. Es ademas una
// decision de privacidad -- minimo dato: ni siquiera cargamos en memoria los
// identificadores de las otras personas de la partida.
type ChampSelectSession struct {
	// LocalPlayerCellID identifica TU slot. Es la clave para saber cual de los
	// 10 campeones es el tuyo.
	LocalPlayerCellID int `json:"localPlayerCellId"`

	MyTeam    []ChampSelectPlayer `json:"myTeam"`
	TheirTeam []ChampSelectPlayer `json:"theirTeam"`

	// Actions es la grilla de acciones de pick/ban, agrupada por turno. Es la
	// unica fuente de informacion sobre lo que el equipo enemigo esta haciendo
	// mientras sucede (en theirTeam los championId suelen llegar en 0 hasta
	// que se bloquea el pick).
	Actions [][]ChampSelectAction `json:"actions"`

	Timer struct {
		// Phase: "PLANNING", "BAN_PICK", "FINALIZATION", ...
		Phase                   string `json:"phase"`
		AdjustedTimeLeftInPhase int    `json:"adjustedTimeLeftInPhase"` // milisegundos
		TotalTimeInPhase        int    `json:"totalTimeInPhase"`
	} `json:"timer"`
}

// ChampSelectPlayer es un slot de equipo en champ select.
type ChampSelectPlayer struct {
	// CellID es el indice del slot en la partida (0-4 tu equipo, 5-9 el rival).
	CellID int `json:"cellId"`

	// ChampionID se completa cuando el pick queda bloqueado. Antes vale 0.
	ChampionID int `json:"championId"`

	// ChampionPickIntent es el campeon que la persona tiene en "hover" pero
	// todavia no bloqueo. Solo visible para tu propio equipo.
	ChampionPickIntent int `json:"championPickIntent"`

	// AssignedPosition es el rol asignado: "top", "jungle", "middle",
	// "bottom", "utility". Viene vacio en colas sin roles (ARAM, blind) y
	// casi siempre vacio para theirTeam.
	AssignedPosition string `json:"assignedPosition"`

	Team int `json:"team"` // 1 o 2
}

// ChampSelectAction es una accion individual de pick o ban.
type ChampSelectAction struct {
	ID           int    `json:"id"`
	ActorCellID  int    `json:"actorCellId"`
	ChampionID   int    `json:"championId"`
	Completed    bool   `json:"completed"` // false => todavia es un hover
	IsAllyAction bool   `json:"isAllyAction"`
	PickTurn     int    `json:"pickTurn"`
	Type         string `json:"type"` // "pick" | "ban" | "ten_bans_reveal"
}

// Position es un rol normalizado. Los valores coinciden con los strings que
// usa la LCU para que la conversion sea directa en los dos sentidos.
type Position string

const (
	PosTop     Position = "top"
	PosJungle  Position = "jungle"
	PosMid     Position = "middle"
	PosBot     Position = "bottom"
	PosSupport Position = "utility"
	PosUnknown Position = ""
)

// ParsePosition normaliza las variantes que aparecen en la LCU y en lenguaje
// de jugador.
func ParsePosition(s string) Position {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "top":
		return PosTop
	case "jungle", "jg", "jgl":
		return PosJungle
	case "middle", "mid":
		return PosMid
	case "bottom", "bot", "adc":
		return PosBot
	case "utility", "support", "sup", "supp":
		return PosSupport
	default:
		return PosUnknown
	}
}

// Short es la etiqueta de 3 letras para mostrar en consola/UI.
func (p Position) Short() string {
	switch p {
	case PosTop:
		return "TOP"
	case PosJungle:
		return "JGL"
	case PosMid:
		return "MID"
	case PosBot:
		return "BOT"
	case PosSupport:
		return "SUP"
	default:
		return "?"
	}
}

// GameflowSession es la parte que nos interesa de /lol-gameflow/v1/session.
type GameflowSession struct {
	GameData struct {
		Queue struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`     // "Ranked Solo/Duo", "Practice Tool"...
			Type     string `json:"type"`     // "RANKED_SOLO_5x5", "PRACTICETOOL"...
			GameMode string `json:"gameMode"` // "CLASSIC", "ARAM", "TUTORIAL"...
			IsCustom bool   `json:"isCustom"`
		} `json:"queue"`
	} `json:"gameData"`

	Map struct {
		Name     string `json:"name"`     // "Summoner's Rift"
		GameMode string `json:"gameMode"` // "CLASSIC", "ARAM"...
	} `json:"map"`
}

// Mode describe el tipo de partida en curso. Importa porque no todos los modos
// dan la misma informacion: una partida personalizada, el Practice Tool o una
// contra la IA no asignan roles, y ARAM ni siquiera tiene posiciones.
type Mode struct {
	Label    string // texto para mostrar; vacio si no hay partida activa
	QueueID  int
	IsCustom bool // personalizadas y Practice Tool
	IsVsAI   bool // co-op vs IA y tutoriales
}

// Mode extrae el modo de la sesion de gameflow.
func (s GameflowSession) Mode() Mode {
	q := s.GameData.Queue

	// Estos cuatro strings son los unicos textos de la LCU que terminan en
	// pantalla desde aca: se limpian al entrar, una sola vez (ADR 0009).
	var (
		queueName = sanitize(q.Name)
		queueType = sanitize(q.Type)
		gameMode  = sanitize(q.GameMode)
		mapName   = sanitize(s.Map.Name)
	)

	// Sesion vacia = no hay partida activa. Hay que distinguirla antes de
	// cualquier otra cosa: las partidas personalizadas tambien usan el id de
	// cola 0, asi que sin este chequeo "no hay partida" se confundiria con
	// "partida personalizada".
	if q.ID == 0 && queueName == "" && queueType == "" && mapName == "" {
		return Mode{}
	}

	m := Mode{
		QueueID:  q.ID,
		IsCustom: q.IsCustom || q.ID == 0,
		IsVsAI:   strings.Contains(strings.ToUpper(queueType), "BOT") || strings.EqualFold(gameMode, "TUTORIAL"),
	}

	// Armamos la etiqueta con lo que haya: la LCU deja Name vacio en algunas
	// colas (tipicamente las personalizadas y el Practice Tool).
	switch {
	case queueName != "":
		m.Label = queueName
	case strings.EqualFold(queueType, "PRACTICETOOL"):
		m.Label = "Practice Tool"
	case m.IsCustom:
		m.Label = "Partida personalizada"
	case mapName != "":
		m.Label = mapName
	}

	if m.Label != "" && mapName != "" && m.Label != mapName {
		m.Label += " (" + mapName + ")"
	}
	return m
}

// order define el orden de presentacion (top -> jungla -> mid -> bot -> sup).
func (p Position) order() int {
	switch p {
	case PosTop:
		return 0
	case PosJungle:
		return 1
	case PosMid:
		return 2
	case PosBot:
		return 3
	case PosSupport:
		return 4
	default:
		return 5
	}
}
