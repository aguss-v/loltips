package lcu

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseLockfile(t *testing.T) {
	dir := t.TempDir()

	t.Run("valido", func(t *testing.T) {
		path := filepath.Join(dir, "lockfile")
		if err := os.WriteFile(path, []byte("LeagueClient:21456:54321:s3cr3t-token:https\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		creds, err := ParseLockfile(path)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if creds.Port != 54321 {
			t.Errorf("Port = %d, esperaba 54321", creds.Port)
		}
		if creds.PID != 21456 {
			t.Errorf("PID = %d, esperaba 21456", creds.PID)
		}
		if creds.Token() != "s3cr3t-token" {
			t.Errorf("Token() = %q", creds.Token())
		}
		if creds.Protocol != "https" {
			t.Errorf("Protocol = %q", creds.Protocol)
		}
	})

	// El test de seguridad mas importante del paquete: el token no puede
	// aparecer cuando algo formatea las credenciales.
	t.Run("String redacta el token", func(t *testing.T) {
		creds := &Credentials{Port: 1234, token: "no-debe-aparecer"}
		for _, got := range []string{creds.String(), creds.GoString()} {
			if strings.Contains(got, "no-debe-aparecer") {
				t.Fatalf("el token se filtro: %s", got)
			}
		}
	})

	t.Run("invalidos", func(t *testing.T) {
		// Centinela: si aparece en un mensaje de error, estamos filtrando el
		// contenido del lockfile. No puede formar parte del nombre del archivo,
		// porque los errores SI incluyen la ruta (eso es informacion util y no
		// secreta), y entonces el test se detectaria a si mismo.
		const secreto = "NO-DEBE-APARECER"

		cases := []struct{ name, content string }{
			{"vacio", ""},
			{"pocos campos", "LeagueClient:21456:54321"},
			{"puerto no numerico", "LeagueClient:21456:abc:" + secreto + ":https"},
			{"puerto fuera de rango", "LeagueClient:21456:99999:" + secreto + ":https"},
			{"token vacio", "LeagueClient:21456:54321::https"},
		}

		for i, tc := range cases {
			path := filepath.Join(dir, fmt.Sprintf("bad-%d", i))
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := ParseLockfile(path)
			if err == nil {
				t.Errorf("%s: esperaba error", tc.name)
				continue
			}
			if strings.Contains(err.Error(), secreto) {
				t.Errorf("%s: el error filtra el contenido del lockfile: %v", tc.name, err)
			}
		}
	})

	t.Run("inexistente devuelve os.ErrNotExist", func(t *testing.T) {
		_, err := ParseLockfile(filepath.Join(dir, "no-existe"))
		if !os.IsNotExist(err) {
			t.Fatalf("esperaba os.ErrNotExist, fue %v", err)
		}
	})
}

func TestCandidateLockfilesIncluyeOverride(t *testing.T) {
	t.Setenv(EnvLockfile, `Z:\custom\lockfile`)
	got := CandidateLockfiles()
	if len(got) == 0 || !strings.EqualFold(got[0], `Z:\custom\lockfile`) {
		t.Fatalf("el override deberia ir primero, got[0] = %q", got[0])
	}
}

func TestParsePosition(t *testing.T) {
	cases := map[string]Position{
		"top": PosTop, "TOP": PosTop,
		"jungle": PosJungle, "middle": PosMid, "mid": PosMid,
		"bottom": PosBot, "adc": PosBot,
		"utility": PosSupport, "support": PosSupport,
		"": PosUnknown, "cualquiera": PosUnknown,
	}
	for in, want := range cases {
		if got := ParsePosition(in); got != want {
			t.Errorf("ParsePosition(%q) = %q, esperaba %q", in, got, want)
		}
	}
}

// Sesion sintetica que imita el caso real: aliados con rol asignado, uno con
// hover y uno bloqueado; enemigos sin rol y con el campeon solo en Actions.
func testSession() *ChampSelectSession {
	s := &ChampSelectSession{LocalPlayerCellID: 2}
	s.Timer.Phase = "BAN_PICK"
	s.Timer.AdjustedTimeLeftInPhase = 24000
	s.MyTeam = []ChampSelectPlayer{
		{CellID: 0, ChampionID: 122, AssignedPosition: "top"},
		{CellID: 1, ChampionID: 64, AssignedPosition: "jungle"},
		{CellID: 2, ChampionPickIntent: 157, AssignedPosition: "middle"}, // hover
		{CellID: 3, ChampionID: 236, AssignedPosition: "bottom"},
		{CellID: 4, ChampionID: 412, AssignedPosition: "utility"},
	}
	s.TheirTeam = []ChampSelectPlayer{
		{CellID: 5}, {CellID: 6}, {CellID: 7}, {CellID: 8}, {CellID: 9},
	}
	s.Actions = [][]ChampSelectAction{
		{{ActorCellID: 5, ChampionID: 86, Completed: true, Type: "pick"}},
		{{ActorCellID: 6, ChampionID: 120, Completed: false, Type: "pick"}},
		{{ActorCellID: 0, ChampionID: 999, Completed: true, Type: "ban"}}, // debe ignorarse
	}
	return s
}

func TestBuildView(t *testing.T) {
	catalog := map[int]Champion{
		122: {Name: "Darius", Alias: "Darius"},
		64:  {Name: "Lee Sin", Alias: "LeeSin"},
		157: {Name: "Yasuo", Alias: "Yasuo"},
		236: {Name: "Lucian", Alias: "Lucian"},
		412: {Name: "Thresh", Alias: "Thresh"},
		86:  {Name: "Garen", Alias: "Garen"},
		120: {Name: "Hecarim", Alias: "Hecarim"},
	}
	v := BuildView(testSession(), catalog)

	if v.TimeLeft.Seconds() != 24 {
		t.Errorf("TimeLeft = %v, esperaba 24s", v.TimeLeft)
	}
	if len(v.Allies) != 5 || len(v.Enemies) != 5 {
		t.Fatalf("esperaba 5 y 5, hay %d y %d", len(v.Allies), len(v.Enemies))
	}

	// Orden por rol.
	wantRoles := []string{"TOP", "JGL", "MID", "BOT", "SUP"}
	for i, want := range wantRoles {
		if got := v.Allies[i].Position.Short(); got != want {
			t.Errorf("Allies[%d] rol = %s, esperaba %s", i, got, want)
		}
	}

	if v.You == nil {
		t.Fatal("You es nil")
	}
	if v.You.ChampionName != "Yasuo" {
		t.Errorf("You = %q, esperaba Yasuo", v.You.ChampionName)
	}
	if v.You.LockedIn {
		t.Error("un pick intent no deberia contar como bloqueado")
	}
	if got := v.You.Display(); got != "Yasuo (hover)" {
		t.Errorf("Display() = %q", got)
	}

	// El ban no debe aparecer como pick del aliado top.
	if v.Allies[0].ChampionName != "Darius" {
		t.Errorf("el ban contamino el slot top: %q", v.Allies[0].ChampionName)
	}

	// Enemigo resuelto solo via Actions.
	if v.Enemies[0].ChampionName != "Garen" || !v.Enemies[0].LockedIn {
		t.Errorf("enemigo 0 = %+v, esperaba Garen bloqueado", v.Enemies[0])
	}
	if v.Enemies[1].ChampionName != "Hecarim" || v.Enemies[1].LockedIn {
		t.Errorf("enemigo 1 = %+v, esperaba Hecarim en hover", v.Enemies[1])
	}
	if v.Enemies[2].Known() || v.Enemies[2].Display() != "-" {
		t.Errorf("enemigo sin pick deberia ser desconocido: %+v", v.Enemies[2])
	}
	// Los roles enemigos no vienen en la LCU.
	if v.Enemies[0].Position != PosUnknown {
		t.Errorf("esperaba rol enemigo desconocido, fue %q", v.Enemies[0].Position)
	}
}

func TestFingerprintCambiaSoloConLoRelevante(t *testing.T) {
	catalog := map[int]Champion{122: {Name: "Darius", Alias: "Darius"}}

	base := BuildView(testSession(), catalog).Fingerprint()

	// El timer corre: el fingerprint NO debe cambiar.
	s := testSession()
	s.Timer.AdjustedTimeLeftInPhase = 17000
	if got := BuildView(s, catalog).Fingerprint(); got != base {
		t.Error("el fingerprint cambio solo porque corrio el timer")
	}

	// Un pick nuevo: el fingerprint SI debe cambiar.
	s = testSession()
	s.TheirTeam[4].ChampionID = 266
	if got := BuildView(s, catalog).Fingerprint(); got == base {
		t.Error("el fingerprint no cambio ante un pick nuevo")
	}
}

func TestBuildViewSinCatalogo(t *testing.T) {
	v := BuildView(testSession(), nil)
	if got := v.Allies[0].Display(); got != "campeon#122" {
		t.Errorf("sin catalogo deberia mostrar el id, fue %q", got)
	}
}

// Regresion: la primera version usaba errors.Is(err, syscall.ECONNREFUSED) y
// fallaba en silencio en Windows, porque ahi ese valor es un placeholder que no
// coincide con el errno real de Winsock. El sintoma era un mensaje de error
// cruptico en vez de "lockfile obsoleto".
func TestIsConnRefused(t *testing.T) {
	// Replica la cadena de errores que arma net/http: OpError -> SyscallError -> Errno.
	refused := &net.OpError{Op: "dial", Err: os.NewSyscallError("connectex", wsaeconnrefused)}
	if !isConnRefused(refused) {
		t.Error("no detecto WSAECONNREFUSED envuelto en net.OpError")
	}
	if isConnRefused(errors.New("cualquier otro error")) {
		t.Error("falso positivo con un error no relacionado")
	}
	if isConnRefused(nil) {
		t.Error("falso positivo con nil")
	}
}

// El certificado embebido es la base de la verificacion de la conexion. Si el
// archivo falta o esta corrupto, el binario no puede verificar nada: mejor que
// falle un test que que falle en la maquina de alguien.
func TestCertificadoRiotEmbebido(t *testing.T) {
	if _, err := riotRoot(); err != nil {
		t.Fatalf("no se pudo armar el pool: %v", err)
	}

	block, _ := pem.Decode(riotRootPEM)
	if block == nil {
		t.Fatal("riotgames.pem no es un PEM valido")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("certificado ilegible: %v", err)
	}

	if !strings.Contains(cert.Subject.CommonName, "LoL Game Engineering") {
		t.Errorf("CN inesperado: %q", cert.Subject.CommonName)
	}
	if time.Now().After(cert.NotAfter) {
		t.Errorf("el certificado embebido vencio el %s: hay que actualizarlo", cert.NotAfter.Format("2006-01-02"))
	}
}

func TestModeLabel(t *testing.T) {
	mk := func(queueName, queueType, gameMode string, id int, custom bool, mapName string) GameflowSession {
		var s GameflowSession
		s.GameData.Queue.ID = id
		s.GameData.Queue.Name = queueName
		s.GameData.Queue.Type = queueType
		s.GameData.Queue.GameMode = gameMode
		s.GameData.Queue.IsCustom = custom
		s.Map.Name = mapName
		return s
	}

	cases := []struct {
		name       string
		session    GameflowSession
		wantLabel  string
		wantCustom bool
		wantVsAI   bool
	}{
		{
			name:      "ranked",
			session:   mk("Ranked Solo/Duo", "RANKED_SOLO_5x5", "CLASSIC", 420, false, "Summoner's Rift"),
			wantLabel: "Ranked Solo/Duo (Summoner's Rift)",
		},
		{
			// Practice Tool: la LCU suele dejar Name vacio, asi que la etiqueta
			// se tiene que armar con el Type.
			name:       "practice tool sin nombre de cola",
			session:    mk("", "PRACTICETOOL", "PRACTICETOOL", 0, true, "Summoner's Rift"),
			wantLabel:  "Practice Tool (Summoner's Rift)",
			wantCustom: true,
		},
		{
			name:       "personalizada",
			session:    mk("", "", "CLASSIC", 0, true, "Summoner's Rift"),
			wantLabel:  "Partida personalizada (Summoner's Rift)",
			wantCustom: true,
		},
		{
			name:      "co-op vs IA",
			session:   mk("Co-op vs. AI Intermediate", "BOT_5x5_INTERMEDIATE", "CLASSIC", 840, false, "Summoner's Rift"),
			wantLabel: "Co-op vs. AI Intermediate (Summoner's Rift)",
			wantVsAI:  true,
		},
		{
			// Sin partida activa todo tiene que quedar en cero. Ojo: las
			// personalizadas tambien usan el id de cola 0, asi que este caso
			// cuida que no se confundan.
			name:       "sin partida activa",
			session:    GameflowSession{},
			wantLabel:  "",
			wantCustom: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.session.Mode()
			if got.Label != tc.wantLabel {
				t.Errorf("Label = %q, esperaba %q", got.Label, tc.wantLabel)
			}
			if got.IsCustom != tc.wantCustom {
				t.Errorf("IsCustom = %t, esperaba %t", got.IsCustom, tc.wantCustom)
			}
			if got.IsVsAI != tc.wantVsAI {
				t.Errorf("IsVsAI = %t, esperaba %t", got.IsVsAI, tc.wantVsAI)
			}
		})
	}
}

