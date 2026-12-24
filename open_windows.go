package main

import (
	"context"
	_ "embed"

	"golang.org/x/sys/windows"
)

//go:embed build/icon.ico
var trayIcon []byte

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func openFile(path string) error {
	return windows.ShellExecute(0, wide("open"), wide(path), nil, nil, windows.SW_SHOWNORMAL)
}
func alert(message string) {
	_, _ = windows.MessageBox(0, wide(message), wide("STOW Home"), windows.MB_ICONERROR)
}

func confirmQuit(_ context.Context) bool {
	const idYes = 6
	answer, _ := windows.MessageBox(0, wide("Quit STOW Home? This stops local and internet access and may interrupt transfers."), wide("STOW Home"), windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING)
	return answer == idYes
}
