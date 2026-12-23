package main

import "os/exec"

func openFile(path string) error { return exec.Command("/usr/bin/open", path).Run() }
func alert(message string) {
	_ = exec.Command("/usr/bin/osascript", "-e", `display alert "STOW Home" message "`+message+`"`).Run()
}
