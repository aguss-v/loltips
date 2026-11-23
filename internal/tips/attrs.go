package tips

// Este archivo es la capa que hace que los tips puedan ser mas detallistas sin
// escribir 170x170 pares a mano.
//
// La idea: un consejo como "es lenta, presionala pero esquiva su
// inmovilizacion" no es un dato sobre el par (Vayne, Morgana). Son dos cosas
// derivables — "es lenta" sale de comparar movilidad, "esquiva su
// inmovilizacion" sale de que su kit tiene una raiz — asi que en vez de
// escribir el par se describen los campeones y la comparacion se calcula.
//
// Lo que NO va aca: nada de estilo de juego ni de preferencias personales. Son
// propiedades del campeon, no opiniones.

// Mobility es cuanto se puede mover un campeon en una pelea.
type Mobility uint8

const (
	MobUnknown Mobility = iota
	MobLow              // sin dash ni salto: Morgana, Veigar, Caitlyn
	MobMedium           // un dash o un acelerón con cooldown largo
	MobHigh             // dash corto, varios, o invisibilidad: Vayne, Zed, Lee Sin
)

// Reach es el alcance efectivo en un cambio de golpes.
type Reach uint8

const (
	ReachUnknown Reach = iota
	ReachMelee
	ReachShort // a distancia, pero tiene que acercarse: Vayne, Draven, Twitch
	ReachLong  // castiga sin entrar: Caitlyn, Morgana, Veigar, Ashe
)

// Spike es cuando el campeon es mas peligroso respecto de la partida.
type Spike uint8

const (
	SpikeUnknown Spike = iota
	SpikeEarly
	SpikeMid
	SpikeLate
)

// Kit son las herramientas que cambian como hay que pararse frente al campeon.
// Es un bitmask: un campeon puede tener varias.
type Kit uint16

const (
	// KitRoot inmoviliza en el lugar: raices, jaulas, trampas.
	KitRoot Kit = 1 << iota

	// KitHook te trae hacia el o lo trae hacia vos.
	KitHook

	// KitStun te saca el control del personaje.
	KitStun

	// KitEngage es la capacidad de iniciar la pelea el, sin aviso.
	KitEngage

	// KitExecute mata con poca vida, sin importar lo que hagas.
	KitExecute

	// KitInvisible llega sin que lo veas.
	KitInvisible
)

// Attrs describe un campeon. El cero es "no sabemos", y las reglas que
// comparan atributos se saltean sola cuando falta un dato.
type Attrs struct {
	Mobility Mobility
	Reach    Reach
	Spike    Spike
	Kit      Kit
}

func (a Attrs) has(kit Kit) bool { return a.Kit&kit != 0 }

// known dice si hay suficiente para comparar. Sin esto, un campeon sin ficha
// de atributos saldria como "poco movil" y "corto de rango" por el valor cero.
func (a Attrs) known() bool {
	return a.Mobility != MobUnknown && a.Reach != ReachUnknown
}

