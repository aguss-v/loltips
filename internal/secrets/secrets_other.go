//go:build !windows

package secrets

// En plataformas sin almacen soportado el paquete compila pero no guarda nada.
// Existe para que `go build ./...` y los tests corran en el runner de Linux del
// CI; LolTips hoy solo se distribuye para Windows ([ADR 0008]).
//
// [ADR 0008]: docs/adr/0008-distribuir-un-solo-exe-sin-instalador.md

func Set(target, secret string) error   { return ErrUnsupported }
func Get(target string) (string, error) { return "", ErrUnsupported }
func Delete(target string) error        { return ErrUnsupported }
