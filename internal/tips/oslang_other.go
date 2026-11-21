//go:build !windows

package tips

import "os"

// SystemLanguage devuelve el idioma del sistema fuera de Windows, leyendo las
// variables de entorno de siempre. Existe para que el paquete compile y se
// pueda testear en el CI de Linux.
func SystemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return ""
}
