package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func TestEmbeddedFontAssets(t *testing.T) {
	mux := httprouter.New()
	registerCss(mux, make(chan error, 1))
	for _, name := range []string{"AtkinsonHyperlegibleNext.ttf", "AtkinsonHyperlegibleNext-Italic.ttf"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/css/"+name, nil))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "font/ttf" {
			t.Fatalf("%s: unexpected response %d %s", name, w.Code, w.Header().Get("Content-Type"))
		}
		b := w.Body.Bytes()
		if len(b) < 4 || string(b[:4]) != "\x00\x01\x00\x00" {
			t.Fatalf("%s: invalid TrueType signature", name)
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/css/AtkinsonHyperlegibleNext-OFL.txt", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "SIL OPEN FONT LICENSE") {
		t.Fatal("missing font license")
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/css/missing.ttf", nil))
	if w.Code != http.StatusNotFound {
		t.Fatal("missing font must return 404")
	}
}
