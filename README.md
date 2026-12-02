# pos-debloat

Debloat de terminales TPV Android (probado en **Sunmi V3H**, Android 13, sin root y con el
bootloader bloqueado) por `adb`, y instalación de Loyverse POS y RustDesk.

Objetivo: que el terminal no tenga **ninguna vía de control remoto** salvo RustDesk, ni
servicios de Google, sin romper la impresora, el escáner ni el arranque.

## Asistente (recomendado)

Un ejecutable para Windows, macOS y Linux que guía todo el proceso: elegir el terminal
(Sunmi V3H o iMin Swift 2 Pro), restablecer de fábrica, primer arranque sin cuenta de Google,
opciones de desarrollador, conexión por cable o wifi, limpieza según el modelo, RustDesk (y
Loyverse si hay APK) y verificación con reinicio.

Descarga el de tu sistema en **Releases** (o en la pestaña Actions, artefacto
`asistente-tpv`) y ábrelo:

| Sistema | Archivo |
| --- | --- |
| Windows | `asistente-tpv-windows-amd64.exe` (doble clic) |
| macOS Apple Silicon / Intel | `asistente-tpv-darwin-arm64` / `asistente-tpv-darwin-amd64` |
| Linux | `asistente-tpv-linux-amd64` |

En macOS y Linux, desde una terminal:

```bash
chmod +x asistente-tpv-darwin-arm64 && xattr -d com.apple.quarantine asistente-tpv-darwin-arm64 2>/dev/null; ./asistente-tpv-darwin-arm64
```

- Si no tienes `adb`, ofrece descargar las platform-tools oficiales de Google.
- RustDesk: usa el `rustdesk*.apk` más reciente de Descargas o de la carpeta del asistente;
  si no hay, baja la última versión de GitHub para la arquitectura del terminal.
- Por defecto el reset se hace activando primero la depuración USB: el ordenador manda el
  terminal a recovery (`adb reboot recovery`) y solo hay que usar los botones dentro del menú.
  Si el terminal no arranca o está bloqueado, guía la combinación de botones.
- Las listas de paquetes de cada modelo están en `asistente/perfiles.go`.
- Para sacar una versión nueva: `git tag v0.2.0 && git push origin v0.2.0` (el workflow
  compila y publica la release).

### Con Claude Code (para cualquier ordenador)

La skill `preparar-tpv` hace el mismo proceso desde Claude Code: Claude ejecuta los `adb` y
va diciendo qué pulsar. Es autocontenida (`SKILL.md` + `perfiles.json`), así que funciona en
cualquier PC sin este repo. Hace falta Claude Code en ese ordenador (la app de escritorio o
la terminal), porque `adb` tiene que correr donde está enchufado el TPV; en claude.ai web no
sirve.

Instalarla: descarga `skill-preparar-tpv.zip` de Releases y descomprímelo dentro de la
carpeta de skills del usuario, de modo que quede `.../skills/preparar-tpv/SKILL.md`:

