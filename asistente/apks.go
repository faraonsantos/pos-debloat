package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const paqueteRustDesk = "com.carriez.flutter_hbb"
const paqueteLoyverse = "com.loyverse.sale"

// carpetasAPK son los sitios donde se buscan APK ya descargados.
func carpetasAPK() []string {
	var ds []string
	if exe, err := os.Executable(); err == nil {
		ds = append(ds, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		ds = append(ds, wd)
	}
	if h, err := os.UserHomeDir(); err == nil {
		ds = append(ds, filepath.Join(h, "Descargas"), filepath.Join(h, "Downloads"), filepath.Join(h, "Proyectos"))
	}
	return append(ds, dirCache())
}

// apkLocal devuelve el APK más reciente cuyo nombre empieza por prefijo (sin distinguir
// mayúsculas), o "".
func apkLocal(prefijo string) string {
	type cand struct {
		ruta string
		t    int64
	}
	var cs []cand
	visto := map[string]bool{}
	for _, d := range carpetasAPK() {
		entradas, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entradas {
			n := strings.ToLower(e.Name())
			if e.IsDir() || !strings.HasPrefix(n, strings.ToLower(prefijo)) || !strings.HasSuffix(n, ".apk") {
				continue
			}
			ruta := filepath.Join(d, e.Name())
			if abs, err := filepath.Abs(ruta); err == nil {
				ruta = abs
			}
			if visto[ruta] {
				continue
			}
			visto[ruta] = true
			if info, err := e.Info(); err == nil {
				cs = append(cs, cand{ruta, info.ModTime().UnixNano()})
			}
		}
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].t > cs[j].t })
	return cs[0].ruta
}

type assetGitHub struct {
	Nombre string `json:"name"`
	URL    string `json:"browser_download_url"`
	Tamano int64  `json:"size"`
}

// elegirAssetRustDesk escoge el APK de RustDesk que corresponde a la ABI del terminal.
func elegirAssetRustDesk(assets []assetGitHub, abi string) (assetGitHub, bool) {
	clave := map[string]string{
		"arm64-v8a":   "aarch64",
		"armeabi-v7a": "armv7",
		"armeabi":     "armv7",
		"x86_64":      "x86_64",
	}[abi]
	var universal *assetGitHub
	for i, a := range assets {
		n := strings.ToLower(a.Nombre)
		if !strings.HasPrefix(n, "rustdesk-") || !strings.HasSuffix(n, ".apk") {
			continue
		}
		if clave != "" && strings.Contains(n, clave) {
			return a, true
		}
		if strings.Contains(n, "universal") && universal == nil {
			universal = &assets[i]
		}
	}
	if universal != nil {
		return *universal, true
	}
	return assetGitHub{}, false
}

// descargarRustDesk baja el APK de la última versión de RustDesk (GitHub) a la caché.
func descargarRustDesk(abi string) (string, error) {
	datos, err := descargar("https://api.github.com/repos/rustdesk/rustdesk/releases/latest")
	if err != nil {
		return "", err
	}
	var rel struct {
		Tag    string        `json:"tag_name"`
		Assets []assetGitHub `json:"assets"`
	}
	if err := json.Unmarshal(datos, &rel); err != nil {
		return "", err
	}
	a, okA := elegirAssetRustDesk(rel.Assets, abi)
	if !okA {
		return "", fmt.Errorf("la versión %s no tiene APK para %s", rel.Tag, abi)
	}
	destino := filepath.Join(dirCache(), a.Nombre)
	if st, err := os.Stat(destino); err == nil && st.Size() == a.Tamano {
		return destino, nil
	}
	info("Descargando %s (%.1f MB)...", a.Nombre, float64(a.Tamano)/1e6)
	apk, err := descargar(a.URL)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dirCache(), 0o755); err != nil {
		return "", err
	}
	return destino, os.WriteFile(destino, apk, 0o644)
}
