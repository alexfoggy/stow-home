package main

import (
	"context"
	_ "embed"
	"os/exec"
)

//go:embed build/icon.png
var trayIcon []byte

func openFile(path string) error { return exec.Command("/usr/bin/open", path).Run() }
func alert(message string) {
	_ = exec.Command("/usr/bin/osascript", "-e", `display alert "STOW Home" message "`+message+`"`).Run()
}

func confirmQuit(ctx context.Context) bool {
	return exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `display dialog "Quit STOW Home? This stops local and internet access and may interrupt transfers." with title "STOW Home" buttons {"Cancel", "Quit"} default button "Cancel" cancel button "Cancel" with icon caution`).Run() == nil
}
