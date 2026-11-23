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
