package tips

import (
	"strings"

	"github.com/aguss-v/loltips/internal/lcu"
)

// canonicalLanes son los carriles en los que se juega un campeon, para cuando
// la LCU no da el rol — que es lo normal para el equipo enemigo.
//
// **Un solo carril significa certeza**: un Blitzcrank es el support enemigo y
// no hay nada que deducir. **Varios significa conjetura**: Morgana se juega de
// support y de mid, asi que se elige el que mas te importa segun tu rol y el
// tip sale marcado con un "?" en pantalla. Eso es mejor que las dos
// alternativas: no mostrar nada pierde informacion util, y mostrarlo como
// certeza es mentir.
//
// Cuando exista la inferencia por orden de pick y eliminacion, esos casos se
// van a resolver de verdad y el "?" va a desaparecer solo.
//
// Esta tabla envejece con el meta. Si un tip aparece bajo la relacion
// equivocada, la correccion probablemente vaya aca.
//
// La clave es el alias de Riot en minusculas. Ojo con los que no coinciden con
// el nombre: Wukong es "MonkeyKing" y Nunu & Willump es "Nunu".
var canonicalLanes = map[string][]lcu.Position{
	// Inequivocos
	"renekton":   {lcu.PosTop},
	"aatrox":     {lcu.PosTop},
	"ezreal":     {lcu.PosBot},
	"kaisa":      {lcu.PosBot},
	"lulu":       {lcu.PosSupport},
	"nami":       {lcu.PosSupport},
	"braum":      {lcu.PosSupport},
	"alistar":    {lcu.PosSupport},
	"soraka":     {lcu.PosSupport},
	"senna":      {lcu.PosSupport, lcu.PosBot},
	"viego":      {lcu.PosJungle},
	"hecarim":    {lcu.PosJungle},
	"jhin":       {lcu.PosBot},
	"ahri":       {lcu.PosMid},
	"masteryi":   {lcu.PosJungle},
	"shaco":      {lcu.PosJungle},
	"blitzcrank": {lcu.PosSupport},
	"thresh":     {lcu.PosSupport},
	"ekko":       {lcu.PosMid, lcu.PosJungle},
	"yone":       {lcu.PosMid, lcu.PosTop},
	"jax":        {lcu.PosTop, lcu.PosJungle},
	"leona":      {lcu.PosSupport},
	"nautilus":   {lcu.PosSupport},
	"pyke":       {lcu.PosSupport},
	"rakan":      {lcu.PosSupport},

	"leesin":   {lcu.PosJungle},
	"evelynn":  {lcu.PosJungle},
	"amumu":    {lcu.PosJungle},
	"warwick":  {lcu.PosJungle},
	"khazix":   {lcu.PosJungle},
	"vi":       {lcu.PosJungle},
	"nocturne": {lcu.PosJungle},
	"rengar":   {lcu.PosJungle},
	"kayn":     {lcu.PosJungle},
	"graves":   {lcu.PosJungle},
	"jarvaniv": {lcu.PosJungle},
	"nunu":     {lcu.PosJungle},

	"fiora":       {lcu.PosTop},
	"camille":     {lcu.PosTop},
	"mordekaiser": {lcu.PosTop},
	"sett":        {lcu.PosTop},
	"riven":       {lcu.PosTop},
	"nasus":       {lcu.PosTop},
	"tryndamere":  {lcu.PosTop},

	"missfortune": {lcu.PosBot},
	"lucian":      {lcu.PosBot},
	"samira":      {lcu.PosBot},
	"xayah":       {lcu.PosBot},
	"tristana":    {lcu.PosBot},
	"janna":       {lcu.PosSupport},
	"zyra":        {lcu.PosSupport},
	"bard":        {lcu.PosSupport},

	"caitlyn": {lcu.PosBot},
	"draven":  {lcu.PosBot},
	"jinx":    {lcu.PosBot},
	"ashe":    {lcu.PosBot},
	"twitch":  {lcu.PosBot},
	"vayne":   {lcu.PosBot},

	"darius":     {lcu.PosTop},
	"garen":      {lcu.PosTop},
	"malphite":   {lcu.PosTop},
	"teemo":      {lcu.PosTop},
	"chogath":    {lcu.PosTop},
	"monkeyking": {lcu.PosTop},

	"zed":         {lcu.PosMid},
	"veigar":      {lcu.PosMid},
	"annie":       {lcu.PosMid},
	"katarina":    {lcu.PosMid},
	"fizz":        {lcu.PosMid},
	"talon":       {lcu.PosMid},
	"syndra":      {lcu.PosMid},
	"orianna":     {lcu.PosMid},
	"twistedfate": {lcu.PosMid},
	"malzahar":    {lcu.PosMid},

	// Ambiguos: se resuelven por relevancia y se muestran como conjetura.
	"morgana": {lcu.PosSupport, lcu.PosMid},
	"lux":     {lcu.PosSupport, lcu.PosMid},
	"yasuo":   {lcu.PosMid, lcu.PosBot},
	"akali":   {lcu.PosMid, lcu.PosTop},
	"sylas":   {lcu.PosMid, lcu.PosTop},
	"irelia":  {lcu.PosTop, lcu.PosMid},

	// Septima tanda: los que tienen una regla propia que nadie te explica.
	"olaf":         {lcu.PosTop, lcu.PosJungle},
	"galio":        {lcu.PosMid},
	"xinzhao":      {lcu.PosJungle},
	"urgot":        {lcu.PosTop},
	"leblanc":      {lcu.PosMid},
	"vladimir":     {lcu.PosMid, lcu.PosTop},
	"fiddlesticks": {lcu.PosJungle},
	"kayle":        {lcu.PosTop},
	"ryze":         {lcu.PosMid},
	"sion":         {lcu.PosTop},
	"sivir":        {lcu.PosBot},
	"zilean":       {lcu.PosSupport},
	"singed":       {lcu.PosTop},
	"karthus":      {lcu.PosJungle, lcu.PosMid},
	"rammus":       {lcu.PosJungle},
	"anivia":       {lcu.PosMid},

	// Octava tanda: tanques, magos de apoyo y los duelistas raros.
	"drmundo":    {lcu.PosTop},
	"sona":       {lcu.PosSupport},
	"kassadin":   {lcu.PosMid},
	"gangplank":  {lcu.PosTop},
	"corki":      {lcu.PosMid},
	"karma":      {lcu.PosSupport, lcu.PosMid},
	"taric":      {lcu.PosSupport},
	"trundle":    {lcu.PosTop, lcu.PosJungle},
	"swain":      {lcu.PosSupport, lcu.PosMid},
	"maokai":     {lcu.PosSupport, lcu.PosJungle},
	"elise":      {lcu.PosJungle},
	"brand":      {lcu.PosSupport, lcu.PosMid},
	"rumble":     {lcu.PosTop},
	"cassiopeia": {lcu.PosMid},
	"skarner":    {lcu.PosJungle},

	// Novena tanda: los que cambian de forma, de postura o de regla a mitad de partida.
	"heimerdinger": {lcu.PosMid, lcu.PosTop},
	"nidalee":      {lcu.PosJungle},
	"udyr":         {lcu.PosJungle},
	"poppy":        {lcu.PosTop, lcu.PosJungle},
	"gragas":       {lcu.PosJungle, lcu.PosMid},
	"pantheon":     {lcu.PosTop, lcu.PosMid},
	"yorick":       {lcu.PosTop},
	"kennen":       {lcu.PosTop, lcu.PosMid},
	"kogmaw":       {lcu.PosBot},
	"shen":         {lcu.PosTop},
	"xerath":       {lcu.PosMid, lcu.PosSupport},
	"shyvana":      {lcu.PosJungle},
	"volibear":     {lcu.PosTop, lcu.PosJungle},
	"varus":        {lcu.PosBot},
	"viktor":       {lcu.PosMid},
	"sejuani":      {lcu.PosJungle},

	// Decima tanda: los que pelean con el terreno y con el tiempo.
	"ziggs":       {lcu.PosMid},
	"jayce":       {lcu.PosTop, lcu.PosMid},
	"lissandra":   {lcu.PosMid},
	"diana":       {lcu.PosJungle, lcu.PosMid},
	"quinn":       {lcu.PosTop},
	"aurelionsol": {lcu.PosMid},
	"zoe":         {lcu.PosMid},
	"seraphine":   {lcu.PosSupport, lcu.PosMid},
	"gnar":        {lcu.PosTop},
	"zac":         {lcu.PosJungle},
	"velkoz":      {lcu.PosMid, lcu.PosSupport},
	"taliyah":     {lcu.PosMid, lcu.PosJungle},
	"akshan":      {lcu.PosMid, lcu.PosTop},
	"belveth":     {lcu.PosJungle},
	"kindred":     {lcu.PosJungle},
	"zeri":        {lcu.PosBot},

	// Undecima tanda: los que se disfrazan, se esconden o pelean desde otro cuerpo.
	"tahmkench": {lcu.PosSupport, lcu.PosTop},
	"briar":     {lcu.PosJungle},
	"kled":      {lcu.PosTop},
	"qiyana":    {lcu.PosMid},
	"azir":      {lcu.PosMid},
	"yuumi":     {lcu.PosSupport},
	"illaoi":    {lcu.PosTop},
	"reksai":    {lcu.PosJungle},
	"ivern":     {lcu.PosJungle},
	"kalista":   {lcu.PosBot},
	"ornn":      {lcu.PosTop},
	"neeko":     {lcu.PosSupport, lcu.PosMid},
	"aphelios":  {lcu.PosBot},
	"rell":      {lcu.PosSupport},
	"vex":       {lcu.PosMid},
	"ambessa":   {lcu.PosTop, lcu.PosMid},

	// Duodecima tanda: los nuevos y los que cambian de habilidades a mitad de pelea.
	"mel":     {lcu.PosMid, lcu.PosSupport},
	"yunara":  {lcu.PosBot},
	"lillia":  {lcu.PosJungle},
	"gwen":    {lcu.PosTop},
	"renata":  {lcu.PosSupport},
	"aurora":  {lcu.PosMid, lcu.PosTop},
	"nilah":   {lcu.PosBot},
	"ksante":  {lcu.PosTop},
	"smolder": {lcu.PosBot},
	"milio":   {lcu.PosSupport},
	"hwei":    {lcu.PosMid, lcu.PosSupport},
	"naafiri": {lcu.PosMid},
}

// lanesFor devuelve los carriles posibles de un campeon, o nil si no lo
// sabemos.
func lanesFor(alias string) []lcu.Position {
	return canonicalLanes[normalizeAlias(alias)]
}

// normalizeAlias hace que la busqueda no dependa de mayusculas ni de signos.
// Los alias de la LCU vienen en una forma fija, pero una tabla escrita a mano
// no deberia romperse por una mayuscula.
func normalizeAlias(alias string) string {
	var b strings.Builder
	b.Grow(len(alias))
	for _, r := range strings.ToLower(alias) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
