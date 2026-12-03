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
	for name, version := range map[string]string{
		"AtkinsonHyperlegibleNext.ttf":        "92a357554bdc",
		"AtkinsonHyperlegibleNext-Italic.ttf": "a21e13bcbacc",
	} {
		w := httptest.NewRecorder()
		path := "/css/" + name + "?v=" + version
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "font/ttf" {
			t.Fatalf("%s: unexpected response %d %s", name, w.Code, w.Header().Get("Content-Type"))
		}
		b := w.Body.Bytes()
		if len(b) < 4 || string(b[:4]) != "\x00\x01\x00\x00" {
			t.Fatalf("%s: invalid TrueType signature", name)
		}
		if got := w.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Fatalf("%s: unexpected cache policy %q", name, got)
		}
		etag := w.Header().Get("ETag")
		if etag == "" {
			t.Fatalf("%s: missing ETag", name)
		}
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("If-None-Match", etag)
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusNotModified || w.Body.Len() != 0 {
			t.Fatalf("%s: conditional request should return 304", name)
		}
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/css/"+name, nil))
		if w.Header().Get("Cache-Control") != "public, no-cache" {
			t.Fatalf("%s: unversioned font should revalidate", name)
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
