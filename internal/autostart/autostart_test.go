package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// El instalador y este paquete escriben la MISMA entrada del registro, cada
// uno por su lado: installer/loltips.iss cuando alguien tilda la tarea de
// arranque, y [Enable] cuando tilda la casilla del panel. El panel despues lee
// esa entrada con [Enabled] sin saber quien la puso.
//
// Si los literales se separan, nada falla a la vista: la casilla del panel
// simplemente deja de ver lo que escribio el instalador y dice que el arranque
// esta apagado cuando esta prendido. Eso no lo encuentra nadie leyendo el
// codigo, porque las dos puntas estan en archivos de lenguajes distintos.
//
// Este test es lo unico que las mantiene juntas.
func TestElInstaladorUsaLasMismasConstantes(t *testing.T) {
	ruta := filepath.Join("..", "..", "installer", "loltips.iss")
	data, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", ruta, err)
	}
	iss := string(data)

	casos := []struct {
		que    string
		buscar string
		porque string
	}{
		{
			que:    "la clave en [Registry]",
			buscar: `Subkey: "` + runKey + `"`,
			porque: "es donde el instalador escribe, y donde Enabled lee",
		},
		{
			que:    "el nombre del valor en [Registry]",
			buscar: `ValueName: "` + valueName + `"`,
			porque: "con otro nombre, el panel no ve lo que puso el instalador",
		},
		{
			que:    "la clave en el [Code] del desinstalador",
			buscar: `'` + runKey + `'`,
			porque: "sin esto queda una entrada apuntando a un .exe borrado",
		},
		{
			que:    "el nombre del valor en el [Code] del desinstalador",
			buscar: `'` + valueName + `'`,
			porque: "sin esto queda una entrada apuntando a un .exe borrado",
		},
		{
			que:    "la ruta entre comillas",
			buscar: `"""{app}\loltips.exe"""`,
			porque: "sin comillas Windows parte el comando en el primer espacio",
		},
	}

	for _, c := range casos {
		if !strings.Contains(iss, c.buscar) {
			t.Errorf("installer/loltips.iss no tiene %s.\n  esperaba encontrar: %s\n  porque: %s",
				c.que, c.buscar, c.porque)
		}
	}
}
