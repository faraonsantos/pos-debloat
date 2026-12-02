package main

import (
	"encoding/json"
	"strings"
)

// Perfil describe qué se hace con un modelo de terminal.
//
// Las listas salen de los scripts probados en cada aparato:
//   - Sunmi V3H: ../pos-terminal-setup.sh
//   - iMin Swift 2 Pro: scripts-varios/imin-swift2-pro-debloat.sh
//
// Si cambias una lista aquí, cámbiala también en el script correspondiente.
type Perfil struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	// Subcadenas (en minúsculas) que deben aparecer en fabricante, marca o modelo.
	Huellas []string `json:"huellas"`
	// Se desinstalan para el usuario 0, en este orden.
	Desinstalar []string `json:"desinstalar"`
	// Familia Play Services: se quita al final, si no fallan las apps de Google que quedan.
	PlayServices []string `json:"play_services"`
	// Se deshabilitan (pm disable-user): sin Play Services fallan en bucle.
	Deshabilitar []string `json:"deshabilitar"`
	// pm uninstall -k (conserva datos y caché del paquete).
	ConservarDatos bool `json:"conservar_datos"`
	// Paquete del servicio de impresora, para comprobar que sigue ahí al final.
	Impresora string `json:"impresora"`
	// Paquetes que este terminal necesita y no se tocan nunca, además de los de bootloop.
	Proteger []string `json:"proteger"`
}

// Quitar cualquiera de estos deja el terminal en bootloop: system_server no arranca y
// solo se sale con un restablecimiento de fábrica. Comprobado en vivo y en el código de AOSP.
var bootloop = []string{
	"com.google.android.packageinstaller",
	"com.google.android.permissioncontroller",
	"com.google.android.ext.services",
	"com.google.android.ext.shared",
	"com.google.android.sdksandbox",
	"com.google.android.connectivity.resources",
}

