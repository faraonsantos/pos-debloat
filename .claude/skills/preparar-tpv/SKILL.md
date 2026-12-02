---
name: preparar-tpv
description: Guía al usuario para restablecer de fábrica un TPV Android (Sunmi V3H, iMin Swift 2 Pro) y lo deja limpio por adb - sin control remoto del fabricante, sin Google ni Play Services, con RustDesk (y Loyverse si hay APK). Usar cuando pida preparar, limpiar, debloatear o "hacerle lo de siempre" a un Sunmi o un iMin.
---

# Preparar un TPV Android

Haces lo mismo que el asistente `asistente/` de este repo, pero ejecutando tú los `adb` y
diciéndole al usuario qué pulsar en el terminal. Habla en español y da las instrucciones del
terminal numeradas y cortas; espera a que confirme antes de seguir.

**Las listas de paquetes no están aquí**: léelas siempre de `asistente/perfiles.go` del repo
pos-debloat (si no estás dentro, búscalo en `~/Proyectos/pos-debloat`; si no lo encuentras,
para y pídeselo al usuario) (perfil,
`Desinstalar`, `PlayServices`, `Deshabilitar`, `ConservarDatos`, `Impresora`, `Proteger`, y la
lista `bootloop`). No añadas ni quites paquetes por tu cuenta; si el usuario pide cambiar algo,
cámbialo en `perfiles.go` y en el script correspondiente.

## Reglas que no se saltan

- Todo `adb` con `-s <serial>`: suele haber más de un dispositivo conectado (p. ej. el iMin D4
  del local). Antes de cualquier cosa destructiva, confirma serial y modelo con el usuario.
- Nunca desinstales ni deshabilites nada de `bootloop` ni de `Proteger`: el terminal entra en
  bootloop y solo se sale con un restablecimiento de fábrica.
- Nunca pidas ni escribas contraseñas de cuentas en el chat.

## Pasos

1. **Terminal**: pregunta si es Sunmi V3H o iMin Swift 2 Pro y carga su perfil.
2. **adb**: comprueba `adb version`. Si no está, dile cómo instalar las platform-tools.
3. **Restablecer de fábrica** (salvo que diga que ya está restablecido y con depuración):
   - Por defecto: que active ya las opciones de desarrollador (Ajustes → Acerca del dispositivo
     → 7 toques en "Número de compilación") y la depuración USB, y lo conecte. Cuando aparezca
     como `device`, confirma que se borrará todo y ejecuta `adb -s <serial> reboot recovery`.
   - Si no arranca o está bloqueado: apagado, POWER + VOLUMEN ARRIBA hasta el logo (si arranca
     normal, POWER + VOLUMEN ABAJO). Si sale "Select Boot Mode": volumen arriba marca, volumen
     abajo entra.
   - En recovery: en "No command", mantener POWER y dar un toque a VOLUMEN ARRIBA. Volumen para
     moverse, POWER para elegir: "Wipe data/factory reset" → "Factory data reset" → "Reboot
     system now".
4. **Primer arranque**: idioma, wifi, **ninguna cuenta de Google** (Omitir en todo), sin bloqueo
   de pantalla, hasta el escritorio.
5. **Depuración otra vez** (el reset la borra): opciones de desarrollador, depuración USB y, si
   la quiere, depuración inalámbrica. Por cable es lo recomendable: la inalámbrica se cae cuando
   reinicia `system_server`. Inalámbrica: `adb pair IP:puerto código` y `adb connect IP:puerto`.
6. **Comprobaciones**: `getprop ro.product.manufacturer/brand/model` debe encajar con el perfil;
   `dumpsys device_policy` sin administradores (si hay, se desactivan a mano en Ajustes →
   Seguridad → Administradores de dispositivos; adb no puede); `dumpsys account` con 0 cuentas.
7. **Limpieza**: de las listas, solo lo que esté en `pm list packages --user 0`.
   `pm uninstall [-k si ConservarDatos] --user 0 <pkg>` para `Desinstalar` y luego
   `PlayServices` (siempre al final), y `pm disable-user --user 0 <pkg>` para `Deshabilitar`.
   Después **espera 30 s y `adb shell sync`**: Android guarda las desinstalaciones con retardo y
   el siguiente paso puede tumbar `system_server`.
8. **Apps**: `settings put global verifier_verify_adb_installs 0`. RustDesk: el APK más reciente
   `rustdesk*.apk` de `~/Descargas`/`~/Downloads`, o el de la última release de
   github.com/rustdesk/rustdesk para la ABI (`ro.product.cpu.abi`: arm64-v8a → `aarch64`,
   armeabi-v7a → `armv7`, si no `universal`). Loyverse solo si hay `Loyverse*.apk`.
   El primer `adb install` sin Play Services suele fallar porque `system_server` se reinicia
   una vez: espera ~15 s, a que `sys.boot_completed` sea 1, y reintenta (hasta 3 veces). Luego
   `cmd deviceidle whitelist +<paquete>` para RustDesk y Loyverse.
9. **Verificación**: ningún paquete de las listas instalado (si alguno ha vuelto, quítalo otra
   vez, espera 30 s y `sync`), los de `Deshabilitar` en `pm list packages -d`, el paquete de
   `Impresora` presente, RustDesk instalado, sin administradores. Ofrece reiniciar y repetir la
   verificación, y mirar `logcat -b crash -d` por apps que fallen en bucle.
10. **Final**: que abra RustDesk y le dé los permisos (captura y accesibilidad), que inicie
    sesión en Loyverse y, si quiere, que desactive la depuración.

Resume al final qué se quitó, qué se deshabilitó, qué se instaló y cualquier cosa que no salió.
