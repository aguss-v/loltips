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

	// Mid: the ones that kill you outright before you see where it came from.
	"fizz": {
		{Text: "His E leaves him up on the spear, untargetable: anything you throw then is wasted. Wait until he comes down."},
		{Text: "His ultimate is a fish that sticks to you, then the shark comes up: once marked, moving isn't enough, get away from your own team."},
	},
	"akali": {
		{Text: "Inside her smoke she can't be targeted: single-target spells miss, area spells still hit. Aim at the smoke, not at her."},
		{Text: "Her ultimate is two dashes: the first only knocks you back, the second is the execute. Surviving the first means the worst is still coming."},
	},
	"talon": {
		{Text: "His E jumps walls: there's no escape through the river or the brush, and he comes back from the side you aren't watching."},
		{On: []Relation{RelLane, RelRoamer}, Text: "On his third ability the next hit makes you bleed, and that's the big damage: count to two and leave."},
	},
	"syndra": {
		{Text: "Her E only stuns if a sphere is in the way: look at where they landed and walk clear of them."},
		{Text: "Her ultimate throws every sphere at you at once: the more are on the ground, the more it hurts. With a full floor, don't trade."},
	},
	"orianna": {
		{Text: "The ball isn't always on her: all her damage comes from wherever the ball is, so watch the ball and not Orianna."},
		{Text: "Her ultimate drags everyone toward the ball: if it's stuck on whoever engages first, you're the one who ends up grouped."},
	},
	"sylas": {
		{Text: "His ultimate steals one of yours: your team's best ultimate is also his, so count on it before you fight."},
		{Text: "His W heals him every time it lands: dragging the fight out leaves him healthier than he started, not weaker."},
	},
	"twistedfate": {
		{On: []Relation{RelLane, RelRoamer}, Text: "His W is three cards and the yellow one stuns: you can see the colour before it hits, so you know whether to step up."},
		{Text: "From level 6 his ultimate reveals everyone and teleports him: when he vanishes off the map, whoever is alone is the one who dies."},
	},
	"malzahar": {
		{Text: "His ultimate suppresses you: no movement, no items, no flash. Only a cleanse or killing him cuts it short."},
		{Text: "His passive is a shield that makes him immune to crowd control when he hasn't taken damage recently: hooking him cold doesn't work, break it first."},
	},

	// Jungle: the ones who show up while you aren't looking.
	"khazix": {
		{Text: "He hits far harder on whoever is isolated: walking apart from your team is what invites him, not low health."},
		{Text: "His ultimate turns him invisible several times in one fight, not once: a control ward is worth more than a damage item."},
	},
	"vi": {
		{Text: "Her Q charges before it fires and the longer she holds it the further it goes: that charge is your warning, and any minion in the way stops it."},
		{Text: "Her ultimate can't be dodged or blocked: it follows you until it lands. The only answer is not being in range when she casts it."},
	},
	"nocturne": {
		{Text: "His E fears you if you don't get away before it ends: the moment it sticks, run first and fight later."},
		{Text: "His ultimate blacks out everyone's screen and then he jumps on one of you: when it goes dark, group up before he lands."},
	},
	"rengar": {
		{Text: "From a bush he leaps on you with a basic attack: any unwarded brush on his half of the map is an ambush waiting."},
		{Text: "His ultimate camouflages him and marks you: once you see the hunting warning, stop walking alone until it runs out."},
	},
	"kayn": {
		{Text: "His E lets him walk through walls: there is no safe escape route, and the gank comes in where there is no entrance."},
		{Text: "His ultimate hides him inside you and makes him untouchable for a few seconds: use that time to get help, because he comes out with everything at once."},
	},
	"graves": {
		{Text: "He has limited ammo and reloads between volleys: the time to step up is while he reloads, not while he shoots."},
		{Text: "His smoke blinds you from the inside: stuck in the cloud you won't see him even right next to you. Leave the cloud before fighting."},
	},
	"jarvaniv": {
		{Text: "His combo is the flag and then the Q: if you see the flag land, he is about to fly to it. Walk away from the flag."},
		{Text: "His ultimate raises walls around you: flash or a dash gets you out, walking does not."},
	},
	"nunu": {
		{Text: "His snowball grows and speeds up as it rolls, and it knocks you up: if you see it pick up speed from far away, move now."},
		{Text: "His ultimate is a long channel and all the damage lands at the end: you have that whole time to leave the circle or interrupt him."},
	},

	// Top: the duelists, where one bad call costs the whole lane.
	"fiora": {
		{Text: "Her W blocks everything while it lasts, and if it blocks a stun it stuns you instead: when you see the sword come up, hold your important ability."},
		{Text: "Her ultimate marks four points around you: standing still hands them over. Moving and turning is the only thing that slows her down."},
	},
	"camille": {
		{Text: "Her E bounces off a wall and knocks you up: next to walls is where she is strongest, in open ground she has no way in."},
		{Text: "Her ultimate locks you alone with her and you can't leave by walking or flashing: what saves you is your team arriving."},
	},
	"irelia": {
		{On: []Relation{RelLane, RelLaner}, Text: "Her Q resets on every kill: with a low minion wave she chains dashes all the way to you. Don't let her stand near wounded minions."},
		{Text: "Her E is two blades and the stun is where they cross, not where she throws them: step out of the middle, not off the line."},
	},
	"mordekaiser": {
		{Text: "His ultimate takes you to a separate 1v1 for several seconds: nobody can help you in there, so the fight is decided before he casts it."},
		{Text: "His E drags you toward him: standing away from the group isn't enough if you're still inside the range."},
	},
	"sett": {
		{Text: "His W gives back the damage you dealt him: the harder you hit him, the harder it hits. After a long trade, leave the cone."},
		{Text: "His E pulls in whoever is on each side of him and only then stuns: all on one side and it just slows. Don't surround him."},
	},
	"riven": {
		{Text: "Her Q is three hits and the third knocks back: after that third one she has a gap, and that's your moment to answer."},
		{Text: "Her ultimate grows the sword and adds a ranged slash: with the blade lit, her range is no longer the one you were measuring."},
	},
	"nasus": {
		{On: []Relation{RelLane, RelLaner}, Text: "His Q grows with every minion he finishes with it and that never goes back: denying him minions early is worth more than killing him."},
		{Text: "His W leaves you with almost no attack or movement speed: you don't walk away from that, you need flash or a dash ready."},
	},
	"tryndamere": {
		{Text: "His ultimate makes him unable to die for a few seconds: hitting him then is wasted time. Walk away or slow him until it runs out."},
		{Text: "His fury bar is his crit chance: full, every hit lands double. Check the bar before you trade."},
	},

	// Bot and support: the 2v2 that decides the next half hour.
	"missfortune": {
		{On: []Relation{RelLane, RelPartner}, Text: "Her Q hits the target in front and then whoever is behind them: don't line up behind a minion or behind your support."},
		{Text: "Her ultimate is a channelled cone: any crowd control cuts it, and stepping out sideways works too. Running straight back is the one thing that doesn't."},
	},
	"lucian": {
		{Text: "Every ability he casts makes his next attack a double shot: the damage is in the hits between abilities, not in the combo."},
		{On: []Relation{RelLane, RelPartner}, Text: "If his support locks you down, everything of his gets stronger: the 2v2 is the danger, alone he has no way to kill you."},
	},
	"samira": {
		{Text: "Her W destroys projectiles around her: throwing abilities from range while the sword is spinning is wasting them."},
		{Text: "Her ultimate needs a maxed combo and her standing on top of you: don't let her chain hits, and once it's up, leave the circle."},
	},
	"xayah": {
		{Text: "The feathers on the ground are the danger: her E calls them back and roots whoever is in the way. Don't walk across where she threw everything."},
		{Text: "Her ultimate lifts her up and makes her untargetable for a moment: anything you throw then is lost."},
	},
	"tristana": {
		{On: []Relation{RelLane, RelPartner}, Text: "Her range grows every level: the distance where you were safe stops being safe on its own, without her doing anything."},
		{Text: "Her combo is jump, bomb and knockback, and the bomb goes off by itself after a few seconds: once it's on you, move away from your team."},
	},
	"janna": {
		{Text: "Her ultimate pushes everyone out and heals: it undoes your team's engage. Go in with someone who can interrupt her."},
		{Text: "Her Q charges while she holds it: the longer she holds, the further it flies and the higher it throws you. If you see her charging, don't walk at her."},
	},
	"zyra": {
		{Text: "The seeds on the ground are the warning: one of her abilities near a seed turns it into a plant. Stepping on them kills them."},
		{Text: "Her ultimate pushes first and only knocks up at the end: there are a few seconds between the two to get out."},
	},
	"bard": {
		{Text: "His Q only stuns if it pushes you into a wall or into one of your own: in open ground it just slows you."},
		{Text: "His ultimate freezes everything it covers, your team included: if it lands on you it isn't to save you. Leave the circle or wait it out."},
	},
}
