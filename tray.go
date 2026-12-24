package main

import (
	"context"
	"path/filepath"
	"time"

	"fyne.io/systray"
)

func (s status) internetLabel() string {
	switch {
	case s.Phase == "online":
		return "Internet access on"
	case s.Phase == "connecting" && s.Login != "":
		return "Internet access needs sign-in"
	case s.Phase == "connecting":
		return "Connecting to the internet…"
	case s.Message != "":
		return "Internet connection failed"
	default:
		return "Internet access off"
	}
}

func (h *home) runTray(ctx context.Context, link string) {
	systray.Run(func() {
		const running = "STOW Home · Local S3 running"
		systray.SetIcon(trayIcon)
		systray.SetTitle("STOW")
		systray.SetTooltip(running)
		systray.AddMenuItem(running, "").Disable()
		label := h.online.current().internetLabel()
		internet := systray.AddMenuItem(label, "")
		internet.Disable()
		systray.AddSeparator()
		dashboard := systray.AddMenuItem("Open Dashboard", "")
		folder := systray.AddMenuItem("Open Storage Folder", "")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Quit STOW Home…", "")

		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				systray.Quit()
				return
			case <-tick.C:
				if next := h.online.current().internetLabel(); next != label {
					internet.SetTitle(next)
					label = next
				}
			case <-dashboard.ClickedCh:
				if openFile(link) != nil {
					go alert("Cannot open the dashboard. Check your default browser.")
				}
			case <-folder.ClickedCh:
				if openFile(filepath.Join(h.dir, "Storage")) != nil {
					go alert("Cannot open the storage folder.")
				}
			case <-quit.ClickedCh:
				// Dashboard shutdown and key rotation must still work while the prompt is open.
				quit.Disable()
				go func() {
					if confirmQuit(ctx) {
						h.quit()
					} else if ctx.Err() == nil {
						quit.Enable()
					}
				}()
			}
		}
	}, h.quit)
}
