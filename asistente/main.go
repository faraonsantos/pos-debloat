// Asistente para dejar un TPV Android (Sunmi V3H, iMin Swift 2 Pro) limpio: restablecer de
// fábrica, preparar la depuración, quitar el control remoto y Google, e instalar RustDesk.
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

const totalPasos = 10

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-exportar-perfiles" {
		os.Stdout.Write(perfilesJSON())
		return
	}
	prepararConsola()
	defer func() {
		if pausaAlSalir {
			esperarIntro("Pulsa Intro para cerrar")
		}
	}()

	fmt.Println(color("1;36", "\n  Asistente de limpieza de TPV · pos-debloat "+version))
	info("Te guío paso a paso. Lo que hay que hacer en el terminal va numerado;")
	info("cuando lo tengas, pulsa Intro aquí. Ctrl+C para salir en cualquier momento.")

	// 1. Terminal
	titulo(1, totalPasos, "Terminal")
	nombres := make([]string, len(perfiles))
	for i, p := range perfiles {
		nombres[i] = p.Nombre
	}
	perfil := perfiles[elegir("¿Qué terminal vas a preparar?", nombres)]
	ok("%s", perfil.Nombre)

	// 2. adb
	titulo(2, totalPasos, "adb en este ordenador")
	a := &ADB{Ruta: prepararADB()}

	inicio := elegir("¿Por dónde empezamos?", []string{
		"Desde el principio: restablecer de fábrica (recomendado)",
		"Ya está restablecido, sin cuenta de Google y con la depuración activada",
	})
	if inicio == 0 {
		restablecer(a, perfil)
		primerArranque()
		titulo(6, totalPasos, "Opciones de desarrollador")
		opcionesDesarrollador(true)
	} else {
		info("Saltamos el restablecimiento.")
	}

	// 7. Conexión
	titulo(7, totalPasos, "Conectar al ordenador")
	conectar(a)

	// 8. Comprobaciones
	titulo(8, totalPasos, "Comprobaciones")
	if !comprobar(a, perfil) {
		return
	}

	// 9. Limpieza
	titulo(9, totalPasos, "Quitar control remoto, Google y Play Services")
	if !limpiar(a, perfil) {
		return
	}

	// 10. Apps y verificación
	titulo(10, totalPasos, "RustDesk y verificación")
	instalarApps(a)
	verificar(a, perfil)
	if confirmar("¿Reinicio el terminal para comprobar que todo se mantiene?", true) {
		reiniciarYVerificar(a, perfil)
	}
	final(perfil)
}

func prepararADB() string {
	if r := buscarADB(); r != "" {
		ok("adb: %s", r)
		return r
	}
	aviso("No encuentro adb en este ordenador.")
	if !confirmar("¿Descargo las platform-tools oficiales de Google (unos 7 MB)?", true) {
		fallo("Sin adb no puedo seguir. Instálalo y vuelve a abrir el asistente.")
		os.Exit(1)
	}
	r, err := descargarADB()
	if err != nil {
		fallo("No se pudo descargar: %v", err)
		os.Exit(1)
	}
	ok("adb descargado en %s", r)
	return r
}

// ---------- 3-5: restablecer, primer arranque, opciones de desarrollador ----------

func restablecer(a *ADB, p Perfil) {
	titulo(3, totalPasos, "Restablecer de fábrica")
	metodo := elegir("¿El terminal arranca y puedes entrar en Ajustes?", []string{
		"Sí: activo la depuración USB y el ordenador lo manda a recovery (recomendado)",
		"No (no arranca o está bloqueado): entro en recovery con los botones",
	})

	if metodo == 0 {
		info("Primero, en el terminal tal y como está ahora:")
		opcionesDesarrollador(false)
		conectarUSB(a)
		aviso("Se va a BORRAR TODO lo que hay en el terminal (%s, %s).", a.Serial, p.Nombre)
		if !confirmar("¿Lo mando a recovery?", true) {
			fallo("Cancelado.")
			os.Exit(1)
		}
		if out, err := a.En("reboot", "recovery"); err != nil {
			aviso("adb respondió: %s", out)
			aviso("Si no ha entrado en recovery, hazlo con los botones:")
			instruccionesBotones()
		} else {
			ok("Reiniciando en recovery...")
		}
		a.Serial = ""
	} else {
		instruccionesBotones()
	}

	titulo(4, totalPasos, "Menú de recovery")
	instrucciones(
		"Si sale el robot tumbado con \"No command\": mantén pulsado POWER y, sin soltarlo, da un toque a VOLUMEN ARRIBA. Suelta los dos.",
		"En el menú: los botones de volumen mueven la selección y POWER elige.",
		"Elige \"Wipe data/factory reset\" y después \"Factory data reset\" (o \"Yes\").",
		"Cuando termine (abajo pone \"Data wipe complete\"), elige \"Reboot system now\".",
	)
	info("Si el menú no aparece, repite el toque de Power + Volumen arriba en la pantalla \"No command\".")
	esperarIntro("Cuando el terminal esté reiniciando")
}

