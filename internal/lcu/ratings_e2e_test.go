package lcu

import (
	"context"
	"os"
	"testing"
	"time"
)

// Los numeros con los que Riot describe a cada campeon vienen de un endpoint
// del cliente, asi que ningun test con servidor falso prueba lo que importa:
// que el JSON de HOY siga teniendo esos campos donde los esperamos. Si Riot
// renombra "playstyleInfo", esto es lo unico que se entera.
//
// Opt-in, porque necesita el cliente de LoL abierto:
//
//	$env:LOLTIPS_LCU_E2E = "1"
//	go test ./internal/lcu/ -run RatingsReales -v
func TestRatingsReales(t *testing.T) {
	if os.Getenv("LOLTIPS_LCU_E2E") != "1" {
		t.Skip("necesita el cliente de LoL abierto; poner LOLTIPS_LCU_E2E=1")
	}

	// Que el cliente este cerrado no es un defecto del codigo: es que falta
	// una condicion del entorno. Saltearlo, no fallar.
	candidatos, err := DiscoverAll()
	if err != nil || len(candidatos) == 0 {
		t.Skipf("hace falta el cliente de LoL abierto: %v", err)
	}
	client, err := NewClient(candidatos[0])
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Tres campeones muy distintos: una maga fragil, un tanque y un tirador.
	for _, c := range []struct {
		id   int
		name string
	}{{103, "Ahri"}, {54, "Malphite"}, {222, "Jinx"}} {
		r := client.Ratings(ctx, c.id)
		if !r.Known() {
			t.Errorf("%s: el cliente no devolvio ratings", c.name)
			continue
		}
		if r.DamageType == "" {
			t.Errorf("%s: sin tipo de daño", c.name)
		}
		t.Logf("%-9s daño=%d aguante=%d cc=%d movilidad=%d  %s",
			c.name, r.Damage, r.Durability, r.CrowdControl, r.Mobility, r.DamageType)
	}

	// La cache tiene que haber guardado los tres, asi que el segundo pedido de
	// cualquiera de ellos no sale a la red.
	//
	// Se mira el mapa y no el tiempo: medir que el segundo pedido tarde menos
	// de unos milisegundos convierte una pausa del recolector de basura en un
	// test roto, y un test que falla por motivos falsos se termina ignorando.
	client.ratingsMu.RLock()
	cacheados := len(client.ratings)
	client.ratingsMu.RUnlock()
	if cacheados != 3 {
		t.Errorf("la cache tiene %d campeones y esperaba 3", cacheados)
	}
}
