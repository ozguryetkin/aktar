//go:build windows

package main

import (
	"os"
	"syscall"
)

// Windows'ta program konsolsuz (GUI alt sistemi) derlenir: çift tıklayınca siyah pencere açılmaz,
// program arka planda çalışır. Bir terminalden başlatılırsa o terminale bağlanıp çıktıyı yazar.
func init() {
	k := syscall.NewLazyDLL("kernel32.dll")
	const attachParent = ^uintptr(0) // ATTACH_PARENT_PROCESS (-1)
	if r, _, _ := k.NewProc("AttachConsole").Call(attachParent); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout, os.Stderr = f, f
		}
		k.NewProc("SetConsoleOutputCP").Call(65001)
	}
}