// RolesAssigned se deduce de los datos, no de una lista de colas. Esto cubre el
// caso del Practice Tool y las personalizadas, donde no hay posiciones.
func TestRolesAssigned(t *testing.T) {
	conRoles := BuildView(testSession(), nil)
	if !conRoles.RolesAssigned {
		t.Error("una sesion con assignedPosition deberia marcar RolesAssigned")
	}

	// Practice Tool: una sola persona, sin rol y sin oponentes.
	practice := &ChampSelectSession{LocalPlayerCellID: 0}
	practice.Timer.Phase = "BAN_PICK"
	practice.MyTeam = []ChampSelectPlayer{{CellID: 0, ChampionID: 157}}

	v := BuildView(practice, map[int]Champion{157: {Name: "Yasuo", Alias: "Yasuo"}})
	if v.RolesAssigned {
		t.Error("el Practice Tool no asigna roles")
	}
	if len(v.Enemies) != 0 {
		t.Errorf("esperaba 0 enemigos, hay %d", len(v.Enemies))
	}
	if v.Players() != 1 {
		t.Errorf("Players() = %d, esperaba 1", v.Players())
	}
	if v.You == nil || v.You.ChampionName != "Yasuo" {
		t.Errorf("no identifico al jugador local: %+v", v.You)
	}
	if got := v.Allies[0].Position.Short(); got != "?" {
		t.Errorf("rol = %q, esperaba %q", got, "?")
	}
}

