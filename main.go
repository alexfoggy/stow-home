package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/zalando/go-keyring"
)

const service = "com.stowfolder.home"
const address = "127.0.0.1:19427"

//go:embed panel.html
var page []byte

func random(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type keys struct{ Access, Secret string }

func credentials() (keys, error) {
	value, err := keyring.Get(service, "s3")
	if errors.Is(err, keyring.ErrNotFound) {
		value = "STOW" + random(8) + ":" + random(32)
		err = keyring.Set(service, "s3", value)
	}
	if err != nil {
		return keys{}, err
	}
	access, secret, _ := strings.Cut(value, ":")
	if len(access) != 20 || len(secret) != 64 || !strings.HasPrefix(access, "STOW") {
		return keys{}, errors.New("invalid keyring entry")
	}
	if _, err := hex.DecodeString(access[4:] + secret); err != nil {
		return keys{}, err
	}
	return keys{access, secret}, nil
}

type home struct {
	dir, local, host, token string
	keys                    keys
	online                  online
	quit                    context.CancelFunc
}

func (h *home) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != h.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+h.host || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.token)) != 1 {
		http.Error(w, "Forbidden", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/keys":
		_ = json.NewEncoder(w).Encode(h.keys)
		return
	case "/start":
		id := sha256.Sum256([]byte(h.keys.Access))
		h.online.start(filepath.Join(h.dir, "Network"), "stow-"+hex.EncodeToString(id[:8]), h.local)
	case "/stop":
		h.online.stop()
	case "/folder":
		if openFile(filepath.Join(h.dir, "Storage")) != nil {
			http.Error(w, "Cannot open folder", 500)
			return
		}
	case "/rotate":
		h.online.stop()
		if err := keyring.Set(service, "s3", h.keys.Access+":"+random(32)); err != nil {
			http.Error(w, "Could not save a new key", 500)
			return
		}
		// Terminate the old listener before the next launch loads the new key.
		fallthrough
	case "/quit":
		w.WriteHeader(204)
		h.quit()
		return
	case "/status":
	default:
		http.NotFound(w, r)
		return
	}
	_ = json.NewEncoder(w).Encode(h.online.current())
}

func main() {
	log.SetOutput(io.Discard)
	// A desktop launch should never inherit other remotes or auto-enroll with an ambient auth key.
	for _, line := range os.Environ() {
		k, _, _ := strings.Cut(line, "=")
		if strings.HasPrefix(k, "RCLONE_") || strings.HasPrefix(k, "TS_") {
			os.Unsetenv(k)
		}
	}
	if err := run(); err != nil {
		alert(err.Error())
		os.Exit(1)
	}
}

func run() error {
	base, err := os.UserConfigDir()
	if runtime.GOOS == "windows" {
		base = os.Getenv("LOCALAPPDATA")
	}
	if err != nil || !filepath.IsAbs(base) {
		return errors.New("Cannot locate your local application folder.")
	}
	dir := filepath.Join(base, "STOW Home")
	if os.MkdirAll(dir, 0700) != nil {
		return errors.New("Cannot create the STOW Home folder. Check free space and permissions.")
	}
	link := filepath.Join(dir, "Open STOW Home.html")
	listener, err := net.Listen("tcp", address)
	if err != nil {
		if _, stat := os.Stat(link); stat == nil && openFile(link) == nil {
			return nil
		}
		return errors.New("Local port 19427 is in use. Close the other app and try again.")
	}
	defer listener.Close()
	k, err := credentials()
	if err != nil {
		return errors.New("Cannot open saved S3 keys. Unlock Keychain or Credential Manager and try again.")
	}
	local, stop, err := startBucket(filepath.Join(dir, "Storage"), "127.0.0.1:0", k.Access, k.Secret)
	if err != nil {
		return errors.New("Cannot start storage. Check disk permissions and available space.")
	}
	defer stop()
	srv := webServer(gateway(local, address))
	defer srv.Close()
	panel, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return errors.New("Cannot start the local control panel.")
	}
	defer panel.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	h := &home{dir: dir, local: local, host: panel.Addr().String(), keys: k, token: random(32), quit: cancel}
	defer h.online.stop()
	admin := webServer(h)
	defer admin.Shutdown(context.Background())
	// Keep the dashboard token out of command-line arguments and HTTP request logs.
	html := fmt.Sprintf(`<!doctype html><meta name="referrer" content="no-referrer"><meta http-equiv="refresh" content="0;url=http://%s/#%s">`, h.host, h.token)
	if os.WriteFile(link, []byte(html), 0600) != nil {
		return errors.New("Cannot save the private dashboard shortcut.")
	}
	defer os.Remove(link)
	go func() { defer cancel(); _ = srv.Serve(listener) }()
	go func() { defer cancel(); _ = admin.Serve(panel) }()
	if openFile(link) != nil {
		return errors.New("Cannot launch the dashboard. Set a default browser and try again.")
	}
	h.runTray(ctx, link)
	return nil
}
