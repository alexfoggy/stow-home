package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"tailscale.com/tsnet"
)

type online struct {
	mu     sync.Mutex
	state  status
	cancel context.CancelFunc
	done   chan struct{}
}
type status struct{ Phase, Login, Endpoint, Message string }

func (o *online) current() status {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state
}

func (o *online) start(dir, name, local string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel
	o.done = make(chan struct{})
	o.state = status{Phase: "connecting"}
	go func() {
		message := o.serve(ctx, dir, name, local)
		cancel()
		o.mu.Lock()
		defer o.mu.Unlock()
		o.state = status{Message: message}
		o.cancel = nil
		close(o.done)
	}()
}

func (o *online) stop() {
	o.mu.Lock()
	cancel, done := o.cancel, o.done
	o.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

// The tsnet node is dedicated to this app. Never reuse a system VPN or
// give the network listener a reference to the management handler.
func (o *online) serve(ctx context.Context, dir, name, local string) string {
	node := &tsnet.Server{Dir: dir, Hostname: name, UserLogf: func(format string, args ...any) {
		for _, v := range strings.Fields(fmt.Sprintf(format, args...)) {
			u, err := url.Parse(v)
			if err == nil && u.Scheme == "https" && u.Host == "login.tailscale.com" && u.User == nil {
				o.mu.Lock()
				if o.state.Phase == "connecting" {
					o.state.Login = u.String()
				}
				o.mu.Unlock()
			}
		}
	}}
	defer node.Close()
	join, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	st, err := node.Up(join)
	if ctx.Err() != nil {
		return ""
	}
	if err != nil {
		return "Could not join Tailscale. Check your connection and sign in again."
	}
	if len(st.CertDomains) == 0 || !regexp.MustCompile("^"+regexp.QuoteMeta(name)+"[.][a-z0-9-]+[.]ts[.]net$").MatchString(st.CertDomains[0]) {
		return "Enable MagicDNS and HTTPS in Tailscale. Keep the assigned STOW Home machine name."
	}
	domain := st.CertDomains[0]
	ln, err := node.ListenFunnel("tcp", ":443", tsnet.FunnelOnly())
	if err != nil {
		return "Allow Funnel for this device in your Tailscale policy, then try again."
	}
	srv := webServer(gateway(local, domain))
	defer srv.Close()
	o.mu.Lock()
	o.state = status{Phase: "online", Endpoint: "https://" + domain}
	o.mu.Unlock()
	ended := make(chan struct{})
	go func() { defer close(ended); _ = srv.Serve(ln) }()
	select {
	case <-ctx.Done():
		_ = srv.Close()
		<-ended
		return ""
	case <-ended:
		return "The internet listener stopped. Try connecting again."
	}
}

func webServer(handler http.Handler) *http.Server {
	return &http.Server{Handler: handler, ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 4 * time.Minute, WriteTimeout: 30 * time.Minute, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 32768}
}