func instruccionesBotones() {
	instrucciones(
		"Apaga el terminal del todo (mantén POWER → Apagar).",
		"Mantén pulsados a la vez POWER y VOLUMEN ARRIBA hasta que salga el logo, y suelta.",
		"Si arranca normal en vez de entrar en recovery, apágalo y prueba con POWER + VOLUMEN ABAJO.",
	)
	info("Si sale un menú \"Select Boot Mode\": volumen arriba para marcar \"Recovery Mode\" y volumen abajo para entrar.")
}

func primerArranque() {
	titulo(5, totalPasos, "Primer arranque (sin cuenta de Google)")
	instrucciones(
		"Espera a que arranque: el primer arranque tras borrar tarda unos minutos.",
		"Elige el idioma y conéctate a la wifi (la misma que este ordenador si vas a usar la depuración inalámbrica).",
		"NO añadas ninguna cuenta de Google: pulsa \"Omitir\" / \"Saltar\" en todas las pantallas de cuenta y de servicios.",
		"No pongas bloqueo de pantalla (PIN o patrón).",
		"Termina el asistente hasta llegar al escritorio.",
	)
	esperarIntro("Cuando estés en el escritorio")
}

// opcionesDesarrollador pide activar la depuración (y la inalámbrica si se pide).
func opcionesDesarrollador(inalambrica bool) {
	pasos := []string{
		"Ajustes → Acerca del dispositivo (o del teléfono) → toca 7 veces seguidas \"Número de compilación\" hasta que diga que ya eres desarrollador.",
		"Ajustes → Sistema → Opciones para desarrolladores (si no está ahí, búscalo con la lupa de Ajustes).",
		"Activa \"Depuración USB\" y acepta el aviso.",
	}
	if inalambrica {
		pasos = append(pasos, "Activa también \"Depuración inalámbrica\" y acepta \"Permitir\" (hace falta estar en una wifi).")
	}
	pasos = append(pasos, "Conecta el terminal a este ordenador con el cable USB.")
	instrucciones(pasos...)
	esperarIntro("Cuando esté conectado")
}

// ---------- 7: conexión ----------

func conectar(a *ADB) {
	if a.Serial != "" && a.Estado() == "device" {
		ok("Conectado: %s", a.Serial)
		return
	}
	modo := elegir("¿Cómo lo conectamos?", []string{
		"Cable USB (recomendado: aguanta los reinicios)",
		"Depuración inalámbrica (misma wifi que este ordenador)",
	})
	if modo == 0 {
		conectarUSB(a)
	} else {
		conectarInalambrico(a, true)
	}
}

// conectarUSB espera un dispositivo autorizado por cable y lo elige.
func conectarUSB(a *ADB) {
	avisado := false
	for {
		var listos []Dispositivo
		sinAutorizar := false
		for _, d := range a.Dispositivos() {
			switch d.Estado {
			case "device":
				if !strings.Contains(d.Serial, ":") { // los inalámbricos van como ip:puerto
					listos = append(listos, d)
				}
			case "unauthorized":
				sinAutorizar = true
			}
		}
		if len(listos) == 1 {
			a.Serial, a.Inalambrico = listos[0].Serial, false
			ok("Conectado por USB: %s %s", listos[0].Serial, listos[0].Modelo)
			return
		}
		if len(listos) > 1 {
			op := make([]string, len(listos))
			for i, d := range listos {
				op[i] = d.Serial + " " + d.Modelo
			}
			d := listos[elegir("Hay varios dispositivos conectados. ¿Cuál es el TPV?", op)]
			a.Serial, a.Inalambrico = d.Serial, false
			ok("Conectado por USB: %s", d.Serial)
			return
		}
		if sinAutorizar {
			if !avisado {
				aviso("En la pantalla del terminal ha salido \"¿Permitir depuración USB?\": marca \"Permitir siempre desde este ordenador\" y pulsa Permitir.")
				avisado = true
			}
			dormir(2 * time.Second)
			continue
		}
		aviso("No veo ningún terminal por USB.")
		info("Revisa el cable (que sea de datos, no solo de carga) y que la depuración USB esté activada.")
		info("En Windows puede faltar el driver USB; en ese caso usa la depuración inalámbrica.")
		switch elegir("¿Qué hacemos?", []string{"Volver a buscar", "Usar la depuración inalámbrica"}) {
		case 1:
			conectarInalambrico(a, true)
			return
		}
	}
}

