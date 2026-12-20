// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testMAC = "AA:BB:CC:DD:EE:FF"

func request(t *testing.T, link *fakeTrainLink, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	srv := newHTTPServer("", func(string) (*LionchiefController, error) {
		if link == nil {
			return nil, errors.New("no train")
		}
		return link.controller(t), nil
	})
	w := httptest.NewRecorder()
	srv.Handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestCommandsEndpoint(t *testing.T) {
	ok := `{"commands":[{"horn":true},{"horn":false}]}`
	cases := []struct {
		name string
		link *fakeTrainLink
		mac  string
		body string
		want int
	}{
		{"success", &fakeTrainLink{}, testMAC, ok, http.StatusOK},
		{"bad MAC", &fakeTrainLink{}, "nope", ok, http.StatusBadRequest},
		{"bad JSON", &fakeTrainLink{}, testMAC, "{", http.StatusBadRequest},
		{"bad command", &fakeTrainLink{}, testMAC, `{"commands":[{"speed":99}]}`, http.StatusBadRequest},
		{"no train", nil, testMAC, ok, http.StatusInternalServerError},
		{"write fails", &fakeTrainLink{failWrites: 100}, testMAC, ok, http.StatusInternalServerError},
	}
	for _, c := range cases {
		if c.name == "write fails" && testing.Short() {
			continue
		}
		w := request(t, c.link, "POST", "/commands/"+c.mac, c.body)
		if w.Code != c.want {
			t.Errorf("%s: got %d %q, want %d", c.name, w.Code, w.Body, c.want)
		}
	}
}

func TestNothingIsSentWhenAnyCommandIsInvalid(t *testing.T) {
	f := &fakeTrainLink{}
	request(t, f, "POST", "/commands/"+testMAC, `{"commands":[{"speed":5},{"fly":true}]}`)
	if f.writes != 0 {
		t.Fatalf("wrote %d frames", f.writes)
	}
}

func TestHealthAndVersion(t *testing.T) {
	for path, want := range map[string]string{"/health": "healthy", "/version": "dev"} {
		if w := request(t, nil, "GET", path, ""); w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %q", path, w.Code, w.Body)
		}
	}
}

func TestDefaultPort(t *testing.T) {
	if got := newHTTPServer("", nil).Addr; got != ":8080" {
		t.Errorf("got %s", got)
	}
	if got := newHTTPServer("9000", nil).Addr; got != ":9000" {
		t.Errorf("got %s", got)
	}
}

type brokenWriter struct{ *httptest.ResponseRecorder }

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("client gone") }

func TestHealthSurvivesAClientThatLeft(t *testing.T) {
	handleHealth(brokenWriter{httptest.NewRecorder()}, nil)
}

func TestRunReportsABadPort(t *testing.T) {
	if err := run("not-a-port"); err == nil {
		t.Fatal("want error")
	}
}
