//go:build !windows

package main

import "os"

func prepararConsola() {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		colores = false
	}
}

const pausaAlSalir = false