var reIPPuerto = regexp.MustCompile(`^[0-9a-fA-F.:\[\]]+:\d+$`)

func pedirIPPuerto(prompt string) string {
	for {
		s := strings.ReplaceAll(preguntar(prompt), " ", "")
		if reIPPuerto.MatchString(s) {
			return s
		}
		aviso("Escríbelo como IP:puerto, por ejemplo 192.168.1.50:37123")
	}
}

// conectarInalambrico vincula (si hace falta) y conecta por depuración inalámbrica.
func conectarInalambrico(a *ADB, vincular bool) {
	for {
		if vincular {
			instrucciones(
				"En el terminal: Opciones para desarrolladores → Depuración inalámbrica (actívala si no lo está) → entra en ella.",
				"Pulsa \"Vincular dispositivo con código de vinculación\". Sale un código de 6 cifras y una IP:puerto.",
			)
			dir := pedirIPPuerto("IP:puerto de la ventana de vinculación")
			codigo := preguntar("Código de 6 cifras")
			out, err := a.Ejecutar("pair", dir, codigo)
			if err != nil || !strings.Contains(strings.ToLower(out), "success") {
				fallo("No se pudo vincular: %s", out)
				info("El código caduca enseguida; vuelve a abrir la ventana de vinculación.")
				continue
			}
			ok("Vinculado")
		}
		info("Cierra la ventana de vinculación. En la pantalla de Depuración inalámbrica pone \"Dirección IP y puerto\".")
		dir := pedirIPPuerto("Dirección IP y puerto")
		out, _ := a.Ejecutar("connect", dir)
		a.Serial, a.Inalambrico = dir, true
		if a.Estado() == "device" {
			ok("Conectado por wifi: %s", dir)
			return
		}
		fallo("No conecta: %s", out)
		vincular = confirmar("¿Vuelvo a vincular con un código nuevo?", false)
	}
}

// asegurarConexion recupera la conexión si se ha caído (system_server reinicia al
// instalar sin Play Services, y eso corta la depuración inalámbrica).
func asegurarConexion(a *ADB) {
	if a.EsperarArranque(90 * time.Second) {
		return
	}
	aviso("He perdido el terminal.")
	if a.Inalambrico {
		info("Vuelve a activar la depuración inalámbrica: el puerto cambia cada vez.")
		conectarInalambrico(a, false)
	} else {
		info("Comprueba el cable y que la pantalla esté encendida.")
		conectarUSB(a)
	}
	a.EsperarArranque(120 * time.Second)
}

// ---------- 8: comprobaciones ----------

func comprobar(a *ADB, p Perfil) bool {
	fab, marca, modelo := a.Prop("ro.product.manufacturer"), a.Prop("ro.product.brand"), a.Prop("ro.product.model")
	android, abi := a.Prop("ro.build.version.release"), a.Prop("ro.product.cpu.abi")
	info("Terminal: %s %s (%s), Android %s, %s", fab, modelo, marca, android, abi)
	if !p.Coincide(fab, marca, modelo) {
		aviso("No parece un %s.", p.Nombre)
		if !confirmar("¿Seguir con la limpieza de "+p.Nombre+" de todos modos?", false) {
			return false
		}
	} else {
		ok("Es un %s", p.Nombre)
	}

admins:
	for {
		admins := administradores(a.Shell("dumpsys", "device_policy"))
		if len(admins) == 0 {
			ok("Sin administradores de dispositivo")
			break
		}
		aviso("Hay administradores de dispositivo activos (impiden desinstalar su app y adb no puede quitarlos):")
		for _, ad := range admins {
			info("  · %s", ad)
		}
		instrucciones("En el terminal: Ajustes → Seguridad → (Más ajustes de seguridad) → Administradores de dispositivos → entra en cada uno → Desactivar.")
		switch elegir("¿Qué hacemos?", []string{"Ya los he desactivado, vuelve a mirar", "Seguir igualmente", "Salir"}) {
		case 1:
			break admins
		case 2:
			return false
		}
	}
	if n := contarCuentas(a.Shell("dumpsys", "account")); n > 0 {
		aviso("Hay %d cuenta(s) en el terminal. Lo suyo es quitarlas antes (Ajustes → Cuentas).", n)
		if !confirmar("¿Seguir igualmente?", false) {
			return false
		}
	} else {
		ok("Sin cuentas")
	}
	return true
}

