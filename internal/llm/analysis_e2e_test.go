package llm

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aguss-v/loltips/internal/config"
)

// La lectura de la partida contra el proveedor de verdad.
//
// Ningun test con servidor falso dice lo unico que importa aca: si lo que
// vuelve **sirve**. El prompt pide tres oraciones sobre diez campeones y eso
// se juzga leyendolo, no contando lineas. Corre con -v y se lee la salida.
//
//	$env:LOLTIPS_LLM_E2E = "1"
//	go test ./internal/llm/ -run LecturaReal -v
func TestLecturaReal(t *testing.T) {
	if os.Getenv("LOLTIPS_LLM_E2E") != "1" {
		t.Skip("necesita un proveedor configurado; poner LOLTIPS_LLM_E2E=1")
	}
	settings, _ := config.Load()
	r, err := New(settings)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	req := AnalysisRequest{
		Lang: "es", MyChamp: "Vayne", MyRole: "TOP",
		Allies: []Champ{
			{Name: "Vayne", Role: "TOP", Damage: 3, Durability: 1, CrowdCtl: 1, Mobility: 3, DamageType: "physical"},
			{Name: "Viego", Role: "JGL", Damage: 3, Durability: 2, CrowdCtl: 1, Mobility: 3, DamageType: "physical"},
		},
		Enemies: []Champ{
			{Name: "Malphite", Damage: 1, Durability: 3, CrowdCtl: 3, Mobility: 1, DamageType: "magic"},
			{Name: "Renekton", Damage: 3, Durability: 2, CrowdCtl: 2, Mobility: 2, DamageType: "physical"},
			{Name: "Shaco", Damage: 3, Durability: 1, CrowdCtl: 2, Mobility: 3, DamageType: "physical"},
			{Name: "Ekko", Damage: 3, Durability: 1, CrowdCtl: 2, Mobility: 3, DamageType: "magic"},
			{Name: "Lux", Damage: 3, Durability: 1, CrowdCtl: 3, Mobility: 1, DamageType: "magic"},
		},
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lineas, err := r.Analyze(ctx, req)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(lineas) == 0 || len(lineas) > maxAnalysisLines {
		t.Errorf("devolvio %d lineas y el tope es %d", len(lineas), maxAnalysisLines)
	}
	// Lo unico verificable sin leerlo: que no se corte a mitad de palabra y
	// que no nombre un campeon que no le pasamos.
	for _, l := range lineas {
		if n := len([]rune(l)); n > maxAnalysisRunes+3 {
			t.Errorf("quedo en %d runas, el tope es %d: %q", n, maxAnalysisRunes, l)
		}
		// Que recorte no es un error: el modelo se pasa del largo pedido mas
		// o menos siempre. Se avisa para que quien corra esto vea si el
		// prompt hay que ajustarlo.
		if strings.HasSuffix(l, "...") {
			t.Logf("AVISO: se recorto una linea, el modelo se paso del largo pedido: %q", l)
		}
	}
	for _, intruso := range []string{"Yasuo", "Teemo", "Zed", "Jinx"} {
		for _, l := range lineas {
			if strings.Contains(l, intruso) {
				t.Errorf("nombro a %s, que no esta en la composicion: %q", intruso, l)
			}
		}
	}
	t.Logf("en %v, con %s:", time.Since(start).Round(time.Millisecond), r.Name())
	for i, l := range lineas {
		t.Logf("  %d. %s", i+1, l)
	}
}
