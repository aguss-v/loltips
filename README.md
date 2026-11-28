<p align="center">
  <img src="docs/logo.png" alt="LolTips" width="200">
</p>

# LolTips

**Matchup tips for every enemy champion, right on the champion select screen.**

While you pick, LolTips tells you what matters against each opponent: which
ability to dodge, when they can kill you, what not to do in the first few
minutes. Free, open source and lightweight.

> **Early version.** It already detects champion select and shows the tips in a
> small window next to the client. **Every champion has a hand-written tip** that
> names the ability and the moment that matter, checked against the ability text
> the client itself ships.

> **Note on language.** LolTips speaks **English and Spanish**, following your
> League client. You can also force one in the settings.

---

## What it looks like

<p align="center">
  <img src="docs/ventana.png" alt="The LolTips window during champion select" width="340">
</p>

One card per enemy, in the order they were picked, with the label telling you
how that champion reaches you: your lane opponent, their support, the jungler.
The first card is about **your own** champion. The last one, in a different
colour, is the only part an AI wrote — everything above it comes from
hand-written data you can read in this repository.

Cards never move once they are on screen. A champion picked later is added at
the bottom, so the line you are reading stays where it is.

---

## Install

Both ways get you the same program. Pick one.

**A single file (recommended).** No installation at all:

