//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// prepararConsola activa los colores ANSI y UTF-8 en la consola de Windows.
func prepararConsola() {
	k := syscall.NewLazyDLL("kernel32.dll")
	k.NewProc("SetConsoleOutputCP").Call(65001)
	k.NewProc("SetConsoleCP").Call(65001)

	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		colores = false
		return
	}
	var modo uint32
	if r, _, _ := k.NewProc("GetConsoleMode").Call(uintptr(h), uintptr(unsafe.Pointer(&modo))); r == 0 {
		colores = false
		return
	}
	const enableVirtualTerminalProcessing = 0x4
	if r, _, _ := k.NewProc("SetConsoleMode").Call(uintptr(h), uintptr(modo|enableVirtualTerminalProcessing)); r == 0 {
		colores = false
	}
}

// Al abrirlo con doble clic, la ventana se cierra al terminar: esperamos.
const pausaAlSalir = true