- Windows: `%USERPROFILE%\.claude\skills\`
- macOS y Linux: `~/.claude/skills/`

Después, con el TPV conectado, abrir Claude Code y pedir "prepara este TPV" (o `/preparar-tpv`).

`perfiles.json` se genera desde `asistente/perfiles.go` (`go run ./asistente -exportar-perfiles
> .claude/skills/preparar-tpv/perfiles.json`) y las pruebas fallan si no coinciden.

## Script (solo Sunmi V3H)

```bash
adb devices -l                       # localizar el serial del TPV
./pos-terminal-setup.sh <serial>     # siempre con serial: suele haber más de un dispositivo
```

Los APK no van en el repo. Por defecto coge el más reciente de `~/Descargas` o `~/Proyectos`
(`Loyverse*.apk`, `rustdesk*.apk`); se pueden fijar con `LOYVERSE_APK=...` y `RUSTDESK_APK=...`.

## Qué quita

Solo tres categorías; todo lo demás se deja como está.

1. **Control remoto / MDM del fabricante** (`pm uninstall --user 0`): Remote Assistance
   (`com.sunmi.remotecontrol.pro`), TMS (`com.sunmi.tmservice`), OS Manager, el canal push
   `sunmi.remotemanager`, Pos Steward (`com.sunmi.monitor`), `baseservice`, OTA, App Store
   (`woyou.market`), remote SIM lock, `managedprovisioning`, `remoteprovisioner`, el eSIM
   de Gemalto y la telemetría de Sunmi (`com.sunmi.dataService`).
2. **Apps de Google**: Chrome, Maps, Gmail, YouTube, Fotos, Drive, Calendar, Keep, Meet,
   buscador, Android Auto, Bienestar digital, Mensajes, Teléfono, Contactos, Reloj, Device
   Health Services, etc.
3. **Play Services**: GMS, GSF, Play Store (al final, para que no fallen las apps de Google
   que aún quedan).

Además **deshabilita** (`pm disable-user`) `partnersetup` y `setupwizard`, que sin GMS fallan
en bucle.


## Lo que NUNCA se quita

Bootloop del que solo se sale con un restablecimiento de fábrica (`system_server` no arranca
y `pm` deja de responder). Comprobado en vivo y en el código de AOSP:

- `com.google.android.packageinstaller` (rol obligatorio de instalador)
- `com.google.android.permissioncontroller` y sus overlays
- `com.google.android.ext.services`
- `com.google.android.ext.shared` (librería compartida obligatoria)
- `com.google.android.sdksandbox`
- `com.google.android.connectivity.resources`

Sin tocar a propósito (no verificados): AdServices, OnDevicePersonalization, `mainline.*`,
`networkstack`, WebView, teclado, overlays, `documentsui`. Tampoco el hardware de Sunmi:
`woyou.aidlservice.jiuiv5` (impresora), `printer.firmware`, `scanner`, `pay.hardware_v3`,
`cit`, `factory.tool`, `toolbox`, `calculator`.

## Cómo auditar un terminal nuevo

No dar por buena la lista de otra marca: los nombres de Google se repiten, los del
fabricante no.

1. `dumpsys device_policy`: administradores de dispositivo y propietarios. Un admin activo
   impide desinstalar su paquete y por adb no se puede desactivar en una build `user`: se
   hace en Ajustes → Seguridad → Administradores de dispositivos. (En el V3H de fábrica no
   había ninguno.)
2. Para cada paquete sospechoso del fabricante:
   `dumpsys package <pkg> | grep -iE "permission|service|action"`. La firma de control
   remoto es `INTERNET` junto con `INSTALL_PACKAGES`/`DELETE_PACKAGES`/`REBOOT`/
   `MASTER_CLEAR`/`READ_FRAME_BUFFER`/`INJECT_EVENTS`, no solo estar registrado como admin.
   Ojo: los paquetes con `sharedUserId` de sistema muestran los permisos de todo el uid.
3. `getprop service.adb.tcp.port` y `persist.adb.tcp.port`: vacíos (sin adb por red).
4. `settings get secure enabled_accessibility_services` y `enabled_notification_listeners`.
5. `dumpsys connectivity | grep -i vpn`: sin VPN permanente.
6. `dumpsys account`: 0 cuentas.

## Trampas encontradas

- **Las desinstalaciones se pierden.** Sin Play Services no queda verificador de paquetes y
  el primer `adb install` tumba `system_server` una vez (se recupera solo en segundos, no es
  un bootloop). Pero Android escribe en disco el estado de `--user 0` con retardo: si el
  crash llega antes, **las desinstalaciones vuelven**. El script espera 30 s y hace `sync`
  antes de instalar. Verificar siempre con `pm list packages` después, no fiarse del
  `Success`.
- **`pipefail` + `grep -q`**: `cmd | grep -q x` con `set -o pipefail` da falsos negativos
  (grep cierra la tubería y `adb` muere con SIGPIPE). Guardar la salida en una variable.
- **Varios dispositivos conectados**: todo `adb` con `-s <serial>`.
- El primer `adb` del terminal sale `unauthorized` hasta aceptar el aviso de depuración USB
  en la pantalla; `adb -s <serial> reconnect` lo vuelve a mostrar.

## Verificación final

```bash
S="adb -s <serial>"
$S shell pm list packages -3 --user 0          # com.loyverse.sale y com.carriez.flutter_hbb
$S shell dumpsys device_policy | grep admin=   # nada
$S shell dumpsys account | grep Accounts       # Accounts: 0
$S shell pidof woyou.aidlservice.jiuiv5        # impresora viva
$S reboot                                      # y después: logcat -b crash sin bucles
```

## Reversión

Nada se borra de la partición de sistema (sin root es imposible): el APK sigue en
`/system`. Un restablecimiento de fábrica o una OTA lo devuelve todo.

```bash
adb -s <serial> shell cmd package install-existing <pkg>   # desinstalados
adb -s <serial> shell pm enable <pkg>                      # deshabilitados
```
