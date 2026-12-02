---
name: preparar-tpv
description: Guía para restablecer de fábrica un TPV Android (Sunmi V3H, iMin Swift 2 Pro) y dejarlo limpio por adb - sin control remoto del fabricante, sin Google ni Play Services, con RustDesk (y Loyverse si hay APK). Usar cuando pidan preparar, limpiar, debloatear, formatear o "hacerle lo de siempre" a un Sunmi o un iMin conectado al ordenador.
---

# Preparar un TPV Android

Guías a la persona por el proceso completo: tú ejecutas los `adb` en este ordenador y le dices
qué pulsar en el terminal. Habla en español, con instrucciones del terminal numeradas y
cortas, y espera a que confirme antes de seguir. Puede que no sea técnica: no des nada por
sabido.

## Antes de empezar

- **Listas de paquetes**: están en `perfiles.json`, en la misma carpeta que este `SKILL.md`.
  Léelo al empezar. No añadas ni quites paquetes por tu cuenta; si un terminal tiene algo
  raro, pregunta.
- **Sistema operativo**: mira en qué estás (Windows, macOS o Linux) y usa sus comandos. En
  Windows usa PowerShell y `adb.exe`; las rutas de usuario son `$env:USERPROFILE`.
- **adb**: prueba `adb version`. Si no está, descarga las platform-tools oficiales de Google en
  una carpeta del usuario (no hace falta instalar nada) y usa esa ruta:
  - Windows: https://dl.google.com/android/repository/platform-tools-latest-windows.zip
  - macOS: https://dl.google.com/android/repository/platform-tools-latest-darwin.zip
  - Linux: https://dl.google.com/android/repository/platform-tools-latest-linux.zip

## Reglas que no se saltan

- Todo `adb` con `-s <serial>`: puede haber otro dispositivo conectado (por ejemplo un TPV del
  local). Antes de cualquier paso que borre o desinstale, confirma serial y modelo.
- Nunca desinstales ni deshabilites nada de `bootloop` ni de `proteger` del perfil: el
  terminal entra en bootloop y solo se arregla con otro restablecimiento de fábrica.
- Nunca pidas ni escribas contraseñas en el chat.

## Pasos

1. **Terminal**: pregunta si es un Sunmi V3H o un iMin Swift 2 Pro y usa ese perfil.
2. **Restablecer de fábrica** (salvo que ya esté restablecido, sin cuenta de Google y con la
   depuración activada; entonces ve al paso 5):
   - **Por defecto**, si el terminal arranca: que active ya las opciones de desarrollador
     (Ajustes → Acerca del dispositivo → 7 toques en "Número de compilación"), luego Ajustes →
     Sistema → Opciones para desarrolladores → "Depuración USB", y lo conecte por cable. Si
     sale `unauthorized`, que acepte el aviso en la pantalla marcando "Permitir siempre".
     Cuando esté como `device`, avisa de que se borrará todo, confirma y ejecuta
     `adb -s <serial> reboot recovery`.
   - Si no arranca o está bloqueado: apagado del todo, mantener POWER + VOLUMEN ARRIBA hasta
     el logo (si arranca normal, repetir con POWER + VOLUMEN ABAJO). Si sale "Select Boot
     Mode": volumen arriba marca "Recovery Mode" y volumen abajo entra.
3. **Recovery**: en la pantalla "No command" (robot tumbado), mantener POWER y dar un toque a
   VOLUMEN ARRIBA. En el menú, los botones de volumen mueven y POWER elige: "Wipe
   data/factory reset" → "Factory data reset" → al terminar, "Reboot system now".
4. **Primer arranque**: idioma, wifi, **ninguna cuenta de Google** ("Omitir" en todo), sin
   bloqueo de pantalla, hasta llegar al escritorio.
5. **Depuración otra vez** (el reset la borra): opciones de desarrollador y "Depuración USB"
   como antes, y conectar por cable (lo recomendable). Si no hay manera por USB (en Windows a
   veces falta el driver), "Depuración inalámbrica" en la misma wifi: "Vincular dispositivo
   con código" → `adb pair IP:puerto código`, y después `adb connect IP:puerto` con la
   dirección de la pantalla principal de depuración inalámbrica. Ojo: la inalámbrica se cae
   cuando el terminal reinicia `system_server` o se reinicia; hay que volver a activarla y el
   puerto cambia.
6. **Comprobaciones**:
   - `getprop ro.product.manufacturer`, `ro.product.brand`, `ro.product.model`: alguno debe
     contener una de las `huellas` del perfil. Si no, avisa y pregunta.
   - `dumpsys device_policy`: sin administradores de dispositivo ni propietarios. Si los hay,
     adb no puede quitarlos: Ajustes → Seguridad → Administradores de dispositivos →
     Desactivar.
   - `dumpsys account`: 0 cuentas.
7. **Limpieza**: saca `pm list packages --user 0` y trabaja solo con los de las listas que
   estén instalados. Cuenta cuántos son y pide confirmación.
   - `pm uninstall --user 0 <pkg>` (con `-k` si `conservar_datos` es true) para `desinstalar`
     y después `play_services`, **siempre al final**.
   - `pm disable-user --user 0 <pkg>` para `deshabilitar`.
   - Después **espera 30 segundos y ejecuta `adb -s <serial> shell sync`**: Android guarda las
     desinstalaciones con retardo y el paso siguiente puede tumbar `system_server`; si pasa
     antes de guardarse, vuelven.
8. **Apps**:
   - `settings put global verifier_verify_adb_installs 0`.
   - RustDesk: el `rustdesk*.apk` más reciente de Descargas/Downloads; si no hay, el de la
     última release de https://github.com/rustdesk/rustdesk/releases/latest según
     `ro.product.cpu.abi` (arm64-v8a → `aarch64`, armeabi-v7a → `armv7`, si no `universal`).
   - Loyverse: solo si hay un `Loyverse*.apk` (pregunta si quieren instalarlo).
   - `adb -s <serial> install -r <apk>`. El primero sin Play Services suele fallar porque
     `system_server` se reinicia una vez: es normal, no es un bootloop. Espera ~15 s a que
     `getprop sys.boot_completed` dé 1 (reconecta si es inalámbrica) y reintenta, hasta 3
     veces.
   - `cmd deviceidle whitelist +com.carriez.flutter_hbb` (y `+com.loyverse.sale` si se
     instaló), para que Android no los duerma.
9. **Verificación**: ningún paquete de `desinstalar`/`play_services` instalado (si alguno ha
   vuelto, quítalo otra vez, espera 30 s y `sync`); los de `deshabilitar` en
   `pm list packages -d`; el paquete de `impresora` presente; `com.carriez.flutter_hbb`
   instalado; sin administradores. Ofrece reiniciar (`adb reboot`), esperar al arranque,
   repetir la verificación y mirar `logcat -b crash -d` por apps que fallen en bucle.
10. **Final**: que abra RustDesk y le dé los permisos que pide (captura de pantalla y
    accesibilidad), que inicie sesión en Loyverse y, si quiere, desactive la depuración.

Acaba con un resumen: qué se quitó, qué se deshabilitó, qué se instaló y lo que no salió.

## Deshacer

Nada se borra de la partición de sistema: `cmd package install-existing <pkg>` devuelve un
paquete desinstalado y `pm enable <pkg>` uno deshabilitado. Un restablecimiento de fábrica lo
devuelve todo.
