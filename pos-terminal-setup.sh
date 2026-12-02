#!/usr/bin/env bash
# Debloat de un TPV Android (Sunmi V3 y similares) + instalación de Loyverse y RustDesk.
# Uso: pos-terminal-setup.sh <serial-adb>
#   LOYVERSE_APK=... RUSTDESK_APK=... para fijar los APK (si no, el más reciente de
#   ~/Descargas o ~/Proyectos).
#
# Solo tres categorías: control remoto/MDM del fabricante, bloat de Google y la familia
# Play Services. Todo lo demás se deja como está.
#
# NUNCA quitar (bootloop, solo se arregla con factory reset):
#   com.google.android.packageinstaller, com.google.android.permissioncontroller (y sus
#   overlays), com.google.android.ext.services, com.google.android.ext.shared,
#   com.google.android.sdksandbox, com.google.android.connectivity.resources
# Sin tocar a propósito: adservices, ondevicepersonalization, mainline.*, networkstack,
#   webview, teclado, overlays, documentsui, y el hardware de Sunmi (woyou.aidlservice.jiuiv5,
#   printer.firmware, scanner, pay.hardware, cit, factory.tool, toolbox, calculator).
#
# Reversión: adb -s <serial> shell cmd package install-existing <pkg>

set -uo pipefail

SERIAL=${1:?Uso: $0 <serial-adb>}
ADB=(adb -s "$SERIAL")

REMOTE_PKGS=(
  com.sunmi.remotecontrol.pro          # Remote Assistance (device admin, captura e inyección)
  com.sunmi.tmservice                  # TMS / Unified SDK (device admin, MASTER_CLEAR)
  com.sunmi.osmanager                  # OS Manager
  sunmi.remotemanager                  # canal push de gestión remota (connectionservice)
  com.sunmi.monitor                    # Pos Steward
  com.sunmi.baseservice
  com.sunmi.ota
  woyou.market                         # App Store de Sunmi
  com.qualcomm.qti.remoteSimlockAuth
  com.android.managedprovisioning
  com.android.remoteprovisioner
  com.gemalto.odc.lpa.consumer.app     # eSIM LPA de Thales/Gemalto
  com.sunmi.dataService                # telemetría de Sunmi
)

GOOGLE_PKGS=(
  com.google.android.apps.youtube.music
  com.google.android.apps.photos
  com.google.android.apps.maps
  com.google.android.apps.tachyon
  com.google.android.youtube
  com.google.android.videos
  com.google.android.keep
  com.google.android.gm
  com.google.android.googlequicksearchbox
  com.google.android.calendar
  com.google.android.apps.docs
  com.android.chrome
  com.google.android.projection.gearhead
  com.google.android.apps.wellbeing
  com.google.android.apps.safetyhub
  com.google.android.apps.restore
  com.google.android.feedback
  com.android.egg
  com.google.android.printservice.recommendation
  com.google.android.apps.messaging
  com.google.android.dialer
  com.google.android.contacts
  com.google.android.deskclock
  com.google.android.apps.turbo
)

# Sin Play Services fallan en bucle; deshabilitados (reversible con pm enable).
DISABLE_PKGS=(
  com.google.android.partnersetup
  com.google.android.setupwizard
)

# Al final: quitarlos antes hace fallar a las apps de Google que aún quedan.
PLAY_PKGS=(
  com.google.android.gms.supervision
  com.google.android.gms.location.history
  com.android.vending
  com.google.android.gms
  com.google.android.gsf
)

log() { printf '%s\n' "$*" >&2; }

uninstall_pkg() {
  local pkg=$1 out installed
  # A una variable: con pipefail, `grep -q` corta la tubería y da falsos "ya ausente".
  installed=$("${ADB[@]}" shell pm list packages --user 0 | tr -d '\r')
  if ! grep -qx "package:$pkg" <<<"$installed"; then
    log "  ya ausente: $pkg"
    return
  fi
  out=$("${ADB[@]}" shell pm uninstall --user 0 "$pkg" 2>&1 | tr -d '\r')
  log "  $pkg: $out"
}

newest_apk() {
  ls -t "$HOME"/Descargas/$1 "$HOME"/Proyectos/$1 2>/dev/null | head -1
}

install_apk() {
  local apk=$1 try
  for try in 1 2 3; do
    if "${ADB[@]}" install -r "$apk" 2>&1 | grep -q Success; then
      log "  instalado: $(basename "$apk")"
      return 0
    fi
    # Sin verificador de paquetes, el primer install tumba system_server una vez.
    log "  intento $try fallido, esperando a system_server..."
    sleep 15
    "${ADB[@]}" wait-for-device
  done
  log "  NO se pudo instalar: $apk"
  return 1
}

[[ $("${ADB[@]}" get-state 2>/dev/null) == device ]] || { log "$SERIAL no está autorizado."; exit 1; }
log "Dispositivo: $("${ADB[@]}" shell getprop ro.product.model | tr -d '\r') ($SERIAL)"

# Un device admin activo bloquea la desinstalación y no se puede desactivar por adb.
admins=$("${ADB[@]}" shell dumpsys device_policy | tr -d '\r' | grep -E '^\s+admin=|ComponentInfo\{' || true)
if [[ -n $admins ]]; then
  log "Hay administradores de dispositivo activos; desactívalos en Ajustes → Seguridad y relanza:"
  log "$admins"
  exit 1
fi

log "== Control remoto / MDM =="
for p in "${REMOTE_PKGS[@]}"; do uninstall_pkg "$p"; done
log "== Bloat de Google =="
for p in "${GOOGLE_PKGS[@]}"; do uninstall_pkg "$p"; done
log "== Play Services =="
for p in "${PLAY_PKGS[@]}"; do uninstall_pkg "$p"; done
log "== Deshabilitando =="
for p in "${DISABLE_PKGS[@]}"; do log "  $("${ADB[@]}" shell pm disable-user --user 0 "$p" 2>&1 | tr -d '\r')"; done

# El primer install sin verificador tumba system_server: si las desinstalaciones aún no
# están en disco (se escriben con retardo), se pierden todas.
log "== Esperando a que se guarden las desinstalaciones =="
sleep 30
"${ADB[@]}" shell sync

log "== Instalando apps =="
loyverse=${LOYVERSE_APK:-$(newest_apk 'Loyverse*.apk')}
rustdesk=${RUSTDESK_APK:-$(newest_apk 'rustdesk*.apk')}
[[ -n $loyverse ]] && install_apk "$loyverse" || log "  Loyverse: sin APK"
[[ -n $rustdesk ]] && install_apk "$rustdesk" || log "  RustDesk: sin APK"

log "== Hecho =="