// attrs son los atributos por campeon, indexados por el alias de Riot en
// minusculas.
//
// A diferencia de canonicalLanes, aca si pueden estar los campeones que se
// juegan en varios carriles: los atributos no dependen del carril.
//
// Esta tabla envejece con los reworks, no con el meta: que Morgana no tenga
// dash es mas estable que en que carril se juega.
var attrs = map[string]Attrs{
	// Supports
	"blitzcrank": {MobLow, ReachMelee, SpikeEarly, KitHook | KitStun},
	"thresh":     {MobLow, ReachMelee, SpikeMid, KitHook | KitStun},
	"leona":      {MobMedium, ReachMelee, SpikeEarly, KitStun | KitEngage},
	"nautilus":   {MobLow, ReachMelee, SpikeEarly, KitHook | KitStun},
	"pyke":       {MobHigh, ReachMelee, SpikeEarly, KitHook | KitStun | KitExecute},
	"rakan":      {MobHigh, ReachMelee, SpikeMid, KitStun | KitEngage},
	"morgana":    {MobLow, ReachLong, SpikeMid, KitRoot},
	"lux":        {MobLow, ReachLong, SpikeMid, KitRoot},

	// Junglas
	"leesin":  {MobHigh, ReachMelee, SpikeEarly, KitEngage},
	"evelynn": {MobHigh, ReachMelee, SpikeMid, KitInvisible | KitStun},
	"amumu":   {MobLow, ReachMelee, SpikeMid, KitStun | KitEngage},
	"warwick": {MobMedium, ReachMelee, SpikeEarly, KitStun | KitEngage},

	// Bot
	"caitlyn": {MobLow, ReachLong, SpikeMid, KitRoot},
	"draven":  {MobLow, ReachShort, SpikeEarly, 0},
	"jinx":    {MobLow, ReachLong, SpikeLate, KitRoot},
	"ashe":    {MobLow, ReachLong, SpikeMid, KitStun},
	"twitch":  {MobLow, ReachShort, SpikeLate, KitInvisible},
	"vayne":   {MobHigh, ReachShort, SpikeLate, 0},

	// Top
	"darius":     {MobLow, ReachMelee, SpikeEarly, KitHook | KitExecute},
	"garen":      {MobMedium, ReachMelee, SpikeEarly, KitExecute},
	"malphite":   {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},
	"teemo":      {MobLow, ReachShort, SpikeMid, 0},
	"chogath":    {MobLow, ReachMelee, SpikeMid, KitStun | KitExecute},
	"monkeyking": {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},

	// Mid
	"zed": {MobHigh, ReachMelee, SpikeMid, 0},

	// Estos cuatro salieron de una partida de verdad, con las habilidades
	// verificadas contra la descripcion que da el cliente.
	"renekton": {MobMedium, ReachMelee, SpikeEarly, KitStun | KitEngage},
	"shaco":    {MobHigh, ReachMelee, SpikeEarly, KitInvisible},
	"ekko":     {MobHigh, ReachMelee, SpikeMid, KitStun},
	"ahri":     {MobHigh, ReachLong, SpikeMid, KitStun},
	"yone":     {MobHigh, ReachMelee, SpikeMid, KitEngage},
	"ezreal":   {MobMedium, ReachLong, SpikeMid, 0},
	"kaisa":    {MobMedium, ReachShort, SpikeLate, 0},
	"lulu":     {MobLow, ReachLong, SpikeMid, 0},
	"jax":      {MobMedium, ReachMelee, SpikeMid, KitEngage},
	"aatrox":   {MobMedium, ReachMelee, SpikeMid, KitHook},
	"masteryi": {MobHigh, ReachMelee, SpikeLate, 0},
	"nami":     {MobLow, ReachLong, SpikeMid, KitStun},
	"senna":    {MobLow, ReachLong, SpikeLate, KitRoot},
	"braum":    {MobLow, ReachShort, SpikeMid, KitStun},
	"alistar":  {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},
	"viego":    {MobHigh, ReachMelee, SpikeMid, KitStun | KitExecute},
	"hecarim":  {MobHigh, ReachMelee, SpikeMid, KitEngage},
	"jhin":     {MobLow, ReachLong, SpikeMid, 0},
	"soraka":   {MobLow, ReachLong, SpikeMid, KitRoot},
	"yasuo":    {MobHigh, ReachMelee, SpikeMid, KitStun | KitEngage},
	"veigar":   {MobLow, ReachLong, SpikeLate, KitStun | KitExecute},
	"annie":    {MobLow, ReachLong, SpikeEarly, KitStun | KitEngage},
	"katarina": {MobHigh, ReachShort, SpikeMid, 0},

	// Mid, tercera tanda.
	"fizz":        {MobHigh, ReachMelee, SpikeMid, KitStun},
	"akali":       {MobHigh, ReachMelee, SpikeMid, KitInvisible},
	"talon":       {MobHigh, ReachMelee, SpikeEarly, KitInvisible},
	"syndra":      {MobLow, ReachLong, SpikeMid, KitStun},
	"orianna":     {MobLow, ReachLong, SpikeMid, KitStun},
	"sylas":       {MobHigh, ReachMelee, SpikeMid, KitEngage},
	"twistedfate": {MobLow, ReachLong, SpikeMid, KitStun},
	"malzahar":    {MobLow, ReachLong, SpikeMid, KitStun},

	// Jungla, cuarta tanda.
	"khazix":   {MobHigh, ReachMelee, SpikeMid, KitInvisible | KitEngage},
	"vi":       {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},
	"nocturne": {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},
	"rengar":   {MobHigh, ReachMelee, SpikeEarly, KitInvisible | KitEngage},
	"kayn":     {MobHigh, ReachMelee, SpikeMid, KitEngage},
	"graves":   {MobMedium, ReachShort, SpikeMid, 0},
	"jarvaniv": {MobMedium, ReachMelee, SpikeEarly, KitStun | KitEngage},
	"nunu":     {MobMedium, ReachMelee, SpikeMid, KitStun | KitEngage},

	// Top, quinta tanda.
	"fiora":       {MobMedium, ReachMelee, SpikeMid, KitStun},
	"camille":     {MobHigh, ReachMelee, SpikeMid, KitStun | KitEngage},
	"irelia":      {MobHigh, ReachMelee, SpikeMid, KitStun},
	"mordekaiser": {MobLow, ReachMelee, SpikeMid, KitHook},
	"sett":        {MobLow, ReachMelee, SpikeEarly, KitStun | KitHook},
	"riven":       {MobHigh, ReachMelee, SpikeMid, KitStun | KitEngage},
	"nasus":       {MobLow, ReachMelee, SpikeLate, 0},
	"tryndamere":  {MobMedium, ReachMelee, SpikeMid, 0},

	// Bot y support, sexta tanda.
	"missfortune": {MobLow, ReachLong, SpikeMid, 0},
	"lucian":      {MobMedium, ReachShort, SpikeEarly, 0},
	"samira":      {MobHigh, ReachShort, SpikeMid, KitEngage},
	"xayah":       {MobLow, ReachLong, SpikeLate, KitRoot},
	"tristana":    {MobMedium, ReachLong, SpikeLate, 0},
	"janna":       {MobMedium, ReachLong, SpikeMid, KitStun},
	"zyra":        {MobLow, ReachLong, SpikeMid, KitRoot},
	"bard":        {MobMedium, ReachLong, SpikeMid, KitStun},
}

func attrsFor(alias string) Attrs { return attrs[normalizeAlias(alias)] }
