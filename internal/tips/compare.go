package tips

// comparative genera los tips que salen de comparar tu campeon con el enemigo,
// en vez de estar escritos a mano para ese par.
//
// Es la capa 1.5 del ADR 0012: las fichas escritas a mano siguen primero,
// porque son mas especificas; esto agrega el "como jugarle" que se puede
// derivar de los atributos y que seria imposible escribir par por par.
//
// Cada regla se saltea sola si falta el dato, asi que un campeon sin atributos
// no produce consejos inventados: produce menos consejos.
// covered son las amenazas que las fichas escritas a mano de ese campeon ya
// explicaron, para no decir dos veces lo mismo.
func comparative(lang Lang, mine, theirs Attrs, relation Relation, covered Kit) []string {
	var out []string
	add := func(id msgID) { out = append(out, message(lang, id)) }

	pending := theirs.Kit & ^covered

	// 1. Lo que te mata. Una sola, de la mas especifica a la mas generica: tres
	//    lineas diciendo "esquiva su CC" no son tres consejos.
	switch {
	case pending&KitRoot != 0:
		add(msgDodgeRoot)
	case pending&KitHook != 0:
		add(msgDodgeHook)
	case pending&KitStun != 0:
		add(msgDodgeStun)
	}

	// 2. Si no te podes escapar de un inicio, eso manda sobre cualquier plan.
	if mine.known() && mine.Mobility == MobLow && pending&KitEngage != 0 {
		add(msgNoEscape)
	}

	// Las comparaciones de carril solo tienen sentido contra alguien con quien
	// compartis el carril: que el jungla enemigo sea lento no cambia como
	// farmeas.
	if !mine.known() || !theirs.known() || (relation != RelLane && relation != RelPartner) {
		return out
	}

	// 3. El plan: donde tenes ventaja.
	if theirs.Mobility == MobLow && mine.Mobility >= MobMedium {
		add(msgPressureImmobile)
	}
	if theirs.Reach == ReachLong && (mine.Reach == ReachMelee || mine.Reach == ReachShort) {
		add(msgOutranged)
	}

	// 4. El reloj: cuando conviene pelear.
	switch {
	case theirs.Spike == SpikeEarly && mine.Spike == SpikeLate:
		add(msgSurviveEarly)
	case theirs.Spike == SpikeLate && mine.Spike == SpikeEarly:
		add(msgPunishLate)
	}

	return out
}
