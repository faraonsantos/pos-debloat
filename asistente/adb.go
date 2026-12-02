package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ADB envuelve el binario adb y el dispositivo elegido.
type ADB struct {
	Ruta        string
	Serial      string
	Inalambrico bool
}

type Dispositivo struct {
	Serial string
	Estado string // device, unauthorized, offline, recovery, sideload...
	Modelo string
}

func nombreADB() string {
	if runtime.GOOS == "windows" {
		return "adb.exe"
	}
	return "adb"
}

func dirCache() string {
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "pos-debloat")
}

// buscarADB devuelve la ruta de adb: POS_ADB, el PATH, platform-tools junto al
// ejecutable o la copia descargada antes en la caché.
func buscarADB() string {
	if r := os.Getenv("POS_ADB"); r != "" {
		return r
	}
	if r, err := exec.LookPath("adb"); err == nil {
		return r
	}
	var candidatos []string
	if exe, err := os.Executable(); err == nil {
		candidatos = append(candidatos, filepath.Join(filepath.Dir(exe), "platform-tools", nombreADB()))
	}
	candidatos = append(candidatos, filepath.Join(dirCache(), "platform-tools", nombreADB()))
	for _, c := range candidatos {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// descargarADB baja las platform-tools oficiales de Google y devuelve la ruta de adb.
func descargarADB() (string, error) {
	so := map[string]string{"windows": "windows", "darwin": "darwin", "linux": "linux"}[runtime.GOOS]
	if so == "" {
		return "", fmt.Errorf("sistema %s sin platform-tools oficiales", runtime.GOOS)
	}
	url := "https://dl.google.com/android/repository/platform-tools-latest-" + so + ".zip"
	datos, err := descargar(url)
	if err != nil {
		return "", err
	}
	destino := dirCache()
	if err := extraerZip(datos, destino); err != nil {
		return "", err
	}
	ruta := filepath.Join(destino, "platform-tools", nombreADB())
	if _, err := os.Stat(ruta); err != nil {
		return "", fmt.Errorf("el zip no traía %s", nombreADB())
	}
	return ruta, nil
}

func descargar(url string) ([]byte, error) {
	cli := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "pos-debloat-asistente")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func extraerZip(datos []byte, destino string) error {
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return err
	}
	base, _ := filepath.Abs(destino)
	for _, f := range z.File {
		ruta := filepath.Join(base, f.Name)
		if !strings.HasPrefix(ruta, base+string(os.PathSeparator)) {
			return fmt.Errorf("ruta no válida en el zip: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(ruta, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			return err
		}
		modo := os.FileMode(0o644)
		if f.Mode()&0o111 != 0 || !strings.Contains(filepath.Base(f.Name), ".") {
			modo = 0o755
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.OpenFile(ruta, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, modo)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, r)
		r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Ejecutar lanza adb con los argumentos tal cual (sin -s).
func (a *ADB) Ejecutar(args ...string) (string, error) {
	out, err := exec.Command(a.Ruta, args...).CombinedOutput()
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\r", "")), err
}

// En lanza adb contra el dispositivo elegido.
func (a *ADB) En(args ...string) (string, error) {
	return a.Ejecutar(append([]string{"-s", a.Serial}, args...)...)
}

func (a *ADB) Shell(args ...string) string {
	out, _ := a.En(append([]string{"shell"}, args...)...)
	return out
}

func (a *ADB) Prop(nombre string) string { return a.Shell("getprop", nombre) }

func (a *ADB) Estado() string {
	out, err := a.En("get-state")
	if err != nil {
		return ""
	}
	return out
}

func (a *ADB) Dispositivos() []Dispositivo {
	out, _ := a.Ejecutar("devices", "-l")
	return parsearDispositivos(out)
}

func parsearDispositivos(out string) []Dispositivo {
	var ds []Dispositivo
	for _, l := range strings.Split(out, "\n") {
		c := strings.Fields(l)
		if len(c) < 2 || strings.HasPrefix(l, "List of devices") || strings.HasPrefix(l, "*") {
			continue
		}
		d := Dispositivo{Serial: c[0], Estado: c[1]}
		for _, kv := range c[2:] {
			if strings.HasPrefix(kv, "model:") {
				d.Modelo = strings.TrimPrefix(kv, "model:")
			}
		}
		ds = append(ds, d)
	}
	return ds
}

// Paquetes devuelve los paquetes instalados para el usuario 0 (con -d, solo deshabilitados).
func (a *ADB) Paquetes(extra ...string) map[string]bool {
	args := append([]string{"pm", "list", "packages"}, extra...)
	args = append(args, "--user", "0")
	out := a.Shell(args...)
	m := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		if p, okp := strings.CutPrefix(strings.TrimSpace(l), "package:"); okp {
			m[p] = true
		}
	}
	return m
}

// EsperarArranque espera a que el dispositivo responda y haya terminado de arrancar.
func (a *ADB) EsperarArranque(limite time.Duration) bool {
	fin := time.Now().Add(limite)
	for time.Now().Before(fin) {
		if a.Estado() == "device" && a.Prop("sys.boot_completed") == "1" {
			return true
		}
		dormir(3 * time.Second)
	}
	return false
}

// administradores devuelve los device admin activos y los propietarios (device/profile owner).
func administradores(dumpsys string) []string {
	var res []string
	enSeccion := false
	sangria := -1
	for _, l := range strings.Split(dumpsys, "\n") {
		t := strings.TrimSpace(l)
		n := len(l) - len(strings.TrimLeft(l, " \t"))
		if strings.Contains(t, "admin=ComponentInfo{") {
			res = append(res, strings.TrimSuffix(strings.TrimPrefix(t, "admin=ComponentInfo{"), "}"))
			continue
		}
		if strings.HasPrefix(t, "Enabled Device Admins") {
			enSeccion, sangria = true, n
			continue
		}
		if enSeccion {
			if t == "" || n <= sangria {
				enSeccion = false
				continue
			}
			// Entradas del tipo "com.paquete/.Clase:"
			if strings.HasSuffix(t, ":") && strings.Contains(t, "/") && !strings.Contains(t, " ") {
				res = append(res, strings.TrimSuffix(t, ":"))
			}
		}
	}
	return quitarDuplicados(res)
}

func quitarDuplicados(xs []string) []string {
	visto := map[string]bool{}
	var res []string
	for _, x := range xs {
		if !visto[x] {
			visto[x] = true
			res = append(res, x)
		}
	}
	return res
}
