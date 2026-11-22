package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadYSave(t *testing.T) {
	// os.UserConfigDir en Windows es %AppData%.
	t.Setenv("AppData", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // para que el test corra igual en el CI de Linux

	t.Run("sin archivo devuelve los valores por defecto", func(t *testing.T) {
		s, err := Load()
		if err != nil {
			t.Fatalf("el primer arranque no puede ser un error: %v", err)
		}
		if s != (Settings{}) {
			t.Errorf("esperaba Settings vacio, fue %+v", s)
		}
	})

	t.Run("ida y vuelta", func(t *testing.T) {
		want := Settings{
			LeagueDir: `D:\LOL\Riot Games\League of Legends`,
			Provider:  "anthropic",
			Model:     "claude-opus-5",
		}
		if err := Save(want); err != nil {
			t.Fatalf("Save: %v", err)
		}
		got, err := Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got != want {
			t.Errorf("got %+v, esperaba %+v", got, want)
		}
	})

	// Editar el config a mano esta documentado, y varias herramientas de
	// Windows le meten un BOM al guardar en UTF-8. Sin tolerarlo, el archivo
	// no parsea y el programa arranca con los valores por defecto sin que se
	// note: en modo bandeja no hay stderr donde ver el aviso.
	t.Run("tolera el BOM de UTF-8", func(t *testing.T) {
		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		conBOM := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"language":"en","provider":"openai"}`)...)
		if err := os.WriteFile(path, conBOM, 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := Load()
		if err != nil {
			t.Fatalf("un BOM no puede romper la lectura: %v", err)
		}
		if got.Language != "en" || got.Provider != "openai" {
			t.Errorf("got %+v, esperaba que leyera el contenido igual", got)
		}
	})

	// El test que importa de este paquete: la API key no se guarda aca.
	t.Run("el archivo no contiene secretos", func(t *testing.T) {
		if err := Save(Settings{Provider: "anthropic"}); err != nil {
			t.Fatal(err)
		}
		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, prohibido := range []string{"key", "token", "secret", "password"} {
			if strings.Contains(strings.ToLower(string(data)), prohibido) {
				t.Errorf("config.json menciona %q; los secretos van al Credential Manager:\n%s", prohibido, data)
			}
		}
	})

	t.Run("Save no deja temporales", func(t *testing.T) {
		if err := Save(Settings{Provider: "local"}); err != nil {
			t.Fatal(err)
		}
		path, err := Path()
		if err != nil {
			t.Fatal(err)
		}
		sobrantes, err := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp"))
		if err != nil {
			t.Fatal(err)
		}
		if len(sobrantes) > 0 {
			t.Errorf("quedaron temporales: %v", sobrantes)
		}
	})
}

func TestCheckLeagueDir(t *testing.T) {
	dir := t.TempDir()

	if err := CheckLeagueDir(""); err == nil {
		t.Error("una carpeta vacia tiene que ser error")
	}
	if err := CheckLeagueDir(filepath.Join(dir, "no-existe")); err == nil {
		t.Error("una carpeta inexistente tiene que ser error")
	}
	if err := CheckLeagueDir(dir); err == nil {
		t.Error("una carpeta sin LeagueClient.exe tiene que ser error")
	}

	// Con el ejecutable del cliente adentro, pasa aunque no haya lockfile: el
	// cliente lo borra al cerrarse, asi que su ausencia no dice nada.
	if err := os.WriteFile(filepath.Join(dir, "LeagueClient.exe"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckLeagueDir(dir); err != nil {
		t.Errorf("deberia aceptar la carpeta sin lockfile: %v", err)
	}
}

func TestHasLockfile(t *testing.T) {
	dir := t.TempDir()

	if HasLockfile(dir) {
		t.Error("sin archivo no deberia reportar lockfile")
	}
	if err := os.WriteFile(filepath.Join(dir, "lockfile"), []byte("LeagueClient:1:2:t:https"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !HasLockfile(dir) {
		t.Error("con archivo deberia reportar lockfile")
	}
	if HasLockfile("") {
		t.Error("con ruta vacia no deberia reportar nada")
	}
}

func TestLocalEndpoint(t *testing.T) {
	t.Run("default cuando esta vacio", func(t *testing.T) {
		var s Settings
		if got := s.LocalEndpointOrDefault(); got != DefaultLocalEndpoint {
			t.Errorf("= %q, esperaba %q", got, DefaultLocalEndpoint)
		}
		s.LocalEndpoint = "   "
		if got := s.LocalEndpointOrDefault(); got != DefaultLocalEndpoint {
			t.Errorf("con espacios = %q", got)
		}
	})

	t.Run("recorta espacios", func(t *testing.T) {
		s := Settings{LocalEndpoint: "  http://127.0.0.1:1234  "}
		if got := s.LocalEndpointOrDefault(); got != "http://127.0.0.1:1234" {
			t.Errorf("= %q", got)
		}
	})

	t.Run("validacion", func(t *testing.T) {
		validos := []string{
			"",
			"http://127.0.0.1:11434",
			"http://localhost:1234",
			"https://mi-server.lan:8080",
			"http://192.168.0.50:11434", // Ollama en otra maquina de la red
		}
		for _, v := range validos {
			if err := CheckLocalEndpoint(v); err != nil {
				t.Errorf("CheckLocalEndpoint(%q) = %v, esperaba nil", v, err)
			}
		}

		invalidos := []string{
			"127.0.0.1:11434", // sin esquema
			"ftp://127.0.0.1:11434",
			"http://",
			"solo texto",
		}
		for _, v := range invalidos {
			if err := CheckLocalEndpoint(v); err == nil {
				t.Errorf("CheckLocalEndpoint(%q) = nil, esperaba error", v)
			}
		}
	})
}
