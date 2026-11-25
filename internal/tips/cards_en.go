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
		{Text: "His ultimate ends in a shockwave that fears, and the longer he charged the longer it lasts: if he comes from far, the fear is long."},
		{Text: "The faster he's moving the harder he hits: if you see him arrive at speed, it's not just that he arrives fast."},
		{Text: "His E lets him go through units and knock you back: standing among minions doesn't stop him."},
	},
	"jhin": {
		{Text: "His W roots you if one of his allies hit you recently: after taking something from the support, the next long shot pins you."},
		{Text: "He has four bullets and then reloads: count the shots, because while he reloads he can't defend himself."},
		{Text: "His E is an invisible trap that slows you when you step on it: don't walk into brush blind, especially at low health."},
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
		{Text: "Her ultimate only jumps to someone marked, and her W marks you from very far: once the W hits you, she can land on you from off screen."},
		{Text: "Crowd control from her allies marks you too: if their support catches you, her jump is already available."},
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
		{Text: "His Q only knocks you up if the tip hits you: stood close to him, the same swing doesn't lift you."},
		{Text: "His W pulls you back if you don't leave the marked zone: once it hits, the first thing to do is walk out."},
		{Text: "He heals off hitting champions: trading long with him is healing him, and healing cuts are what stop him."},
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
		{Text: "Her all-in starts with the stun. From level 2 that's the most dangerous moment of the lane."},
		{Text: "Her ultimate only stuns in the center: at the edge it just slows, so one step out changes the fight."},
		{Text: "Her E brings her to you and roots you: being far isn't enough once she's thrown it."},
	},
	"nautilus": {
		{On: bot, Text: "Anything blocks his hook, even a minion: don't dodge it, body-block it."},
	},
	"pyke": {
		{Text: "His ultimate executes: at low health you're not in danger, you're dead. Go back sooner than feels right."},
		{Text: "His E leaves a ghost that travels back to him and stuns: the danger isn't the dash, it's what comes back."},
		{Text: "He's a support who walks the river: if he disappears from lane, he isn't farming."},
	},
	"rakan": {
		{On: bot, Text: "His engage is ranged and returns on its own: pushing him away doesn't leave him exposed."},
	},
	"morgana": {
		{Text: "Her ultimate chains you and, if you don't get away in time, stuns everyone still tied: breaking the chain means walking far."},
		{Text: "Her Q roots for a very long time and is a straight skillshot: with that on you, the rest of the combo is free."},
		{Text: "Her shield blocks the next piece of crowd control: don't spend your key ability straight into it."},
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
		{Text: "His ultimate suppresses you for several seconds while he hits you and heals off it: you can't answer anything until it ends."},
		{Text: "His E ends in a howl that fears: if you see him tanking hits doing nothing, the fear is what's coming."},
		{Text: "He senses you at low health and runs faster toward you: with a low bar you're not safe even far away."},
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
		{Text: "Her ultimate crosses half the screen and hits harder the less health you have: with a low bar, being far away doesn't make you safe."},
		{Text: "Her ground traps root you when you step on them: in a fight near her, watch where you walk."},
		{Text: "A nearby takedown speeds her up and it doesn't stop: don't fight beside her right after she gets a kill."},
	},
	"ashe": {
		{On: bot, Text: "Her ultimate stuns from off-screen and starts a gank: don't stand still on low health."},
	},
	"twitch": {
		{On: bot, Text: "He goes invisible to get close: a control ward in the obvious spot ruins the plan."},
	},

	"darius": {
		{Text: "His ultimate hits harder for every bleed stack on you, and resets if it kills: at five stacks he executes you from far more health than you'd think."},
		{Text: "His Q does the big damage with the blade: stand close and the handle hits for much less and adds no bleed stack."},
		{Text: "His pull drags you to him: once he grabs you, you're in range of everything he has."},
	},
	"garen": {
		{Text: "His first hit silences: if it lands, you can't use anything for a few seconds."},
		{Text: "His Q clears slows off him and speeds him up: slowing him to escape doesn't work, that's exactly what he uses it for."},
		{Text: "His ultimate executes at low health: don't stay in lane thinking he can't reach you."},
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
		{Text: "His ultimate marks you and a few seconds later repeats part of everything he hit you with: that wait is to get out or shield, not to fight."},
		{Text: "Level 6 is the jump: his ultimate plus the combo kills outright. Be careful when you don't know where he is."},
	},
	"yasuo": {
		{Text: "His ultimate can only be cast on someone who is airborne: if nobody knocks you up, he doesn't have it."},
		{Text: "His third Q throws a ranged tornado that knocks up: once you see him with both stacks, don't stand in a line."},
		{Text: "His wall blocks anything that flies: don't throw ranged abilities into the wall."},
	},
	"veigar": {
		{On: []Relation{RelLane, RelRoamer}, Text: "His cage only stuns on the edge: once you're inside, leaving the wrong way is death."},
	},
	"annie": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Every fourth ability makes her next hit stun: check that counter before stepping up."},
	},
	"katarina": {
		{Text: "Her ultimate is a channel: any stun or root cuts it. That's the window where the fight is decided."},
		{Text: "She jumps to her daggers: the dagger on the ground is where she's coming in from, not where she is now."},
		{Text: "She heals on every nearby takedown: don't fight around her as a group while she's alive."},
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
		{Text: "His ultimate takes you to a separate 1v1 and steals part of your stats while it lasts: in there you're weaker, and nobody can help you."},
		{Text: "His E drags you toward him: being away from the group isn't enough if you're still in range."},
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

	// Septima tanda: los que tienen una regla propia que nadie te explica.
	"olaf": {
		{Text: "His ultimate makes him immune to crowd control: while it's up, stunning or slowing him does not exist. Either you run or you out-damage him."},
		{Text: "The lower his health, the faster he hits and the more he heals: leaving him low and fighting on is how you lose the trade."},
	},
	"galio": {
		{Text: "His ultimate teleports him to an ally and lands knocking everyone up: if one of them engages alone and confident, Galio is already on the way."},
		{Text: "When he drops his W he taunts you into attacking him: stand close as it ends and you lose control for a few seconds."},
	},
	"xinzhao": {
		{Text: "His third hit in a row knocks you up: count two and step out of range before the third."},
		{Text: "His ultimate shoves everyone out except the one he marked: do not surround him, he splits you off from his target."},
	},
	"urgot": {
		{Text: "His ultimate hooks you and, if you are low, drags you in and executes you: on a low bar, backing off is not enough, you have to be out of range first."},
		{Text: "His E charges and throws you behind him: standing between him and your tower is exactly where you do not want to be."},
	},
	"leblanc": {
		{Text: "Below 40% health she leaves a clone and goes invisible for a second: whoever you keep hitting may not be her."},
		{Text: "Her E chains you and only roots a second and a half later: that time is for walking out and breaking it, not for fighting."},
	},
	"vladimir": {
		{Text: "His W sinks him into blood and makes him untargetable for two seconds: anything you throw then is lost, and that is how he dodges ultimates."},
		{Text: "He heals off every Q, minions included: in lane you do not beat him by trading, you beat him by denying the hits."},
	},
	"fiddlesticks": {
		{Text: "His Q fears you, and it lasts longer if he came in unseen: the unwarded brush on his half of the map is where the fight starts."},
		{Text: "His trinket is a fake scarecrow: what looks like a Fiddlesticks standing still in a bush may be the dummy."},
	},
	"kayle": {
		{Text: "Her ultimate makes an ally invulnerable: if she casts it on whoever you were killing, leave and step out, those seconds cannot be fought."},
		{Text: "She gains range and damage with every level: the time to fight her is early, and every minute makes it worse for you."},
	},
	"ryze": {
		{Text: "His W only roots if his E hit you first: once the orb lands on you, the cage is next."},
		{Text: "His ultimate opens a portal that moves his whole team: people can arrive from across the map, do not count only who you see."},
	},
	"sion": {
		{Text: "When he dies he revives for a few seconds hitting very fast: the fight is not over when he drops, back off instead of staying to finish him."},
		{Text: "His Q charges before it lands and, fully charged, knocks you up: the longer you watch him charge, the worse standing still gets."},
	},
	"sivir": {
		{Text: "Her E blocks the next ability you throw at her outright: if the shield is up, do not spend your engage on it."},
		{Text: "Her ultimate speeds up her whole team: once it is on, walking away stops being an option."},
	},
	"zilean": {
		{Text: "His ultimate revives an ally where they died: killing whoever carries it is pointless unless you can kill them twice."},
		{Text: "His bomb sticks and goes off three seconds later: once it is on you, move away from your team instead of waiting to see."},
	},
	"singed": {
		{Text: "His poison is a trail he leaves while walking: chasing him means running inside it. Cut him off or let him go."},
		{Text: "His E picks you up and throws you behind him: while you chase, that leaves you on his tower's side with no way out."},
	},
	"karthus": {
		{Text: "His ultimate hits your whole team wherever they are: on low health you are not safe even walking back to base."},
		{Text: "When he dies he keeps casting for a few seconds: do not celebrate or walk in until the ghost fades."},
	},
	"rammus": {
		{Text: "His W returns damage to whoever hits him: the faster you attack, the harder he hits back. With the shell up, he is not the one to hit."},
		{Text: "His E taunts you into attacking him: stand next to him when he uses it and you will walk at him whether you want to or not."},
	},
	"anivia": {
		{Text: "When you kill her she turns into an egg: if you do not break the egg, she comes back at full health. The fight is not over."},
		{Text: "Her ice wall cuts off the path wherever she likes: before you commit, look at how you planned to leave."},
	},

	// Octava tanda: tanques, magos de apoyo y los duelistas raros.
	"drmundo": {
		{Text: "His passive eats the first crowd control and nothing happens: if the plan is to stun him, the first one is wasted. The second is the one that counts."},
		{Text: "His ultimate heals a huge chunk at once and keeps healing: getting him to half health is not having him beaten."},
	},
	"sona": {
		{Text: "Her ultimate stuns everyone in a line and makes them dance: it is the only thing that makes her dangerous. Don't walk at her in a row."},
		{Text: "She has no escape of any kind: catch her out of position and she can't get away."},
	},
	"kassadin": {
		{Text: "His ultimate blinks him in and he can repeat it every few seconds: walking away does not work, you have to slow him down."},
		{Text: "His passive cuts the magic damage he takes: if you deal magic, your window is early and then it closes."},
	},
	"gangplank": {
		{Text: "His barrels chain: one sets off the next. Breaking the first one you see cuts the whole chain."},
		{Text: "His W cleanses crowd control and heals him: stunning him and waiting is not enough, he eats it in one bite."},
	},
	"corki": {
		{Text: "He stockpiles missiles over time and can fire his ultimate several times in a row: his ranged damage does not run out like other people's."},
		{Text: "His W flies him over walls and leaves fire behind: don't count the wall as an escape."},
	},
	"karma": {
		{Text: "Her W tethers you and roots you if you don't break the link in time: distance breaks it, and you have a few seconds to get it."},
		{Text: "Her Mantra empowers her next ability: when the aura lights up, whatever comes next hits or shields twice as hard."},
	},
	"taric": {
		{Text: "His ultimate makes his whole team invulnerable, and it takes a few seconds to go off: when you see the golden glow, hold your combo and wait."},
		{Text: "His E stuns after a short delay and you can see it coming: the stun lands where he aims, not where he is standing."},
	},
	"trundle": {
		{Text: "His E raises an ice pillar in the middle of the path and he uses it to cut off your escape: don't run down a narrow corridor."},
		{Text: "His ultimate steals health and resistances from its target: it leaves your tank soft exactly when they engage."},
	},
	"swain": {
		{Text: "His E goes out and comes back: the way out does nothing, the way back roots. Dodging the first half still leaves the other one."},
		{Text: "His ultimate heals him off everyone nearby: fighting him surrounded feeds him. Either pull him out or step away."},
	},
	"maokai": {
		{Text: "His W makes him untargetable while it travels and roots you on arrival: once it is out, dodging is not an option."},
		{Text: "His saplings in the brush are vision and damage: walking into his bush without clearing it announces you."},
	},
	"elise": {
		{Text: "Her human-form E stuns and starts everything: dodge the cocoon and the whole combo falls apart."},
		{Text: "She swaps between human and spider: at range it's the cocoon, up close she hits harder the lower you are. Low health makes the spider worse."},
	},
	"brand": {
		{Text: "His Q only stuns if you are already burning: the first ability lights you, the second stuns. Leave after the first one."},
		{Text: "His ultimate bounces between whoever is close and hits harder each bounce: spreading out is what puts it out."},
	},
	"vayne": {
		{Text: "Every third hit of hers on you scales with your maximum health: taking two and staying there is exactly what not to do."},
		{Text: "Her E knocks you back and stuns you if you hit a wall: fight her away from walls, never against one."},
	},
	"rumble": {
		{Text: "His heat bar is the warning: in the red everything hits harder, then he overheats and can't cast for a while. That while is yours."},
		{Text: "His ultimate is a long line of fire that cuts off the path: don't walk through it, go around."},
	},
	"cassiopeia": {
		{Text: "Her W leaves clouds on the ground that take away your flash and dashes while you stand in them: look at the floor before you escape."},
		{Text: "Her ultimate only stuns those facing her: turning your back and running leaves you slowed, not stunned."},
	},
	"skarner": {
		{Text: "His ultimate suppresses you and drags you along: there is nothing to do while it lasts, and it takes you right to his team."},
		{Text: "His E charges through terrain and slams you into the next wall: hugging a wall is where it hurts most."},
	},

	// Novena tanda: los que cambian de forma, de postura o de regla a mitad de partida.
	"heimerdinger": {
		{Text: "His turrets are the lane: fighting him between all three is a 4v1. Either break them first or wait for them to fall."},
		{Text: "His E only stuns on a direct hit; clipping you barely slows. Dodge the grenade sideways, not backwards."},
	},
	"nidalee": {
		{Text: "Her spear hits harder the further it travels: being close is safer than being far, the opposite of what it looks like."},
		{Text: "In cougar form she finishes whoever is low: on a low bar, distance doesn't save you, she leaps."},
	},
	"udyr": {
		{Text: "His E stuns on the first hit against each person: it isn't one stun per fight, it's one per head."},
		{Text: "He swaps stances constantly and each does something different: watch him, not the ability bar, to know what's coming."},
	},
	"poppy": {
		{Text: "Her E shoves you and stuns if you hit a wall: next to walls that shove is worth double."},
		{Text: "Her ultimate is a charged hammer blow that sends whoever it catches miles away: if you see her charging, get off the line."},
	},
	"gragas": {
		{Text: "His barrel explodes when he decides, not when it lands: standing next to it to see what happens is the mistake."},
		{Text: "His E charges in and stuns everyone he hits: the combo is barrel then body slam, in that order."},
	},
	"pantheon": {
		{Text: "His E makes him invulnerable to everything coming from the front: hitting him head-on while the shield is up throws your combo away."},
		{Text: "His W leaps and stuns, and it opens everything else: without that stun on you, his damage is dodgeable."},
	},
	"yorick": {
		{Text: "His W is a cage of walls around you: you break it by hitting it, but until then you don't leave. Break it instead of running."},
		{Text: "He fights with summoned ghouls: killing those first takes away half his damage."},
	},
	"kennen": {
		{Text: "Every ability of his leaves a mark and the third one stuns: count two and step out of his range."},
		{Text: "His ultimate stuns everyone near him for its whole duration: once he jumps in, the problem is staying grouped."},
	},
	"kogmaw": {
		{Text: "When you kill him he explodes four seconds later: finishing him and standing on the corpse is how you die for free."},
		{Text: "His W gives him huge range for a while: once it's on, the distance you were measuring stops being true."},
	},
	"shen": {
		{Text: "His ultimate teleports him to any ally and shields them: the 1v1 you thought you had won stops being one with no warning."},
		{Text: "His W blocks basic attacks for anyone standing in his sword's zone: inside that circle, auto-attacking is wasted."},
	},
	"xerath": {
		{Text: "His ultimate roots him in place firing from miles away: while he channels he can't move, and that's the moment to go in."},
		{Text: "His W hits hardest in the middle: if you land inside, leave by the nearest edge, not the way you came in."},
	},
	"shyvana": {
		{Text: "Her ultimate turns her into a dragon and shoves everyone she flies through: she comes in from wherever you aren't looking."},
		{Text: "She stacks defences off every big thing she kills: the more freely she farms, the harder she is to kill."},
	},
	"volibear": {
		{Text: "His Q speeds him toward you and stuns the first person he reaches: running in a straight line gives him exactly what he wants."},
		{Text: "His ultimate shuts down nearby towers for a while: when he lands, the tower stops protecting you."},
	},
	"varus": {
		{Text: "His ultimate roots and spreads to whoever is nearby: if it catches one of you while you're grouped, everyone goes down."},
		{Text: "His Q charges up: the longer he holds it, the further it reaches and the harder it hits. Seeing him stand still aiming is your cue to move."},
	},
	"viktor": {
		{Text: "His W is a field that slows you and stuns if you stay inside: getting out matters more than landing another hit."},
		{Text: "He upgrades his abilities one at a time as he farms: the ability you were dodging early does something else later."},
	},
	"sejuani": {
		{Text: "Out of combat she wears frost armor that makes her immune to slows: you have to break it first, and you break it by hitting her."},
		{Text: "Her hits stack frost and her E only stuns at full stacks: that counter is how long you have to get away."},
	},

	// Decima tanda: los que pelean con el terreno y con el tiempo.
	"ziggs": {
		{Text: "His mines stay on the ground and slow you when you step on them: escaping across where he already threw is how you finish dying."},
		{Text: "His ultimate arrives from off screen: on low health, hanging around his lane is giving the kill away."},
	},
	"jayce": {
		{Text: "He swaps between hammer and cannon: at range the cannon pokes you, up close the hammer knocks you back. The range you measured changes in a second."},
		{Text: "His gate speeds up and empowers the shot that passes through it: if you see the arc on the ground, whatever comes through hits harder."},
	},
	"lissandra": {
		{Text: "She can cast her ultimate on herself: she becomes untargetable and heals for a few seconds. Don't spend your combo on the ice."},
		{Text: "Her E teleports her to the claw she threw: if you see the claw coming, she can appear right there."},
	},
	"diana": {
		{Text: "Her ultimate pulls in everyone nearby and then detonates: being grouped when she jumps is what makes her strong."},
		{Text: "Her E has no cooldown if her Q marked you first: dodging the Q is what takes away the dash."},
	},
	"quinn": {
		{Text: "Her Q blinds you and takes away your basic attacks for a while: if you live off auto-attacks, that's the problem, not her damage."},
		{Text: "Her ultimate gives her huge speed across the map: she shows up in another lane without you seeing her travel."},
	},
	"aurelionsol": {
		{Text: "His E is a black hole that drags you to the middle while it lasts: leave by the edge as soon as it appears, later costs twice as much."},
		{Text: "The more he farms, the bigger his abilities get, and that never goes back: leaving him alone in lane is paid for later."},
	},
	"zoe": {
		{Text: "Her E puts you to sleep, and the first hit you take asleep hits far harder: once you're asleep, everything comes at once."},
		{Text: "She can pick up dropped summoner spells and cast them: an extra flash or ignite can come out of nowhere."},
	},
	"seraphine": {
		{Text: "Her ultimate charms everyone it touches and extends with each one it hits: the closer you stand together, the further it reaches."},
		{Text: "Every third ability she casts goes out twice: the one you were dodging sometimes comes in pairs."},
	},
	"gnar": {
		{Text: "His rage bar is the warning: full, he turns into Mega Gnar and only then does he have the stun. Fight him while he's small."},
		{Text: "His ultimate throws everyone and stuns whoever hits a wall: don't fight with your back against one."},
	},
	"zac": {
		{Text: "When you kill him he splits into four blobs and revives if they join up: stepping on the blobs is what actually kills him."},
		{Text: "His E stretches and slingshots him from very far: a wall isn't distance, and the engage arrives from where you can't see him."},
	},
	"velkoz": {
		{Text: "Every third ability of his adds a big separate hit: count two and get off the line."},
		{Text: "His ultimate is a beam that follows his cursor for several seconds: any crowd control cuts it, and walking across it makes him miss."},
	},
	"taliyah": {
		{Text: "Her W pushes you in whatever direction she picks: it can throw you into her team, not just away."},
		{Text: "Her E is a minefield that stuns if you get pushed into it: the combo is to plant first and shove after."},
	},
	"akshan": {
		{Text: "His E hooks onto terrain and swings him around shooting: next to walls is where he fights best, and where he escapes from."},
		{Text: "If he kills whoever killed one of his team, he revives them: taking the kill while he's close can hand it straight back."},
	},
	"belveth": {
		{Text: "Her W flips you up with her tail and it's her only hard control: dodge that and the rest is damage you can walk away from."},
		{Text: "She stacks permanent attack speed off every big thing she kills: every minute she farms freely she hits faster."},
	},
	"kindred": {
		{Text: "Their ultimate means nobody inside the circle can die, their team or yours: leave the circle or wait it out."},
		{Text: "They stack marks by hunting, and every hunt completed makes them permanently stronger: denying a mark is worth more than a kill."},
	},
	"zeri": {
		{Text: "Her W goes through walls and turns into a long laser: being on the other side of a wall doesn't cover you."},
		{Text: "Her E lets her cross any terrain: no wall stops her, going in or getting out."},
	},

	// Undecima tanda: los que se disfrazan, se esconden o pelean desde otro cuerpo.
	"tahmkench": {
		{Text: "His ultimate swallows an ally and takes them out of the fight: whoever you were about to kill vanishes inside the frog."},
		{Text: "Every hit of his stacks on you and at full stacks he can eat you: count the tongue lashes, because on the third you stop deciding."},
	},
	"briar": {
		{Text: "Her W drives her berserk and sends her at whoever is nearest, not at her choice: sometimes she isn't hunting you at all."},
		{Text: "Her ultimate throws her in a straight line at the first person it touches and fears them: whoever walks ahead of the group takes it."},
	},
	"kled": {
		{Text: "Killing his mount doesn't kill him: he dismounts and keeps fighting, and can remount later. The first bar isn't the last one."},
		{Text: "His Q is a trap that hooks and drags you to him if you don't get away in time: what breaks it is walking away, fast."},
	},
	"qiyana": {
		{Text: "Her weapon changes with the terrain she touches: river slows, brush hides her, rock stuns. Look at where she stood before you commit."},
		{Text: "Her ultimate detonates against walls and stuns everything near them: fight her hugging a wall and she catches the whole team."},
	},
	"azir": {
		{Text: "He hits with soldiers, not himself: the range that matters is the soldier's, and it can be far ahead of Azir."},
		{Text: "His ultimate is a wall of soldiers that shoves everyone back: it can push you out of the fight or pin you against your own tower."},
	},
	"yuumi": {
		{Text: "Attached to an ally she can't be touched, not even by area abilities: to kill her you have to kill whoever is carrying her."},
		{Text: "Her Q hits far harder the longer it flies: the one that comes from miles away is the one that hurts, up close it barely does."},
	},
	"illaoi": {
		{Text: "Her E rips your spirit out and stands it next to you: everything they hit that spirit with, they hit you with. Leave the area, don't fight the ghost."},
		{Text: "The tentacles are the damage, not her: fight her away from walls, where she has nowhere to put them."},
	},
	"reksai": {
		{Text: "Underground she senses you even without seeing you: hiding in a bush does nothing against her."},
		{Text: "Her tunnels move her across the jungle instantly: having seen her far away doesn't mean she is far away."},
	},
	"ivern": {
		{Text: "His Q roots you and also lets his team dash straight to you: it isn't just the root, it's the root with everyone on top."},
		{Text: "He grows brush where there was none: a bush that appeared out of nowhere is an ambush, not scenery."},
	},
	"kalista": {
		{Text: "Her spears stack in you and when she rips them out all the damage lands at once: the more you carry, the more urgent leaving is."},
		{Text: "Her ultimate grabs her support and hurls them at you: the engage doesn't come from her, it comes from the one beside her."},
	},
	"ornn": {
		{Text: "His ultimate is a huge elemental that crosses the map and carries off everything it touches: don't stand on the line it comes down."},
		{Text: "His E charges and, if he hits a wall, it bursts all around him: next to walls is where he has the advantage."},
	},
	"neeko": {
		{Text: "She can take the appearance of one of her allies: the one that looks like their support may be Neeko. If one of them moves oddly, look twice."},
		{Text: "Her ultimate charges for a moment before she leaps and stuns everyone around: that charge is for walking away, not for hitting her."},
	},
	"aphelios": {
		{Text: "He swaps weapons constantly and each one does something different: there is no fixed combo to learn, look at the weapon in his hand."},
		{Text: "With the long rifle he pokes from outside your range: when he hits you from miles away it isn't your spacing, it's the weapon."},
	},
	"rell": {
		{Text: "Her W slams her down in her armor and knocks up everyone around: when she gets off the horse, that's the engage."},
		{Text: "Her ultimate drags everyone nearby into her: spreading out is the only thing that leaves her without a fight."},
	},
	"vex": {
		{Text: "Her passive lights up every so often and her next ability fears you and cancels your dash: jumping in right then doesn't work."},
		{Text: "Her ultimate marks a target and she gets to recast it on a kill: one chase can carry her through half the fight."},
	},
	"ambessa": {
		{Text: "Her ultimate leaps to the furthest target in a line and suppresses them on landing: whoever is in the back feeling safe is the target."},
		{Text: "After every ability she steps forward a little: her real range is longer than the circle you see."},
	},

	// Duodecima tanda: los nuevos y los que cambian de habilidades a mitad de pelea.
	"mel": {
		{Text: "Her W destroys incoming projectiles and answers with her own: throwing an ability straight into the nova is handing it over."},
		{Text: "Her ultimate hits everyone carrying her mark wherever they are: distance doesn't remove it. Killing her does."},
	},
	"yunara": {
		{Text: "Her ultimate does no damage on its own: it upgrades her basic abilities for a while. When it lights up, what changes is everything else."},
		{Text: "Her E speeds her up and lets her move through units: putting minions between you doesn't stop her."},
	},
	"locke": {
		{Text: "His on-hit damage grows with the health you're missing: the last part of your bar disappears far faster than it looks."},
		{Text: "His ultimate executes whoever is low: backing off isn't enough if you're still inside his range."},
	},
	"lillia": {
		{Text: "Her ultimate puts to sleep everyone carrying her dust, and the first hit wakes them up for extra damage: once you're asleep, it all lands at once."},
		{Text: "Most of her damage is over time, not burst: you keep dying after she leaves. Go heal even when you think you got away."},
	},
	"gwen": {
		{Text: "Inside her mist only those who step in can target her: from outside nothing lands. Either go in or wait it out."},
		{Text: "Her Q is six snips and the middle deals true damage: walking straight back is the worst way out, step sideways."},
	},
	"renata": {
		{Text: "Her Q roots you and then throws you in whatever direction she picks: it can toss you into her team, not just away."},
		{Text: "Her ultimate maddens your team and makes them hit each other: once the wave passes, the only answer is to split up."},
	},
	"aurora": {
		{Text: "Her W leaps her away and turns her invisible for a few seconds: if she vanishes after a dash, she didn't go far, she's right there."},
		{Text: "Her ultimate splits the ground and leaves a slowing zone: fighting inside it is fighting at half speed."},
	},
	"nilah": {
		{Text: "Her W lets her dodge every basic attack for a while: if you live off auto-attacks, that is exactly when not to."},
		{Text: "Her ultimate spins and drags everyone it reaches into her: if you were grouped when she dives, she groups you tighter."},
	},
	"ksante": {
		{Text: "His ultimate throws you through walls and leaves him squishier but far more dangerous: after that you're fighting a different K'Sante."},
		{Text: "His W charges up and the longer he holds it, the further it knocks you back and stuns: if you see him planted and charging, get off the line."},
	},
	"smolder": {
		{Text: "He stacks off everything he finishes and his Q keeps growing: denying him stacks early is worth more than one kill."},
		{Text: "His E flies him over terrain to bomb whoever is lowest: on a low bar, a wall doesn't hide you."},
	},
	"milio": {
		{Text: "His ultimate cleanses crowd control off his whole team and heals them: if your engage depends on a stun, he wipes it."},
		{Text: "He drops a zone that heals and also extends the range of whoever stands in it: pulling them out of it does more than hitting him."},
	},
	"zaahen": {
		{Text: "His W is a thrust that pulls you toward him: the distance you thought was safe isn't, if you're on the line."},
		{Text: "He stacks damage off every hit he lands on you: the longer the fight, the stronger he gets. Cutting the trade short is the answer."},
	},
	"hwei": {
		{Text: "He has three separate sets of abilities and picks which to use: there is no fixed combo to learn, watch which symbol lights up first."},
		{Text: "His ultimate grabs the first person it touches and the zone grows from there: if you're grouped, it reaches all of you."},
	},
	"naafiri": {
		{Text: "She fights with a pack: the damage doesn't come from her alone, and killing the dogs takes away half of it."},
		{Text: "Her W makes her untargetable for a moment and adds more dogs: anything you throw right then is wasted."},
	},
}
