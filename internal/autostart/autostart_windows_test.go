//go:build windows

package autostart

import (
	"os"
	"strings"
	"testing"
)

// El ciclo completo contra el registro de verdad: no hay forma honesta de
// probar esto con un doble, y la clave Run del usuario es inofensiva —la
// escribe cualquier programa sin permisos especiales—. El test deja todo como
// estaba, pase lo que pase.
func TestPrenderYApagar(t *testing.T) {
	antes, err := Enabled()
	if err != nil {
		t.Fatalf("Enabled fallo: %v", err)
	}
	t.Cleanup(func() {
		if antes {
			_ = Enable()
		} else {
			_ = Disable()
		}
	})

	if err := Enable(); err != nil {
		t.Fatalf("Enable fallo: %v", err)
	}
	on, err := Enabled()
	if err != nil {
		t.Fatalf("Enabled despues de Enable fallo: %v", err)
	}
	if !on {
		t.Error("despues de Enable, Enabled dijo que no")
	}

	if err := Disable(); err != nil {
		t.Fatalf("Disable fallo: %v", err)
	}
	on, err = Enabled()
	if err != nil {
		t.Fatalf("Enabled despues de Disable fallo: %v", err)
	}
	if on {
		t.Error("despues de Disable, Enabled dijo que si")
	}

	// Borrar dos veces no es un error: el resultado que se pedia ya se cumple.
	if err := Disable(); err != nil {
		t.Errorf("Disable sobre una entrada que no existe devolvio %v", err)
	}
}

// La ruta va entre comillas o Windows parte el comando en el primer espacio.
func TestEnableGuardaLaRutaEntreComillas(t *testing.T) {
	antes, _ := Enabled()
	t.Cleanup(func() {
		if !antes {
			_ = Disable()
		}
	})

	if err := Enable(); err != nil {
		t.Fatalf("Enable fallo: %v", err)
	}

	key, err := openRun(keyQueryValue)
	if err != nil {
		t.Fatalf("openRun fallo: %v", err)
	}
	defer procRegCloseKey.Call(key)

	stored, err := queryString(key, valueName)
	if err != nil {
		t.Fatalf("queryString fallo: %v", err)
	}
	if !strings.HasPrefix(stored, `"`) || !strings.HasSuffix(stored, `"`) {
		t.Errorf("la ruta guardada no esta entre comillas: %q", stored)
	}

	self, _ := os.Executable()
	if !samePath(unquote(stored), self) {
		t.Errorf("guardo %q, esperaba %q", unquote(stored), self)
	}
}

func TestSamePathIgnoraMayusculasYBarras(t *testing.T) {
	casos := [][2]string{
		{`C:\Archivos\loltips.exe`, `c:\archivos\loltips.exe`},
		{`C:/Archivos/loltips.exe`, `C:\Archivos\loltips.exe`},
		{`C:\Archivos\.\loltips.exe`, `C:\Archivos\loltips.exe`},
	}
	for _, c := range casos {
		if !samePath(c[0], c[1]) {
			t.Errorf("samePath(%q, %q) dijo que no", c[0], c[1])
		}
	}
	if samePath(`C:\a\loltips.exe`, `C:\b\loltips.exe`) {
		t.Error("dos rutas distintas no son la misma")
	}
}

func TestUnquote(t *testing.T) {
	if got := unquote(`"C:\x\y.exe"`); got != `C:\x\y.exe` {
		t.Errorf("unquote devolvio %q", got)
	}
	// Lo que escribio otra cosa puede venir sin comillas.
	if got := unquote(`C:\x\y.exe`); got != `C:\x\y.exe` {
		t.Errorf("unquote sin comillas devolvio %q", got)
	}
}