func TestNewClientRechazaCredencialesVacias(t *testing.T) {
	if _, err := NewClient(nil); err == nil {
		t.Error("esperaba error con credenciales nil")
	}
	if _, err := NewClient(&Credentials{Port: 1234}); err == nil {
		t.Error("esperaba error sin token")
	}
}

func TestSanitize(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"texto normal pasa intacto", "Nunu & Willump", "Nunu & Willump"},
		{"apostrofo pasa intacto", "Kai'Sa", "Kai'Sa"},
		{"saca el ESC de una secuencia ANSI", "\x1b[2JRanked Solo/Duo", "[2JRanked Solo/Duo"},
		{"saca saltos de linea", "Ranked\r\nSolo", "RankedSolo"},
		{"saca tabs", "a\tb", "ab"},
		{"saca el BEL", "Summoner's\x07 Rift", "Summoner's Rift"},
		{"saca zero-width", "Gar\u200ben", "Garen"},
		{"saca overrides de bidi", "\u202eGaren", "Garen"},
		{"recorta lo absurdo", strings.Repeat("A", 500), strings.Repeat("A", maxLCUStringLen)},
		{"trim", "  Summoner's Rift  ", "Summoner's Rift"},
		{"vacio", "", ""},
	}

	for _, tc := range cases {
		if got := sanitize(tc.in); got != tc.want {
			t.Errorf("%s: sanitize(%q) = %q, esperaba %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// Los textos de la LCU salen por una terminal, asi que ningun caracter de
// control puede sobrevivir al borde del paquete.
func TestLosTextosDeLaLCUSalenLimpios(t *testing.T) {
	const controles = "\x1b\x07\r\n\t"

	t.Run("etiqueta del modo", func(t *testing.T) {
		var s GameflowSession
		s.GameData.Queue.ID = 420
		s.GameData.Queue.Name = "\x1b[2KRanked Solo/Duo"
		s.Map.Name = "Summoner's\x07 Rift"

		label := s.Mode().Label
		if strings.ContainsAny(label, controles) {
			t.Errorf("Label conserva caracteres de control: %q", label)
		}
		if !strings.Contains(label, "Ranked Solo/Duo") {
			t.Errorf("Label = %q, perdio el texto util", label)
		}
	})

	t.Run("fase del timer", func(t *testing.T) {
		s := &ChampSelectSession{}
		s.Timer.Phase = "BAN_PICK\x1b]0;titulo-falso\x07"

		v := BuildView(s, nil)
		if strings.ContainsAny(v.TimerPhase, controles) {
			t.Errorf("TimerPhase conserva caracteres de control: %q", v.TimerPhase)
		}
	})

	t.Run("nombre de campeon", func(t *testing.T) {
		// El catalogo real se arma en ChampionCatalog; aca verificamos que un
		// nombre sucio no sobreviva al Display() que consume la UI.
		slot := Slot{ChampionID: 1, ChampionName: sanitize("Ann\x1b[31mie"), LockedIn: true}
		if strings.ContainsAny(slot.Display(), controles) {
			t.Errorf("Display() conserva caracteres de control: %q", slot.Display())
		}
	})
}

func TestDiscoverAll(t *testing.T) {
	const valido = "LeagueClient:21456:54321:tok3n:https\n"

	escribir := func(t *testing.T, dir, contenido string) string {
		t.Helper()
		path := filepath.Join(dir, "lockfile")
		if err := os.WriteFile(path, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	// El caso que motivo el cambio: el candidato de mayor prioridad no sirve.
	// La busqueda no puede detenerse ahi, porque el cliente que esta corriendo
	// puede ser el de otra ruta.
	t.Run("un candidato ilegible no detiene la busqueda", func(t *testing.T) {
		roto := escribir(t, t.TempDir(), "basura")
		dirBueno := t.TempDir()
		bueno := escribir(t, dirBueno, valido)

		t.Setenv(EnvLockfile, roto)
		t.Setenv(EnvInstallDir, dirBueno)

		found, err := DiscoverAll()
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(found) == 0 {
			t.Fatal("no devolvio ningun candidato")
		}
		if found[0].LockfilePath != bueno {
			t.Errorf("found[0] = %q, esperaba %q", found[0].LockfilePath, bueno)
		}
	})

	t.Run("devuelve todos en orden de prioridad", func(t *testing.T) {
		primero := escribir(t, t.TempDir(), valido)
		dirSegundo := t.TempDir()
		segundo := escribir(t, dirSegundo, valido)

		t.Setenv(EnvLockfile, primero)
		t.Setenv(EnvInstallDir, dirSegundo)

		found, err := DiscoverAll()
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(found) < 2 {
			t.Fatalf("devolvio %d candidatos, esperaba al menos 2", len(found))
		}
		if found[0].LockfilePath != primero || found[1].LockfilePath != segundo {
			t.Errorf("orden inesperado: %q, %q", found[0].LockfilePath, found[1].LockfilePath)
		}
	})

	t.Run("sin ninguno legible devuelve ErrClientNotRunning", func(t *testing.T) {
		t.Setenv(EnvLockfile, filepath.Join(t.TempDir(), "no-existe"))
		t.Setenv(EnvInstallDir, t.TempDir())

		if _, err := DiscoverAll(); err != nil && !errors.Is(err, ErrClientNotRunning) {
			t.Errorf("esperaba ErrClientNotRunning, fue %v", err)
		}
	})
}

func TestParseLockfileRechazaArchivosEnormes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lockfile")
	// Un lockfile real son ~60 bytes. Esto simula un archivo plantado para que
	// la lectura se coma la RAM.
	gordo := append([]byte("LeagueClient:1:2:tok:https\n"), make([]byte, maxLockfileBytes+1)...)
	if err := os.WriteFile(path, gordo, 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := ParseLockfile(path)
	if err == nil {
		t.Fatal("esperaba error: el archivo pasa el tope")
	}
	if !strings.Contains(err.Error(), "no es un lockfile") {
		t.Errorf("el error no explica el motivo: %v", err)
	}
}

// Las rutas adivinadas (C:, D:, E:, F:) solo valen si parecen una instalacion
// de verdad: cualquier proceso sin privilegios puede crear C:\Riot Games\...
// y dejar ahi un lockfile.
func TestLooksLikeInstall(t *testing.T) {
	dir := t.TempDir()

	if looksLikeInstall(dir) {
		t.Error("una carpeta vacia no es una instalacion")
	}

	// Un lockfile suelto no alcanza: es justo lo que puede plantar cualquiera.
	if err := os.WriteFile(filepath.Join(dir, "lockfile"), []byte("LeagueClient:1:2:t:https"), 0o600); err != nil {
		t.Fatal(err)
	}
	if looksLikeInstall(dir) {
		t.Error("un lockfile suelto no deberia alcanzar")
	}

	if err := os.WriteFile(filepath.Join(dir, "LeagueClient.exe"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !looksLikeInstall(dir) {
		t.Error("con LeagueClient.exe deberia aceptarla")
	}
}
