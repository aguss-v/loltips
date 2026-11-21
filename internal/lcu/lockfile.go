// Package lcu habla con la LCU API (League Client Update API): el servidor
// HTTP que el cliente de escritorio de League of Legends levanta en localhost
// para su propia interfaz. Leer datos de ahi es lo que hacen Blitz, op.gg y
// similares.
//
// El flujo es siempre el mismo:
//
//  1. encontrar el "lockfile" que el cliente escribe al arrancar
//  2. sacar de ahi el puerto y el token de autenticacion
//  3. hacer HTTPS a 127.0.0.1:<puerto> con Basic Auth
package lcu

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Variables de entorno para forzar la ubicacion cuando la autodeteccion falla
// (instalaciones raras, LoL en una unidad de red, tests).
const (
	EnvLockfile   = "LOLTIPS_LOCKFILE"   // ruta completa al archivo lockfile
	EnvInstallDir = "LOLTIPS_LEAGUE_DIR" // carpeta de instalacion de LoL
)

// maxLockfileBytes es el tope de lectura del lockfile. El real son unos 60
// bytes; 4 KiB es holgado y acota el dano de un archivo que no sea el que
// esperamos.
const maxLockfileBytes = 4 << 10

// ErrClientNotRunning indica que no hay un lockfile legible. El cliente de LoL
// crea el lockfile al abrir y lo BORRA al cerrar, asi que su ausencia es la
// forma mas confiable de saber que el cliente no esta corriendo.
var ErrClientNotRunning = errors.New("lcu: no se encontro el lockfile (el cliente de LoL no parece estar abierto)")

// Credentials son los datos del lockfile.
//
// Nota de seguridad: el campo del token es privado a proposito. Al no ser
// exportado, (a) encoding/json jamas lo serializa, (b) nadie fuera del
// paquete lo puede leer sin pasar por Token(), y (c) los %v / %+v de fmt
// usan el String() de abajo, que lo oculta. Es dificil filtrarlo por accidente.
type Credentials struct {
	ProcessName  string // "LeagueClient"
	PID          int    // PID del proceso LeagueClientUx
	Port         int    // puerto HTTPS de la LCU (cambia en cada arranque)
	Protocol     string // "https"
	LockfilePath string // de donde lo leimos (util para diagnosticar)

	token string // SECRETO: password de Basic Auth
}

// Token devuelve el password de la LCU. Usalo unicamente para construir el
// header Authorization. No lo logues, no lo guardes, no lo mandes a ningun
// servicio externo.
func (c *Credentials) Token() string { return c.token }

// String implementa fmt.Stringer redactando el token, para que un
// log.Printf("%v", creds) descuidado no filtre nada.
func (c *Credentials) String() string {
	return fmt.Sprintf("lcu.Credentials{proceso:%s pid:%d puerto:%d protocolo:%s token:<redactado, %d chars> lockfile:%s}",
		c.ProcessName, c.PID, c.Port, c.Protocol, len(c.token), c.LockfilePath)
}

// GoString cubre tambien el verbo %#v de fmt.
func (c *Credentials) GoString() string { return c.String() }

// DiscoverAll busca el lockfile en todas las ubicaciones conocidas y devuelve
// las credenciales de TODAS las que parsean bien, en orden de prioridad (el
// mismo de CandidateLockfiles).
//
// Devuelve todas y no solo la primera porque un lockfile que parsea no es
// prueba de que ese sea el cliente que esta corriendo: puede ser de una
// instalacion vieja, de otra unidad, o de un cliente que murio sin borrarlo.
// Quedarse con el primero significa reportar "lockfile obsoleto" para siempre
// mientras el cliente real contesta en otra ruta. El unico que vale es el que
// responde, y para saberlo hay que hacer un request: esa logica vive en
// cmd/loltips, igual que la reconexion.
func DiscoverAll(dirsElegidos ...string) ([]*Credentials, error) {
	var (
		found     []*Credentials
		parseErrs []string
	)

	for _, path := range CandidateLockfiles(dirsElegidos...) {
		creds, err := ParseLockfile(path)
		if err == nil {
			found = append(found, creds)
			continue
		}
		// Que el archivo no exista es lo normal: estamos probando candidatos.
		// Un error de parseo, en cambio, merece reportarse.
		if !errors.Is(err, os.ErrNotExist) {
			parseErrs = append(parseErrs, err.Error())
		}
	}

	if len(found) > 0 {
		return found, nil
	}
	if len(parseErrs) > 0 {
		return nil, fmt.Errorf("%w; ademas: %s", ErrClientNotRunning, strings.Join(parseErrs, "; "))
	}
	return nil, ErrClientNotRunning
}

