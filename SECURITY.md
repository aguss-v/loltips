# Security

LolTips runs on your machine and touches two things worth protecting: the auth
token your League client generates, and the API key you may store for an AI
provider. This file says what the program promises about them and where to tell
us if a promise is broken.

## Reporting a vulnerability

**Don't open a public issue.** Use GitHub's private channel:
[**Report a vulnerability**](https://github.com/aguss-v/loltips/security/advisories/new)
(the *Security* tab of this repository). Only the maintainer sees it.

Write in English or Spanish, whichever you prefer. Say what you did, what
happened, and what you think an attacker could get. A proof of concept helps but
isn't required.

This is a personal, non-commercial project with one maintainer: there's no
bounty and no guaranteed response time. Expect days, not hours.

## Supported versions

Only the [latest release](https://github.com/aguss-v/loltips/releases/latest).
Fixes ship as a new version; older ones get nothing.

## What the program promises

These are the invariants. A way around any of them is a vulnerability:

- **The League client's auth token never leaves the machine and is never
  written down.** It isn't logged, isn't saved to disk and isn't printed by any
  flag. It goes into the `Authorization` header of requests to `127.0.0.1` and
  nowhere else.
- **The connection to the client is pinned.** LolTips talks to the LCU over
  HTTPS validating Riot's root certificate, which is compiled into the binary.
  It connects to loopback only. An impostor listening on that port gets
  rejected, not the token.
- **The API key lives in the Windows Credential Manager, never in a file.**
  `config.json` holds no secrets, and a test fails the build if it ever does.
- **Nothing is sent anywhere unless you chose an AI provider.** With the
  default settings the program makes no outbound connection at all. When you do
  pick one, the request carries the champion list and the computed tips — never
  a player name, not yours and not anyone else's. Names are never loaded into
  memory.
- **It reads and only reads.** No game files are written, nothing is injected,
  nothing is automated.

## Not vulnerabilities

- **`-skip-cert-check`.** It disables the pinning above on purpose, as an escape
  hatch for the day Riot rotates their certificate and the app can't connect.
  The flag's own help text says it sends the client's token to whatever is
  listening on that port. It's a documented trade-off, off by default.
- **Windows warns that the publisher is unknown.** The binary isn't signed with
  a paid certificate. That's a cost decision, not a flaw — verify the download
  against `SHA256SUMS.txt` on the release page, or build it yourself.
- **The AI provider sees the prompt.** That's what choosing a provider means.
  What goes in the prompt is listed above.
- **Anything that needs an attacker already running code as you.** Someone with
  your user account can read your Credential Manager and your League lockfile
  without LolTips.