var reCuentas = regexp.MustCompile(`Accounts:\s*(\d+)`)

func contarCuentas(dumpsys string) int {
	total := 0
	for _, m := range reCuentas.FindAllStringSubmatch(dumpsys, -1) {
		var n int
		fmt.Sscan(m[1], &n)
		total += n
	}
	return total
}

// ---------- 9: limpieza ----------

func limpiar(a *ADB, p Perfil) bool {
	instalados := a.Paquetes()
	var quitar, deshab []string
	for _, pkg := range p.TodosAQuitar() {
		if instalados[pkg] {
			quitar = append(quitar, pkg)
		}
	}
	for _, pkg := range p.Deshabilitar {
		if instalados[pkg] {
			deshab = append(deshab, pkg)
		}
	}
	info("De la lista de %s, en este terminal hay %d paquetes para desinstalar y %d para deshabilitar.",
		p.Nombre, len(quitar), len(deshab))
	info("Todo es reversible (cmd package install-existing / pm enable) y un restablecimiento lo devuelve todo.")
	if !confirmar("¿Empiezo?", true) {
		return false
	}

	errores := 0
	for _, pkg := range quitar {
		args := []string{"pm", "uninstall"}
		if p.ConservarDatos {
			args = append(args, "-k")
		}
		out := a.Shell(append(args, "--user", "0", pkg)...)
		if strings.Contains(out, "Success") {
			ok("%s", pkg)
		} else {
			errores++
			fallo("%s: %s", pkg, out)
		}
	}
	for _, pkg := range deshab {
		out := a.Shell("pm", "disable-user", "--user", "0", pkg)
		if strings.Contains(out, "disabled") {
			ok("deshabilitado %s", pkg)
		} else {
			errores++
			fallo("%s: %s", pkg, out)
		}
	}
	if errores > 0 {
		aviso("%d paquetes no se pudieron tocar; se revisan en la verificación.", errores)
	}

	// Android guarda el estado de --user 0 con retardo. Si system_server cae antes (el primer
	// install sin Play Services lo tumba una vez), las desinstalaciones se pierden.
	info("Esperando 30 s a que Android guarde los cambios...")
	dormir(30 * time.Second)
	a.Shell("sync")
	return true
}

// ---------- 10: apps y verificación ----------

func instalarApps(a *ADB) {
	// Sin verificador de paquetes, que no intente verificar los install por adb.
	a.Shell("settings", "put", "global", "verifier_verify_adb_installs", "0")

	rust := apkLocal("rustdesk")
	if rust != "" {
		info("RustDesk: uso %s", rust)
	} else {
		var err error
		rust, err = descargarRustDesk(a.Prop("ro.product.cpu.abi"))
		if err != nil {
			fallo("No se pudo descargar RustDesk: %v", err)
			rust = pedirRuta("Ruta del APK de RustDesk (Intro para saltar)")
		}
	}
	if rust != "" {
		instalar(a, rust, paqueteRustDesk)
	}

	loy := apkLocal("loyverse")
	if loy != "" {
		if !confirmar("He encontrado "+loy+". ¿Instalo Loyverse también?", true) {
			loy = ""
		}
	} else {
		loy = pedirRuta("Ruta del APK de Loyverse si quieres instalarlo (Intro para saltar)")
	}
	if loy != "" {
		instalar(a, loy, paqueteLoyverse)
	}
}

func pedirRuta(prompt string) string {
	for {
		r := strings.Trim(preguntar(prompt), `"'`)
		if r == "" {
			return ""
		}
		if _, err := os.Stat(r); err == nil {
			return r
		}
		aviso("No existe: %s", r)
	}
}

func instalar(a *ADB, apk, paquete string) bool {
	for intento := 1; intento <= 3; intento++ {
		out, _ := a.En("install", "-r", apk)
		if strings.Contains(out, "Success") {
			break
		}
		// El primer install sin verificador tumba system_server una vez; se recupera solo.
		aviso("Intento %d: %s", intento, ultimaLinea(out))
		info("Esperando a que el terminal se recupere...")
		dormir(15 * time.Second)
		asegurarConexion(a)
	}
	if a.Paquetes()[paquete] {
		ok("Instalado %s", paquete)
		a.Shell("cmd", "deviceidle", "whitelist", "+"+paquete) // que Android no lo duerma
		return true
	}
	fallo("No se pudo instalar %s", apk)
	return false
}