// CandidateLockfiles devuelve, en orden de prioridad y sin duplicados, las
// rutas donde puede estar el lockfile.
//
// dirsElegidos son carpetas que el usuario configuro a mano (el panel las
// guarda en internal/config). Van despues de las variables de entorno, que
// siguen ganando sobre todo lo demas, y antes de cualquier autodeteccion: si
// alguien se tomo el trabajo de elegir la carpeta, no hay nada que adivinar.
func CandidateLockfiles(dirsElegidos ...string) []string {
	var out []string
	seen := make(map[string]bool)

	add := func(path string) {
		if path == "" {
			return
		}
		path = filepath.Clean(path)
		key := strings.ToLower(path) // Windows es case-insensitive
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, path)
	}

	// 1. Override explicito del usuario: gana sobre todo lo demas.
	add(os.Getenv(EnvLockfile))
	if dir := os.Getenv(EnvInstallDir); dir != "" {
		add(filepath.Join(dir, "lockfile"))
	}

	// 2. La carpeta que el usuario eligio en el panel de configuracion.
	for _, dir := range dirsElegidos {
		if dir != "" {
			add(filepath.Join(dir, "lockfile"))
		}
	}

	// 3. Metadata del Riot Client: dice exactamente donde se instalo el juego,
	//    sin importar la unidad ni la carpeta elegida.
	for _, dir := range installDirsFromRiotMetadata() {
		add(filepath.Join(dir, "lockfile"))
	}

	// 4. Rutas tipicas, como ultimo recurso.
	for _, dir := range defaultInstallDirs() {
		add(filepath.Join(dir, "lockfile"))
	}

	return out
}

// installDirsFromRiotMetadata lee los archivos que el Riot Client deja en
// %PROGRAMDATA%\Riot Games para saber donde instalo cada juego.
func installDirsFromRiotMetadata() []string {
	base := filepath.Join(programData(), "Riot Games")
	var dirs []string

	// a) Un product_settings.yaml por "patchline" instalada (live y PBE).
	for _, patchline := range []string{"league_of_legends.live", "league_of_legends.pbe"} {
		yamlPath := filepath.Join(base, "Metadata", patchline, patchline+".product_settings.yaml")
		if dir := installPathFromProductSettings(yamlPath); dir != "" {
			dirs = append(dirs, dir)
		}
	}

	// b) RiotClientInstalls.json: mapea carpeta de juego -> RiotClientServices.exe.
	dirs = append(dirs, installDirsFromRiotClientInstalls(filepath.Join(base, "RiotClientInstalls.json"))...)

	return dirs
}

// installPathFromProductSettings extrae la clave product_install_full_path del
// YAML de settings, por ejemplo:
//
//	product_install_full_path: "D:/LOL/Riot Games/League of Legends"
//
// Hacemos un scan de lineas en vez de sumar una dependencia de YAML: es una
// sola clave escalar de nivel raiz y no vale la pena ampliar la superficie de
// codigo de terceros por eso.
func installPathFromProductSettings(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	const key = "product_install_full_path:"
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, key) {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(trimmed, key))
		value = strings.Trim(value, "\"'")
		if value == "" {
			return ""
		}
		// Riot guarda las rutas con "/" incluso en Windows.
		return filepath.Clean(filepath.FromSlash(value))
	}
	return ""
}

