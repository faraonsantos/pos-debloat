package main

import (
	"bytes"
	"os"
	"testing"
)

func TestNingunPerfilTocaPaquetesProtegidos(t *testing.T) {
	for _, p := range perfiles {
		prohibidos := map[string]bool{}
		for _, x := range append(append([]string{}, bootloop...), p.Proteger...) {
			prohibidos[x] = true
		}
		vistos := map[string]bool{}
		for _, x := range append(p.TodosAQuitar(), p.Deshabilitar...) {
			if prohibidos[x] {
				t.Errorf("%s: %s está protegido y no se puede quitar ni deshabilitar", p.ID, x)
			}
			if vistos[x] {
				t.Errorf("%s: %s repetido", p.ID, x)
			}
			vistos[x] = true
		}
	}
}

func TestCoincide(t *testing.T) {
	sunmi, imin := perfiles[0], perfiles[1]
	if !sunmi.Coincide("SUNMI", "SUNMI", "V3H") || sunmi.Coincide("iMin", "iMin", "I23M02") {
		t.Error("huellas de Sunmi")
	}
	if !imin.Coincide("alps", "alps", "I23M02") || !imin.Coincide("iMin", "", "") || imin.Coincide("SUNMI", "SUNMI", "V3") {
		t.Error("huellas de iMin")
	}
}

// La skill lleva su propia copia de las listas; tiene que coincidir con perfiles.go.
func TestSkillSincronizada(t *testing.T) {
	ruta := "../.claude/skills/preparar-tpv/perfiles.json"
	actual, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, perfilesJSON()) {
		t.Fatalf("%s no coincide con perfiles.go; regenera con: go run . -exportar-perfiles > %s", ruta, ruta)
	}
}
