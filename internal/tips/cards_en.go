package tips

// cardsEN is the English card base, keyed by Riot's alias in lowercase.
//
// It must stay in sync with cardsES: same champions, same number of cards per
// champion, same relations. There is a test that fails otherwise.
//
// When adding a card, two rules: say what to do rather than what the ability
// does, and keep it true across patches.
var cardsEN = map[string][]Threat{
	"nami": {
		{Text: "Her bubble is slow and you dodge it by walking sideways: it's the only thing that lets her kill you, the rest is healing."},
		{On: []Relation{RelPartner, RelLane}, Text: "Her E makes the ally she touches slow you with every hit: the danger is the one next to her, not her."},
	},
	"senna": {
		{Text: "Her W roots and travels an absurd distance: if it catches you standing still, the whole team's damage follows."},
		{Text: "Her E makes her and anyone near her hard to see: if the bot lane disappears, check the map before you push."},
	},
	"braum": {
		{Text: "His E intercepts projectiles and destroys them: with the shield up, throwing abilities at him from range is wasting them."},
		{On: []Relation{RelPartner, RelLane}, Text: "His hits stack a mark and stun you when it completes: after two, step out of his range."},
	},
	"alistar": {
		{Text: "His combo is W and Q almost at once: he knocks you back and then up. If he's next to you, you're already in range."},
		{Text: "His ultimate clears all crowd control off him and cuts the damage he takes: while it's up, killing him isn't the plan."},
	},
	"viego": {
		{Text: "If he kills someone he takes over their body and uses their abilities: one of your team dying mid-fight makes him stronger."},
		{Text: "His stun has to be charged, and the longer he charges the further it reaches: that charge time is your warning to move."},
	},
	"hecarim": {
		{Text: "The more speed he has, the harder he hits: if you see him coming in fast, he's not just arriving quickly, he's hitting harder."},
		{Text: "His E lets him go through units and knock you back: standing behind the minions doesn't stop him."},
	},
	"jhin": {
		{On: []Relation{RelLane, RelPartner}, Text: "He has four bullets and then reloads: count the shots, because while he reloads he can't defend himself."},
		{Text: "His E is an invisible trap that slows you when you step on it: don't walk into brush blind, especially on low health."},
	},
	"soraka": {
		{Text: "Her E silences you while you're inside it and roots you when it ends: leave the zone the moment you see it on the ground."},
		{Text: "She heals the whole team with her ultimate: to kill anyone you either kill her first or cut the healing."},
	},
	"ahri": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Her charm is what lets her kill you: it's a straight skillshot and anything in between blocks it. Without it she has no way in."},
		{Text: "Her ultimate is three dashes in a row: don't chase her thinking she's out of escapes."},
	},
	"yone": {
		{On: []Relation{RelLane}, Text: "His E snaps him back to where he cast it: once his spirit leaves his body, the fight is decided there, not where you see him."},
		{Text: "His ultimate puts him behind the last champion in a line and drags everyone in: don't walk lined up."},
	},
	"ezreal": {
		{On: []Relation{RelLane, RelPartner}, Text: "His Q lowers all his cooldowns when it hits: dodging it isn't just avoiding damage, it's leaving him without his blink."},
		{Text: "He has a short blink up almost always: to kill him you cut his exit first, you don't chase him after."},
	},
	"kaisa": {
		{Text: "Crowd control from her allies stacks her passive: if something locks you down, the damage that follows is much worse."},
		{Text: "Her ultimate brings her onto you from far away: being far doesn't protect you once she has marked you."},
	},
	"lulu": {
		{Text: "Her W turns you into a critter with no attacks and no abilities: if you're going in, count on being switched off for a few seconds."},
		{Text: "Her ultimate gives health to whoever you were about to kill and knocks you up: that target lasts longer than the bar shows."},
	},
	"jax": {
		{On: []Relation{RelLane}, Text: "His E makes him dodge basic attacks: auto-attacking him while it's up is handing him the trade."},
		{On: []Relation{RelLane, RelJungle}, Text: "His jump needs a unit to land on: away from minions and with nothing in the brush, he has no way in."},
	},
	"aatrox": {
		{On: []Relation{RelLane}, Text: "His W drags you back if you don't leave the marked area: the moment it catches you, walking out is the first thing to do."},
		{On: []Relation{RelLane}, Text: "He heals by hitting champions: long trades with him are healing him, and grievous wounds is what stops that."},
	},
	"masteryi": {
		{Text: "His Q makes him untargetable while it travels: save your stun for when he lands, not for when he jumps."},
		{Text: "His ultimate makes him immune to slows: slowing him down does nothing, you need a stun or a root."},
	},
	"blitzcrank": {
		{On: bot, Text: "Don't stand in the open: his grab starts nearly every kill he gets. Keep minions or a wall in between."},
		{On: bot, Text: "If he lands the grab you're already in range of his whole combo: don't take that 2v2, walk away."},
	},
	"thresh": {
		{On: bot, Text: "His hook is dodged sideways, but watch what follows: it drags you back toward him."},
		{On: bot, Text: "His lantern can save the ADC from a dive: don't count the kill until he's far away."},
	},
	"leona": {
		{On: bot, Text: "Her all-in starts with the stun. From level 2 on, that's the most dangerous moment in lane."},
	},
	"nautilus": {
		{On: bot, Text: "Anything blocks his hook, even a minion: don't dodge it, body-block it."},
	},
	"pyke": {
		{Text: "His ultimate executes: at low health you're not in danger, you're dead. Go back earlier than feels right."},
		{On: bot, Text: "He's a support who walks the river: if he leaves lane, he isn't farming."},
	},
	"rakan": {
		{On: bot, Text: "His engage is ranged and returns on its own: pushing him away doesn't leave him exposed."},
	},
	"morgana": {
		{On: bot, Text: "Her shield blocks the next CC: don't spend your key ability straight into it."},
	},
	"lux": {
		{On: bot, Text: "If her first ability lands, the whole combo follows: don't walk in a straight line."},
	},

	"leesin": {
		{On: []Relation{RelJungle}, Text: "He can gank from level 3 and travels through walls: watch the lane's flanks early."},
		{On: []Relation{RelJungle}, Text: "If his first shot misses he loses most of the combo. Moving sideways is the whole difference."},
	},
	"evelynn": {
		{On: []Relation{RelJungle}, Text: "From level 6 she's invisible until she's on top of you. Control ward, and don't walk alone."},
	},
	"amumu": {
		{On: []Relation{RelJungle}, Text: "His engage is ranged and pulls him to you: standing against a wall makes it easier for him."},
	},
	"warwick": {
		{On: []Relation{RelJungle}, Text: "He senses low health and runs faster at you: on a low health bar you aren't safe even far away."},
	},

	"caitlyn": {
		{On: bot, Text: "She has the longest range in lane: you won't win a straight trade head-on."},
		{On: bot, Text: "Watch where you step: standing on one of her traps makes the follow-up hurt far more."},
	},
	"draven": {
		{On: bot, Text: "He's very strong early, especially levels 2 and 3. Play it safe until that passes."},
		{On: bot, Text: "Without catching his axes he loses half his damage: fight him when the catch makes him move badly."},
	},
	"jinx": {
		{On: bot, Text: "A kill nearby makes her unstoppable for a while: don't fight next to her right after she kills someone."},
	},
	"ashe": {
		{On: bot, Text: "Her ultimate stuns from off-screen and starts a gank: don't stand still on low health."},
	},
	"twitch": {
		{On: bot, Text: "He goes invisible to get close: a control ward in the obvious spot ruins the plan."},
	},

	"darius": {
		{On: []Relation{RelLane}, Text: "His bleed stacks: at five stacks the damage is brutal. Hit and step out, don't fight long."},
		{On: []Relation{RelLane}, Text: "His pull drags you to him: once it lands you're in range of everything he has."},
	},
	"garen": {
		{On: []Relation{RelLane}, Text: "His opener silences: if it hits, you can't use anything for a few seconds."},
		{On: []Relation{RelLane}, Text: "His ultimate executes at low health: don't stay in lane assuming it won't reach you."},
	},
	"malphite": {
		{On: []Relation{RelLane, RelRoamer}, Text: "From level 6 his ultimate starts fights with no warning: don't group up in a line."},
		{On: []Relation{RelLane, RelJungle}, Text: "His ultimate IS the fight, not the start of a combo: dodge it, or make him spend it on one person, and he has nothing left."},
		{On: []Relation{RelLane}, Text: "His Q steals your movement speed: once it hits you won't walk away. Fight before he throws it, or while it's on cooldown."},
	},
	"renekton": {
		{On: []Relation{RelLane}, Text: "His stun is W, and it hits much harder on a full fury bar: with high fury don't trade, wait until he spends it."},
		{On: []Relation{RelLane}, Text: "He goes in and out with E, which is two halves: if he used the first one to reach you, he has no exit left. That's your window."},
	},
	"shaco": {
		{Text: "His boxes don't kill you: they make you run. The fear is what lets him kill you, so walking into the dark on low health is the mistake."},
		{Text: "The hit he comes out of stealth with is a guaranteed crit, and he hits harder from behind. Don't fight him alone or turn your back."},
	},
	"ekko": {
		{Text: "His W doesn't stun on its own: it stuns when he steps into the circle. If you see the zone, leave before he gets there, not after."},
		{Text: "His ultimate makes him untargetable and returns him, healed, to where he was seconds ago: if he vanishes, don't chase."},
	},
	"teemo": {
		{On: []Relation{RelLane}, Text: "His blind takes away your basic attacks: if you live on attacking, that's the problem, not the damage."},
		{On: []Relation{RelLane, RelLaner}, Text: "His mushrooms are invisible: a control ward in lane saves you deaths."},
	},
	"chogath": {
		{On: []Relation{RelLane}, Text: "His ultimate executes and a shield won't stop it: at low health don't step up, even if you win the 1v1."},
	},

	"zed": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Level 6 is the jump: his ultimate plus the combo kills outright. Be careful when you don't know where he is."},
	},
	"yasuo": {
		{On: []Relation{RelLane, RelLaner, RelPartner}, Text: "His wall blocks anything that flies: don't throw ranged abilities into it."},
	},
	"veigar": {
		{On: []Relation{RelLane, RelRoamer}, Text: "His cage only stuns on the edge: once you're inside, leaving the wrong way is death."},
	},
	"annie": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Every fourth ability makes her next hit stun: check that counter before stepping up."},
	},
	"katarina": {
		{On: []Relation{RelLane, RelRoamer}, Text: "She heals off every nearby death: don't fight around her as a group while she's alive."},
	},
	"monkeyking": {
		{On: []Relation{RelLane}, Text: "He leaves a clone to fool you: if he seems to stand still, that probably isn't him."},
	},
}
