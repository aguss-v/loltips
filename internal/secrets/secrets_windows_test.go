//go:build windows

package secrets

import (
	"errors"
	"strings"
	"testing"
)

// Este test escribe de verdad en el Credential Manager del usuario que corre
// los tests, porque es el unico modo de verificar que la estructura CREDENTIALW
// calza con la que espera la API: si el layout estuviera mal, CredWriteW
// fallaria o guardaria basura. Usa un nombre inconfundible y lo borra siempre.
func TestCredentialManagerIdaYVuelta(t *testing.T) {
	const target = "LolTips/test-no-usar"
	const secreto = "sk-ant-api03-ESTO-ES-UN-TEST-4f2a"

	t.Cleanup(func() {
		if err := Delete(target); err != nil && !errors.Is(err, ErrNotFound) {
			t.Errorf("no se pudo limpiar la credencial de prueba %q: %v", target, err)
		}
	})

	if err := Set(target, secreto); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := Get(target)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != secreto {
		t.Fatalf("Get devolvio %q, esperaba %q", got, secreto)
	}

	// Reescribir tiene que reemplazar, no duplicar ni fallar.
	const otro = "sk-ant-api03-REESCRITO-9b01"
	if err := Set(target, otro); err != nil {
		t.Fatalf("Set (reemplazo): %v", err)
	}
	if got, err := Get(target); err != nil || got != otro {
		t.Fatalf("despues de reescribir: %q, %v", got, err)
	}

	if err := Delete(target); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := Get(target); !errors.Is(err, ErrNotFound) {
		t.Fatalf("despues de borrar esperaba ErrNotFound, fue %v", err)
	}
	if err := Delete(target); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrar dos veces deberia dar ErrNotFound, fue %v", err)
	}
}

func TestSetRechazaEntradasVacias(t *testing.T) {
	if err := Set("", "x"); err == nil {
		t.Error("esperaba error con nombre vacio")
	}
	if err := Set("LolTips/test", ""); err == nil {
		t.Error("esperaba error con secreto vacio")
	}
}

func TestSetRechazaSecretosEnormes(t *testing.T) {
	err := Set("LolTips/test-no-usar", strings.Repeat("A", maxBlobBytes))
	if err == nil {
		t.Fatal("esperaba error: en UTF-16 eso es el doble del maximo")
	}
	if !strings.Contains(err.Error(), "Credential Manager") {
		t.Errorf("el error no explica el limite: %v", err)
	}
}

func TestGetDeAlgoQueNoExiste(t *testing.T) {
	if _, err := Get("LolTips/test-que-no-existe-jamas"); !errors.Is(err, ErrNotFound) {
		t.Errorf("esperaba ErrNotFound, fue %v", err)
	}
}

func TestHint(t *testing.T) {
	if got := Hint("sk-ant-api03-xxxxxxxxxxxx4f2a"); got != "4f2a" {
		t.Errorf("Hint = %q, esperaba 4f2a", got)
	}
	if got := Hint("corto"); got != "" {
		t.Errorf("Hint de un secreto corto deberia ser vacio, fue %q", got)
	}
}

func TestTarget(t *testing.T) {
	if got := Target("Anthropic"); got != "LolTips/anthropic" {
		t.Errorf("Target = %q", got)
	}
	if got := Target(""); got != "LolTips/default" {
		t.Errorf("Target vacio = %q", got)
	}
}
