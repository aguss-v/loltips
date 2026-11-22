// Package config guarda las preferencias del usuario: donde esta instalado
// League of Legends y que proveedor de tips usar.
//
// Lo que NO esta aca es la API key. Esa va al Windows Credential Manager
// (ver internal/secrets), nunca a un archivo, por [ADR 0004]. Si algun dia
// alguien pega su config.json en un issue, no hay nada que redactar.
//
// [ADR 0004]: docs/adr/0004-nunca-loguear-el-token-y-minimo-dato.md
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// maxConfigBytes acota la lectura del archivo. Un config valido son unos 200
// bytes; leer sin tope un archivo que cualquiera puede reemplazar es la clase
// de descuido que se paga con toda la RAM de la maquina.
const maxConfigBytes = 64 << 10

// Settings son las preferencias persistidas.
type Settings struct {
	// LeagueDir es la carpeta de instalacion de LoL, elegida por el usuario.
	// Vacia significa "autodetectar", que es el comportamiento historico.
	LeagueDir string `json:"leagueDir,omitempty"`

	// Provider es el proveedor de tips: "local", "anthropic", ...
	Provider string `json:"provider,omitempty"`

	// Model es el modelo concreto dentro de ese proveedor.
	Model string `json:"model,omitempty"`

	// LocalEndpoint es la direccion del servidor del modelo local. Vacio =
	// DefaultLocalEndpoint. Solo se usa con el proveedor "local": los demas
	// tienen su endpoint fijo.
	LocalEndpoint string `json:"localEndpoint,omitempty"`

	// Language fuerza el idioma de los tips ("es", "en"). Vacio = automatico:
	// primero el idioma del cliente de LoL y despues el de Windows. Casi nadie
	// deberia necesitar tocarlo; esta para el caso de alguien que juega con el
	// cliente en un idioma y quiere leer los tips en otro.
	Language string `json:"language,omitempty"`
}

// DefaultLocalEndpoint es el puerto por defecto de Ollama, que es el servidor
// de modelos locales mas comun. LM Studio usa el 1234 y llama.cpp el 8080, asi
// que el panel deja cambiarlo.
const DefaultLocalEndpoint = "http://127.0.0.1:11434"

// LocalEndpointOrDefault evita que cada consumidor tenga que acordarse del
// default.
func (s Settings) LocalEndpointOrDefault() string {
	if strings.TrimSpace(s.LocalEndpoint) == "" {
		return DefaultLocalEndpoint
	}
	return strings.TrimSpace(s.LocalEndpoint)
}

// CheckLocalEndpoint valida lo que el usuario escribio en el panel.
//
// No se exige que sea loopback: hay gente que corre Ollama en otra maquina de
// su red. Lo que se exige es que sea una URL http(s) con host, para no guardar
// algo que despues falla en el primer request con un error incomprensible.
func CheckLocalEndpoint(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil // vacio es valido: se usa el default
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("no parece una direccion valida: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("tiene que empezar con http:// o https:// (por ejemplo %s)", DefaultLocalEndpoint)
	}
	if parsed.Host == "" {
		return fmt.Errorf("falta la direccion y el puerto (por ejemplo %s)", DefaultLocalEndpoint)
	}
	return nil
}

// Provider es un proveedor de tips disponible.
type Provider struct {
	ID    string // lo que se guarda en el archivo y nombra la credencial
	Label string // lo que se muestra en el panel
	// NeedsKey distingue al modelo local, que no tiene API key ni manda nada
	// afuera, de los proveedores por internet.
	NeedsKey bool
}

// Providers es la lista que ofrece el panel. El primero es el default a
// proposito: el que no manda nada fuera de la maquina.
var Providers = []Provider{
	{ID: "local", Label: "Modelo local (nada sale de tu PC)"},
	{ID: "anthropic", Label: "Anthropic (Claude)", NeedsKey: true},
	{ID: "openai", Label: "OpenAI", NeedsKey: true},
}

// ProviderByID busca un proveedor. Si no lo encuentra devuelve el primero, que
// es el seguro: ante un archivo de configuracion raro, no mandar nada afuera.
func ProviderByID(id string) Provider {
	for _, p := range Providers {
		if p.ID == id {
			return p
		}
	}
	return Providers[0]
}

// Path devuelve la ruta del archivo de configuracion
// (%APPDATA%\LolTips\config.json en Windows).
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config: no se pudo resolver la carpeta de configuracion: %w", err)
	}
	return filepath.Join(dir, "LolTips", "config.json"), nil
}

// Load lee la configuracion.
//
// Que el archivo no exista NO es un error: es el primer arranque, y lo que
// corresponde es devolver los valores por defecto para que el panel pida lo
// que falte.
func Load() (Settings, error) {
	var s Settings

	path, err := Path()
	if err != nil {
		return s, err
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return s, fmt.Errorf("config: no se pudo abrir %s: %w", path, err)
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxConfigBytes))
	if err != nil {
		return Settings{}, fmt.Errorf("config: %s no se pudo leer: %w", path, err)
	}

	// Sacamos el BOM si esta. Nosotros nunca lo escribimos, pero este archivo
	// esta documentado como editable a mano y medio Windows lo agrega al
	// guardar en UTF-8: el Set-Content de PowerShell 5.1, por ejemplo. Sin
	// esto, json falla, se cae a los valores por defecto y el usuario pierde
	// su configuracion sin enterarse, porque en modo bandeja no hay stderr.
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	if err := json.Unmarshal(raw, &s); err != nil {
		return Settings{}, fmt.Errorf("config: %s no se pudo leer: %w", path, err)
	}
	return s, nil
}

// Save escribe la configuracion de forma atomica: primero a un temporal en la
// misma carpeta y despues un rename. Asi un corte en el medio deja el archivo
// anterior intacto en vez de uno a medio escribir.
func Save(s Settings) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("config: no se pudo crear %s: %w", filepath.Dir(path), err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("config: no se pudo serializar: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), "config-*.tmp")
	if err != nil {
		return fmt.Errorf("config: no se pudo crear el temporal: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op si el rename salio bien

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("config: no se pudo escribir el temporal: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: no se pudo cerrar el temporal: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: no se pudo reemplazar %s: %w", path, err)
	}
	return nil
}

// CheckLeagueDir valida lo que el usuario escribio antes de guardarlo.
//
// La ausencia del lockfile NO se valida aca: el cliente lo borra al cerrarse,
// asi que con LoL cerrado la carpeta correcta tampoco lo tiene. Lo que si se
// puede verificar sin el cliente abierto es que la carpeta exista y que
// parezca una instalacion de LoL.
func CheckLeagueDir(dir string) error {
	if dir == "" {
		return errors.New("la carpeta esta vacia")
	}

	st, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("la carpeta %s no existe", dir)
		}
		return fmt.Errorf("no se pudo leer %s: %w", dir, err)
	}
	if !st.IsDir() {
		return fmt.Errorf("%s no es una carpeta", dir)
	}

	// Senial de que es la carpeta correcta y no la de arriba: el ejecutable del
	// cliente vive en la raiz de la instalacion, al lado del lockfile.
	if _, err := os.Stat(filepath.Join(dir, "LeagueClient.exe")); err != nil {
		return fmt.Errorf("%s no parece una instalacion de LoL: no encontre LeagueClient.exe", dir)
	}
	return nil
}

// HasLockfile dice si ahora mismo hay un lockfile en esa carpeta, para que el
// panel pueda mostrar si el cliente esta abierto.
func HasLockfile(dir string) bool {
	if dir == "" {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, "lockfile"))
	return err == nil && !st.IsDir() && st.Size() > 0
}
