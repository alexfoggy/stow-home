package main

import "golang.org/x/sys/windows"

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func openFile(path string) error {
	return windows.ShellExecute(0, wide("open"), wide(path), nil, nil, windows.SW_SHOWNORMAL)
}
func alert(message string) {
	_, _ = windows.MessageBox(0, wide(message), wide("STOW Home"), windows.MB_ICONERROR)
}
