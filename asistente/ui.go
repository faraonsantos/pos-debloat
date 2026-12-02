package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	entrada = bufio.NewReader(os.Stdin)
	colores = true
)

func color(codigo, s string) string {
	if !colores {
		return s
	}
	return "\033[" + codigo + "m" + s + "\033[0m"
}

func titulo(n, total int, s string) {
	fmt.Println()
	fmt.Println(color("1;36", fmt.Sprintf("━━ Paso %d de %d · %s ", n, total, s)+strings.Repeat("━", max(0, 50-len([]rune(s))))))
}

func info(format string, a ...any)  { fmt.Printf("  "+format+"\n", a...) }
func ok(format string, a ...any)    { fmt.Println(color("32", "  ✔ "+fmt.Sprintf(format, a...))) }
func aviso(format string, a ...any) { fmt.Println(color("33", "  ⚠ "+fmt.Sprintf(format, a...))) }
func fallo(format string, a ...any) { fmt.Println(color("31", "  ✘ "+fmt.Sprintf(format, a...))) }

// instrucciones muestra una lista numerada de cosas que hay que hacer en el terminal.
func instrucciones(lineas ...string) {
	for i, l := range lineas {
		fmt.Printf("  %s %s\n", color("1", fmt.Sprintf("%d.", i+1)), l)
	}
}

func leerLinea() string {
	s, err := entrada.ReadString('\n')
	if err != nil && s == "" {
		fmt.Println()
		fallo("Entrada cerrada; salgo.")
		os.Exit(1)
	}
	return strings.TrimSpace(s)
}

func preguntar(prompt string) string {
	fmt.Print(color("1", "  → "+prompt+": "))
	return leerLinea()
}

func esperarIntro(prompt string) {
	fmt.Print(color("1", "  → "+prompt+" [Intro] "))
	leerLinea()
}

func confirmar(prompt string, porDefecto bool) bool {
	opciones := "s/N"
	if porDefecto {
		opciones = "S/n"
	}
	for {
		fmt.Print(color("1", fmt.Sprintf("  → %s [%s]: ", prompt, opciones)))
		r := strings.ToLower(leerLinea())
		switch r {
		case "":
			return porDefecto
		case "s", "si", "sí", "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}

// elegir devuelve el índice (desde 0) de la opción elegida.
func elegir(prompt string, opciones []string) int {
	fmt.Println(color("1", "  → "+prompt))
	for i, o := range opciones {
		fmt.Printf("     %d) %s\n", i+1, o)
	}
	for {
		fmt.Print(color("1", "     Número: "))
		n, err := strconv.Atoi(leerLinea())
		if err == nil && n >= 1 && n <= len(opciones) {
			return n - 1
		}
	}
}
