package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestPrivateDashboard(t *testing.T) {
	keyring.MockInit()
	k, err := credentials()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := credentials()
	if err != nil || k != restored {
		t.Fatal("keys changed")
	}
	quit := false
	h := home{quit: func() { quit = true }, host: "127.0.0.1:8080", token: random(32), keys: k}
	origin := "http://" + h.host
	for _, test := range []struct {
		path, host, from, token string
		want                    int
	}{
		{"/keys", origin, origin, "", 403},
		{"/keys", origin, "https://other.invalid", h.token, 403},
		{"/keys", "http://other.invalid", origin, h.token, 403},
		{"/start", origin, "", "", 403},
		{"/rotate", origin, origin, "", 403},
		{"/status", origin, origin, h.token, 200},
		{"/keys", origin, origin, h.token, 200},
		{"/rotate", origin, origin, h.token, 204},
	} {
		r := httptest.NewRequest("POST", test.host+test.path, nil)
		r.Header.Set("Authorization", "Bearer "+test.token)
		r.Header.Set("Origin", test.from)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.want || strings.Contains(w.Body.String(), k.Secret) != (test.path == "/keys" && test.want == 200) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected %s response: %d", test.path, w.Code)
		}
	}
	newKeys, err := credentials()
	if err != nil || !quit || newKeys.Access != k.Access || newKeys.Secret == k.Secret {
		t.Fatal("failed to replace secret")
	}
	if h.online.current().Phase != "" {
		t.Fatal("internet enabled by default")
	}
}

func TestTrayInternetStatus(t *testing.T) {
	for _, test := range []struct {
		state status
		want  string
	}{
		{status{}, "Internet access off"},
		{status{Phase: "connecting"}, "Connecting to the internet…"},
		{status{Phase: "connecting", Login: "private"}, "Internet access needs sign-in"},
		{status{Phase: "online", Endpoint: "private"}, "Internet access on"},
		{status{Message: "private"}, "Internet connection failed"},
	} {
		if got := test.state.internetLabel(); got != test.want {
			t.Errorf("tray label %q, want %q", got, test.want)
		}
	}
}