// installDirsFromRiotClientInstalls saca las carpetas de LoL de las claves de
// "associated_client".
func installDirsFromRiotClientInstalls(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var doc struct {
		AssociatedClient map[string]string `json:"associated_client"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil
	}

	var dirs []string
	for gameDir := range doc.AssociatedClient {
		if !strings.Contains(strings.ToLower(gameDir), "league of legends") {
			continue // puede haber VALORANT, TFT, etc.
		}
		dirs = append(dirs, filepath.Clean(filepath.FromSlash(gameDir)))
	}
	// Los maps de Go se recorren en orden aleatorio; ordenamos para que el
	// resultado sea reproducible entre ejecuciones.
	sort.Strings(dirs)
	return dirs
}

// defaultInstallDirs son las rutas por defecto del instalador, probadas en
// varias unidades. Barato: es un Stat por candidato, no un recorrido del disco.
//
// Solo devuelve las que parecen una instalacion de verdad, y la razon es de
// seguridad: estas rutas son adivinadas, y la raiz de `C:` en Windows le da
// permiso de crear carpetas a `Authenticated Users`. O sea que cualquier
// proceso sin privilegios puede crear `C:\Riot Games\League of Legends\` y
// dejar ahi el lockfile que quiera. Exigir que ademas este LeagueClient.exe
// hace que plantar un archivo suelto no alcance. Ver ADR 0009.
//
// A las rutas que el usuario eligio (panel o variables de entorno) y a las que
// salen de la metadata de Riot no se les pide esto: esas son fuentes
// autoritativas, no conjeturas nuestras.
func defaultInstallDirs() []string {
	var out []string
	for _, dir := range guessedInstallDirs() {
		if looksLikeInstall(dir) {
			out = append(out, dir)
		}
	}
	return out
}

// looksLikeInstall es el minimo indicio de que una carpeta es una instalacion
// de LoL y no una carpeta homonima que dejo cualquiera. El ejecutable del
// cliente vive en la raiz de la instalacion, al lado del lockfile.
//
// Esta duplicado a proposito con config.CheckLeagueDir: internal/lcu no
// importa internal/config, para que el paquete siga siendo independiente de
// como la app guarde sus preferencias.
func looksLikeInstall(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "LeagueClient.exe"))
	return err == nil && !st.IsDir()
}

func guessedInstallDirs() []string {
	relative := []string{
		filepath.Join("Riot Games", "League of Legends"),
		filepath.Join("Program Files", "Riot Games", "League of Legends"),
		filepath.Join("Program Files (x86)", "Riot Games", "League of Legends"),
		filepath.Join("Games", "Riot Games", "League of Legends"),
	}
	var out []string
	for _, drive := range []string{"C:", "D:", "E:", "F:"} {
		for _, rel := range relative {
			out = append(out, filepath.Join(drive+string(filepath.Separator), rel))
		}
	}
	return out
}

func programData() string {
	if v := os.Getenv("ProgramData"); v != "" {
		return v
	}
	return `C:\ProgramData`
}

// ParseLockfile lee y valida un lockfile.
//
// El formato es una sola linea con 5 campos separados por ":" --
//
//	LeagueClient:<pid>:<puerto>:<token>:<protocolo>
//
// por ejemplo:
//
//	LeagueClient:21456:54321:xQ9f_K3pA...:https
//
// Los errores que devuelve NUNCA incluyen el contenido del archivo, porque el
// campo 4 es el token de autenticacion.
func ParseLockfile(path string) (*Credentials, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err // puede envolver os.ErrNotExist; DiscoverAll lo distingue
	}
	defer f.Close()

	// Con tope, no os.ReadFile: estamos leyendo archivos que elegimos por su
	// ruta, no por su contenido, y alguno puede no ser el que esperamos. Un
	// os.ReadFile sin limite sobre un archivo de varios GB se lleva toda la
	// RAM de la maquina. El lockfile real son ~60 bytes.
	raw, err := io.ReadAll(io.LimitReader(f, maxLockfileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("lcu: no se pudo leer %q: %w", path, err)
	}
	if len(raw) > maxLockfileBytes {
		return nil, fmt.Errorf("lcu: %q pesa mas de %d bytes: no es un lockfile", path, maxLockfileBytes)
	}

	line := strings.TrimSpace(string(raw))
	if line == "" {
		// Ojo: hay un archivo homonimo de 0 bytes en
		// %PROGRAMDATA%\Riot Games\Metadata\...\league_of_legends.live.lockfile
		// que es del instalador, no de la LCU. Si cae aca, lo descartamos.
		return nil, fmt.Errorf("lcu: lockfile %q esta vacio", path)
	}

	parts := strings.Split(line, ":")
	if len(parts) != 5 {
		return nil, fmt.Errorf("lcu: lockfile %q con formato inesperado (%d campos, esperaba 5)", path, len(parts))
	}

	port, err := strconv.Atoi(parts[2])
	if err != nil || port <= 0 || port > 65535 {
		return nil, fmt.Errorf("lcu: lockfile %q con puerto invalido", path)
	}
	if parts[3] == "" {
		return nil, fmt.Errorf("lcu: lockfile %q sin token", path)
	}

	pid, _ := strconv.Atoi(parts[1]) // informativo: si falla, 0 esta bien

	return &Credentials{
		ProcessName:  parts[0],
		PID:          pid,
		Port:         port,
		Protocol:     parts[4],
		LockfilePath: path,
		token:        parts[3],
	}, nil
}
