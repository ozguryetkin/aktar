//go:build windows

package main

import "syscall"

// Windows konsolunda Türkçe karakterler ve QR kodu doğru görünsün diye UTF-8 kod sayfası.
func init() {
	syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleOutputCP").Call(65001)
}