func ultimaLinea(s string) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	return ls[len(ls)-1]
}

// verificar comprueba el resultado y repite lo que haya vuelto.
func verificar(a *ADB, p Perfil) bool {
	info("Comprobando...")
	todoBien := true
	for ronda := 1; ronda <= 2; ronda++ {
		instalados := a.Paquetes()
		var vueltos []string
		for _, pkg := range p.TodosAQuitar() {
			if instalados[pkg] {
				vueltos = append(vueltos, pkg)
			}
		}
		if len(vueltos) == 0 {
			break
		}
		if ronda == 2 {
			fallo("Siguen instalados: %s", strings.Join(vueltos, ", "))
			todoBien = false
			break
		}
		aviso("Han vuelto %d paquetes (el reinicio de system_server llegó antes de guardar); los quito otra vez.", len(vueltos))
		for _, pkg := range vueltos {
			args := []string{"pm", "uninstall"}
			if p.ConservarDatos {
				args = append(args, "-k")
			}
			a.Shell(append(args, "--user", "0", pkg)...)
		}
		dormir(30 * time.Second)
		a.Shell("sync")
	}

	deshab := a.Paquetes("-d")
	instalados := a.Paquetes()
	var activos []string
	for _, pkg := range p.Deshabilitar {
		if instalados[pkg] && !deshab[pkg] {
			activos = append(activos, pkg)
		}
	}
	if len(activos) > 0 {
		fallo("Siguen habilitados: %s", strings.Join(activos, ", "))
		todoBien = false
	}

	if p.Impresora != "" {
		if instalados[p.Impresora] {
			ok("Servicio de impresora presente (%s)", p.Impresora)
		} else {
			fallo("No está el servicio de impresora %s", p.Impresora)
			todoBien = false
		}
	}
	if !instalados[paqueteRustDesk] {
		fallo("RustDesk no está instalado")
		todoBien = false
	}
	if len(administradores(a.Shell("dumpsys", "device_policy"))) > 0 {
		fallo("Hay administradores de dispositivo activos")
		todoBien = false
	}
	if todoBien {
		ok("Todo en orden")
	}
	return todoBien
}

func reiniciarYVerificar(a *ADB, p Perfil) {
	a.En("reboot")
	info("Reiniciando...")
	dormir(10 * time.Second)
	if a.Inalambrico {
		info("Al reiniciar se apaga la depuración inalámbrica: cuando arranque, vuelve a activarla.")
		esperarIntro("Cuando esté activada")
		conectarInalambrico(a, false)
	}
	if !a.EsperarArranque(4 * time.Minute) {
		aviso("No ha vuelto en 4 minutos.")
		asegurarConexion(a)
	}
	dormir(20 * time.Second) // que arranquen los servicios y salgan los fallos si los hay
	ok("Ha arrancado")
	verificar(a, p)
	if crashes := paquetesConFallos(a.Shell("logcat", "-b", "crash", "-d")); len(crashes) > 0 {
		aviso("Apps que han fallado desde el arranque: %s", strings.Join(crashes, ", "))
		info("Si alguna falla en bucle, se puede deshabilitar: adb shell pm disable-user --user 0 <paquete>")
	} else {
		ok("Sin fallos desde el arranque")
	}
}

var reProceso = regexp.MustCompile(`Process: ([\w.]+)`)

func paquetesConFallos(log string) []string {
	visto := map[string]bool{}
	for _, m := range reProceso.FindAllStringSubmatch(log, -1) {
		visto[m[1]] = true
	}
	var res []string
	for k := range visto {
		res = append(res, k)
	}
	sort.Strings(res)
	return res
}

func final(p Perfil) {
	fmt.Println()
	fmt.Println(color("1;32", "  Terminal listo ("+p.Nombre+")."))
	instrucciones(
		"Abre RustDesk en el terminal y dale los permisos que pide (captura de pantalla y accesibilidad) para poder controlarlo.",
		"Abre Loyverse e inicia sesión.",
		"Si quieres, desactiva ya la depuración USB e inalámbrica en Opciones para desarrolladores.",
	)
}

// dormir respeta POS_SIN_ESPERAS para las pruebas.
func dormir(d time.Duration) {
	if os.Getenv("POS_SIN_ESPERAS") != "" {
		return
	}
	time.Sleep(d)
}
