package main

import (
	"reflect"
	"testing"
)

func TestParsearDispositivos(t *testing.T) {
	out := "* daemon started successfully\nList of devices attached\nVA1425A741395          device usb:1-1 product:V3H model:V3H device:V3H transport_id:1\n192.168.1.50:37123     device product:x model:I23M02 device:x\nABC unauthorized usb:1-2 transport_id:3\n"
	ds := parsearDispositivos(out)
	want := []Dispositivo{{"VA1425A741395", "device", "V3H"}, {"192.168.1.50:37123", "device", "I23M02"}, {"ABC", "unauthorized", ""}}
	if !reflect.DeepEqual(ds, want) {
		t.Fatalf("%+v", ds)
	}
}

func TestAdministradores(t *testing.T) {
	vacio := "Current Device Policy Manager state:\n  Immutable state:\n    mHasFeature=true\n\n  Enabled Device Admins (User 0, provisioningState: 0):\n\n  Stats:\n"
	if a := administradores(vacio); len(a) != 0 {
		t.Fatalf("sin admins y detecta %v", a)
	}
	con := "  Enabled Device Admins (User 0, provisioningState: 0):\n    com.sunmi.tmservice/.receiver.AdminReceiver:\n      uid=1000\n      testOnlyAdmin=false\n      policies:\n        wipe-data\n\n  Device Owner: \n    admin=ComponentInfo{com.x/com.x.Owner}\n"
	a := administradores(con)
	want := []string{"com.sunmi.tmservice/.receiver.AdminReceiver", "com.x/com.x.Owner"}
	if !reflect.DeepEqual(a, want) {
		t.Fatalf("%v", a)
	}
}

func TestContarCuentas(t *testing.T) {
	if n := contarCuentas("User UserInfo{0:Owner:c13}:\n  Accounts: 0\n"); n != 0 {
		t.Fatal(n)
	}
	if n := contarCuentas("  Accounts: 1\n    Account {name=x@gmail.com, type=com.google}\n"); n != 1 {
		t.Fatal(n)
	}
}

func TestElegirAssetRustDesk(t *testing.T) {
	as := []assetGitHub{
		{Nombre: "rustdesk-1.4.9-x86_64.exe"},
		{Nombre: "rustdesk-1.4.9-universal-signed.apk"},
		{Nombre: "rustdesk-1.4.9-aarch64-signed.apk"},
		{Nombre: "rustdesk-1.4.9-armv7-signed.apk"},
	}
	for abi, want := range map[string]string{
		"arm64-v8a":   "rustdesk-1.4.9-aarch64-signed.apk",
		"armeabi-v7a": "rustdesk-1.4.9-armv7-signed.apk",
		"mips":        "rustdesk-1.4.9-universal-signed.apk",
	} {
		a, ok := elegirAssetRustDesk(as, abi)
		if !ok || a.Nombre != want {
			t.Errorf("%s: %v", abi, a.Nombre)
		}
	}
}

func TestPaquetesConFallos(t *testing.T) {
	log := "--------- beginning of crash\nE AndroidRuntime: Process: com.google.android.partnersetup, PID: 1\nE AndroidRuntime: Process: com.b, PID: 2\nE AndroidRuntime: Process: com.b, PID: 3\n"
	if got := paquetesConFallos(log); !reflect.DeepEqual(got, []string{"com.b", "com.google.android.partnersetup"}) {
		t.Fatal(got)
	}
}