var perfiles = []Perfil{
	{
		ID:      "sunmi-v3h",
		Nombre:  "Sunmi V3H",
		Huellas: []string{"sunmi"},
		Desinstalar: []string{
			// Control remoto / MDM de Sunmi
			"com.sunmi.remotecontrol.pro", // Remote Assistance (device admin, captura e inyección)
			"com.sunmi.tmservice",         // TMS / Unified SDK (device admin, MASTER_CLEAR)
			"com.sunmi.osmanager",         // OS Manager
			"sunmi.remotemanager",         // canal push de gestión remota
			"com.sunmi.monitor",           // Pos Steward
			"com.sunmi.baseservice",
			"com.sunmi.ota",
			"woyou.market", // App Store de Sunmi
			"com.qualcomm.qti.remoteSimlockAuth",
			"com.android.managedprovisioning",
			"com.android.remoteprovisioner",
			"com.gemalto.odc.lpa.consumer.app", // eSIM LPA de Thales/Gemalto
			"com.sunmi.dataService",            // telemetría de Sunmi
			// Apps de Google
			"com.google.android.apps.youtube.music",
			"com.google.android.apps.photos",
			"com.google.android.apps.maps",
			"com.google.android.apps.tachyon",
			"com.google.android.youtube",
			"com.google.android.videos",
			"com.google.android.keep",
			"com.google.android.gm",
			"com.google.android.googlequicksearchbox",
			"com.google.android.calendar",
			"com.google.android.apps.docs",
			"com.android.chrome",
			"com.google.android.projection.gearhead",
			"com.google.android.apps.wellbeing",
			"com.google.android.apps.safetyhub",
			"com.google.android.apps.restore",
			"com.google.android.feedback",
			"com.android.egg",
			"com.google.android.printservice.recommendation",
			"com.google.android.apps.messaging",
			"com.google.android.dialer",
			"com.google.android.contacts",
			"com.google.android.deskclock",
			"com.google.android.apps.turbo",
		},
		PlayServices: []string{
			"com.google.android.gms.supervision",
			"com.google.android.gms.location.history",
			"com.android.vending",
			"com.google.android.gms",
			"com.google.android.gsf",
		},
		Deshabilitar: []string{
			"com.google.android.partnersetup",
			"com.google.android.setupwizard",
		},
		Impresora: "woyou.aidlservice.jiuiv5",
		Proteger: []string{
			"woyou.aidlservice.jiuiv5", "com.sunmi.printer.firmware", "com.sunmi.scanner",
			"com.sunmi.pay.hardware_v3", "com.sunmi.cit", "com.sunmi.factory.tool",
			"com.sunmi.toolbox", "com.android.bluetooth", "com.google.android.webview",
		},
	},
	{
		ID:      "imin-swift2-pro",
		Nombre:  "iMin Swift 2 Pro",
		Huellas: []string{"imin", "i23m0"},
		Desinstalar: []string{
			"com.google.android.apps.youtube.music",
			"com.google.android.apps.photos",
			"com.google.android.apps.maps",
			"com.google.android.apps.tachyon",
			"com.google.android.youtube",
			"com.google.android.videos",
			"com.google.android.keep",
			"com.google.android.gm",
			"com.google.android.googlequicksearchbox",
			"com.google.android.calendar",
			"com.google.android.apps.docs",
			"com.android.chrome",
			"com.google.android.projection.gearhead",
			"com.google.android.apps.wellbeing",
			"com.google.android.apps.safetyhub",
			"com.google.android.apps.restore",
			"com.google.android.feedback",
			"com.android.fmradio",
			"com.android.egg",
			"com.google.android.printservice.recommendation",
		},
		PlayServices: []string{
			"com.google.android.gms.supervision",
			"com.google.android.gms.location.history",
			"com.android.vending",
			"com.google.android.gms",
			"com.google.android.gsf",
		},
		Deshabilitar: []string{
			"com.neostra.update",                // actualizador OTA de iMin
			"com.google.android.euicc",          // gestor eSIM: falla en bucle sin GSF
			"com.google.android.apps.messaging", // sin SIM en uso
			"com.google.android.dialer",         // sin SIM en uso
			"com.android.stk",                   // SIM Toolkit
			"com.google.android.setupwizard",    // deja la notificación fija de "finalizar configuración"
			"com.google.android.partnersetup",   // falla en bucle sin GSF
		},
		ConservarDatos: true,
		Impresora:      "com.imin.printerservice",
		Proteger: []string{
			"com.imin.printerservice", "com.imin.logger", "com.android.bluetooth",
			"com.google.android.inputmethod.latin", "com.google.android.webview",
			"com.android.nfc", "com.android.se", "com.android.managedprovisioning",
		},
	},
}

// Coincide indica si las propiedades del aparato encajan con el perfil.
func (p Perfil) Coincide(fabricante, marca, modelo string) bool {
	texto := strings.ToLower(fabricante + " " + marca + " " + modelo)
	for _, h := range p.Huellas {
		if strings.Contains(texto, h) {
			return true
		}
	}
	return false
}

// TodosAQuitar devuelve los paquetes a desinstalar, con Play Services al final.
func (p Perfil) TodosAQuitar() []string {
	return append(append([]string{}, p.Desinstalar...), p.PlayServices...)
}

// perfilesJSON es lo que lleva la skill de Claude Code (perfiles.json), generado desde aquí.
func perfilesJSON() []byte {
	b, _ := json.MarshalIndent(struct {
		Nota     string   `json:"_nota"`
		Bootloop []string `json:"bootloop"`
		Perfiles []Perfil `json:"perfiles"`
	}{
		Nota:     "Generado desde asistente/perfiles.go con: go run ./asistente -exportar-perfiles. No editar a mano.",
		Bootloop: bootloop,
		Perfiles: perfiles,
	}, "", "  ")
	return append(b, '\n')
}