1. Go to [the downloads page](https://github.com/aguss-v/loltips/releases/latest).
2. Download `loltips.exe`.
3. Put it wherever you like (the Desktop is fine) and double-click it.

Nothing gets installed and it doesn't need administrator rights. The only
thing it ever writes to the Windows registry is the *Open LolTips when the
computer starts* setting, and only if you turn it on — the installer removes it
again when you uninstall. To uninstall the single file, delete it.

**With an installer**, if you'd rather have shortcuts. Download
`loltips-setup-<version>.exe` from the same page and run it. It doesn't ask for
administrator rights either: it installs for your user only, adds a Start Menu
shortcut and shows up in *Add or remove programs*. Uninstalling leaves your
settings and your API key alone — those are removed from the settings panel.

> **Windows will warn you that it doesn't recognize the app.** You'll see a blue
> *"Windows protected your PC"* box the first time you run it. That's normal: the
> warning shows up for any program that isn't signed with a paid certificate, and
> signing one costs more than this project spends. Click *More info* →
> *Run anyway*.
>
> If you'd rather check before trusting it, every release publishes
> `SHA256SUMS.txt`. Compare it with what you downloaded:
>
> ```powershell
> Get-FileHash .\loltips.exe -Algorithm SHA256
> ```
>
> The hash should match the line for `loltips.exe` in that file. And if you'd
> rather not trust a binary at all, you can
> [build it yourself](CONTRIBUTING.md) — the code is right here and it builds
> with a single command.

## How to use it

1. Double-click `loltips.exe`. **No window opens**: you get an icon in the
   system tray, next to the clock.
2. Open League of Legends and log in. LolTips connects on its own.
3. Join a game. When you reach champion select, a small window opens to the
   side with the tips, and it updates with every pick.

The window **doesn't steal focus**: it shows up without interrupting you while
you're picking. And the tips **don't disappear when the game starts**: they stay
through the loading screen, which is exactly when you have time to read them. If
you closed the window and want it back, right-click the tray icon →
*Show the tips*.

That same menu has the settings and the quit option.

You can leave it running all the time: outside of champion select it barely does
anything — 16.8 MB of memory and 0.06% of one CPU core, measured while idle. It
makes no network connection at all until the League client shows up.

If you'd rather not have to remember to open it, the settings panel has
**Open LolTips when the computer starts**, and the installer offers the same
thing. It's off unless you turn it on, and the same checkbox turns it back off.

There is no separate "open when League opens" option, and the reason is worth
knowing: for Windows itself to launch a program when *another* program starts,
you need either process-creation auditing (off by default, needs administrator)
or a permanent WMI consumer, which is a well-known malware persistence pattern
that antivirus flags. Anything else is a program of ours sitting there waiting
— which is exactly what the option above already does, for the 16.8 MB quoted
earlier.

### If you prefer the terminal

```powershell
.\loltips.exe -console
```

This runs it in the foreground and prints the full table with both teams:

```
========================================================================
 CHAMP SELECT - Ranked Solo/Duo (Summoner's Rift) - BAN_PICK - 24s left
========================================================================
  ROLE  YOUR TEAM             ENEMY               ROLE
  ----  ---------             -----               ----
  TOP   Darius                Garen               ?
  JGL   Amumu                 Lee Sin             ?
  MID   Zed                   Veigar              ?
  BOT   Jinx (hover)  <- YOU  Caitlyn             ?
  SUP   Thresh                Blitzcrank (hover)  ?

  You: Jinx (hover) in BOT

  TIPS
  [duo] Blitzcrank: Don't stand in the open: his grab starts nearly every
                    kill he gets. Keep minions or a wall in between.
  [lane] Caitlyn: She has the longest range in lane: you won't win a
                  straight trade head-on.
  [jungle] Lee Sin: He can gank from level 3 and travels through walls:
                    watch the lane's flanks early.
```

Note the order: **the enemy support comes first**, before your direct lane
opponent. In the bot lane, whoever kills you at minute 2 is almost never the
other ADC.

Enemy champions show up as they get picked.

### Which modes work

| Mode | Works | What to expect |
| --- | --- | --- |
| Ranked and Normal Draft | Yes | works best here: shows roles and enemy picks |
| Blind pick | Partly | no roles, and enemy picks only at the end |
| ARAM | Partly | no roles (the mode has no positions) |
| Practice Tool | Yes | your champion only: bots are added once the game starts |
| Custom games | Yes | no assigned roles |
| Co-op vs. AI | Partly | no roles, and bot champions aren't always shown |

LolTips tells you on screen when a mode doesn't provide roles, so it doesn't
look like a bug.

## FAQ

**Can I get banned for using this?**
LolTips only *reads* information your own League client already has, through the
same mechanism Blitz, op.gg, Porofessor and similar tools use. It doesn't modify
game files, doesn't automate anything, doesn't touch the live game and doesn't
play for you. That said, we're not affiliated with Riot Games and can't make
promises on their behalf. See [what this tool is for](#what-this-tool-is-for).

**Do I need an AI or an API key?**
No. LolTips works on its own, offline, and that's the default. The tips are
built from your own League client: what it knows about every champion — how
much they hurt, how much they take, how much crowd control they have, whether
their damage is magic or physical — plus hand-written tips for the champions
that have one. Buying the right resistance wins more games than any lane
advice, and you get that without an account anywhere.

An AI provider is optional. It does two things: it rewrites those same tips so
they read better — never adding facts of its own — and it writes a short **read
of the game**: how your team wins, what's most dangerous about theirs, what to
do in the first minutes, and how to play your own champion against that comp. That read is the one thing on screen nobody
verified, so it sits in its own card, marked, above the tips.

**Does it send my data anywhere?**
That's up to you, and by default it doesn't. Everything comes from your own
computer: without changing anything, LolTips never connects to the internet.

If you pick an AI provider in the settings, it sends **only** the list of
champions in the game and the tips it already computed, so the model can rewrite
them. Never your name or anyone else's: LolTips doesn't even load those into
memory. You can also use a local model (Ollama or LM Studio), which sends
nothing out.

The settings panel has a **Test** button: it makes a real call, so you know the
connection works before you're in a game.

**What language is it in?**
English or Spanish, picked automatically: whatever your League client uses, or
your Windows language if it can't tell. The settings panel has a *Language*
box if you want to force one — handy if you play in one language and read in
another.

**Does it work with the game in fullscreen?**
LolTips watches the *champion select screen*, which is part of the client, not
the game. It doesn't draw on top of the game.

**Is it an overlay?**
No, and it won't be. LolTips lives beside the client and only works during
champion select: it doesn't draw over the game, doesn't read the live match and
doesn't show you anything you can't already see on screen. What it does is
explain what the champions your opponents just picked actually mean for you.

**Does it slow the game down?**
It shouldn't. It's a small program that asks the client one question per second
while you're in champion select, and every 3 seconds the rest of the time.

**Mac or Linux?**
Not yet. Windows only for now.

## What this tool is for

**LolTips exists to help you learn the game.** A new player loses a lane and
doesn't know why. The answer is usually something nobody told them: that this
champion's damage is magic so armor won't help, that this support's hook starts
almost every kill they get, that the enemy jungler can show up from level 3.
LolTips says those things while there's still time to act on them.

So that the limits are not a matter of trust, here is exactly what it does:

- **It reads, and only reads.** No game files are touched, nothing is
  automated, nothing is injected, and nothing is sent to the game. If LolTips
  stopped existing mid-game, your game would not notice.
- **It only knows what your own client already shows you.** The champions
  everyone picked in champion select — the same ones on your screen — and
  Riot's own public description of each champion. It cannot see the enemy's
  runes, their summoner spells, their rank, their match history or their
  account. It does not have them and does not ask for them.
- **It does not look up people.** It never queries anyone's profile and does
  not use the Riot API. Nobody is researched, scouted or profiled with this —
  not your opponents, not your teammates, not you. It doesn't even load names
  into memory.
- **It stops when the game starts.** It works during champion select, which is
  part of the client. It does not read the live match, doesn't draw over the
  game and isn't an overlay.
- **It doesn't play for you.** There is no automation of any kind: no scripts,
  no inputs, no decisions made on your behalf. It writes text on a window next
  to the client; everything after that is you.

The tips are the kind of thing a friend would tell you while you pick. That's
the whole idea: the same advantage as someone who already knows the matchup,
for someone who doesn't yet.

LolTips isn't affiliated with Riot Games. If Riot ever considers this out of
line, the right answer is to change it or shut it down, not to work around it.

## If something doesn't work

**You hover the tray icon and it says it's waiting for the League client.**
Make sure the client is open and logged in. LolTips retries every 3 seconds, so
there's no need to restart it. The icon always says what it's doing: waiting,
connected, or which part of the game you're in.

**It says the lockfile is stale.**
This happens when the League client was closed abruptly last time. Open the
client again and it fixes itself.

**It says it can't find the League client.**
Point it at the folder yourself. Open the settings panel:

```powershell
.\loltips.exe -config
```

There's a *Browse...* button to pick the folder that contains
`LeagueClient.exe`, and a *Detect* one in case it can find it on its own. It
gets saved, so you only do this once.

If you prefer the terminal, `.\loltips.exe -paths` lists everywhere it looked,
and you can also pass the folder through an environment variable:

```powershell
$env:LOLTIPS_LEAGUE_DIR = "D:\my\path\League of Legends"
.\loltips.exe
```

And if this happens to you, [tell us](https://github.com/aguss-v/loltips/issues)
where you have it installed so we detect it automatically in the next version.

**It says something about the certificate.**
It means LolTips couldn't confirm it's really talking to the League client. The
most likely cause is that Riot changed their certificate and LolTips needs
updating: check whether there's a new version. As a last resort there's
`-skip-cert-check`, which connects without that verification — and sends the
client's auth token to whatever is listening on that port, so only use it if you
know why you need it.

**Anything else.**
[Open an issue](https://github.com/aguss-v/loltips/issues) telling us what
happened and what the program said. Add the version while you're at it:
right-click the tray icon and it's the first line of the menu, greyed out above
*Show the tips*. That's enough.

Found a security problem instead? Please don't open a public issue —
[SECURITY.md](SECURITY.md) has the private channel.

## Roadmap

- [x] Detect champion select and the champions in the game
- [x] Settings panel: League folder, tip provider and API key
- [x] Run from the system tray, with no terminal window
- [x] Tips based on the whole enemy composition, not just your lane opponent
- [x] Tips rewritten by AI, with your choice of provider (including a local one)
- [x] Compact window beside the client, never on top of the game
- [x] Full interface in English and Spanish, following your League client
- [x] Optional installer, for whoever prefers one
- [x] Works offline with no AI and no account: every champion gets a tip
- [x] A hand-written tip for every champion, not just the popular ones
- [x] Optionally start with Windows, ready for when you open League
- [x] A tip about **your own** champion, not just about the enemies
- [ ] Infer roles for champions played in several lanes
- [ ] Your own notes per matchup

## For developers

- [CONTRIBUTING.md](CONTRIBUTING.md) — how to build, run the tests and contribute
- [docs/architecture.md](docs/architecture.md) — how it works inside
- [docs/adr/](docs/adr/) — why it's built this way: the design decision log

Those documents are in Spanish.

- [SECURITY.md](SECURITY.md) — what the program promises about your tokens and
  keys, and how to report a hole privately

## License

[MIT](LICENSE). Personal, non-commercial project.

LolTips isn't affiliated with, associated with, authorized by or endorsed by
Riot Games. League of Legends is a trademark of Riot Games, Inc.
