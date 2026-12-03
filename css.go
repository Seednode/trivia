/*
Copyright © 2026 Seednode <seednode@seedno.de>
*/

package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed css/*
var css embed.FS

func serveCss(errorChannel chan<- error) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fname := strings.TrimPrefix(r.URL.Path, "/")

		data, err := css.ReadFile(fname)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Length", strconv.Itoa(len(data)))

		switch {
		case strings.HasSuffix(fname, ".ttf"):
			w.Header().Set("Content-Type", "font/ttf")
			// The embedded font URLs are versioned by their Git blob hashes.
			// Only known versioned assets can be cached as immutable.
			version := ""
			switch fname {
			case "css/AtkinsonHyperlegibleNext.ttf":
				version = "92a357554bdc"
			case "css/AtkinsonHyperlegibleNext-Italic.ttf":
				version = "a21e13bcbacc"
			}
			if version != "" && r.URL.Query().Get("v") == version {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, no-cache")
			}
			w.Header().Set("ETag", fmt.Sprintf("\"%x\"", sha256.Sum256(data)))
		case strings.HasSuffix(fname, ".txt"):
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		default:
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		}

		w.Header().Add("Content-Security-Policy", "default-src 'self'")

		securityHeaders(w)

		// ServeContent handles conditional requests for font assets, including
		// If-None-Match and byte ranges, while retaining their explicit MIME type.
		if strings.HasSuffix(fname, ".ttf") {
			http.ServeContent(w, r, fname, time.Time{}, bytes.NewReader(data))
			return
		}

		_, err = w.Write(data)
		if err != nil {
			errorChannel <- err

			return
		}
	}
}

func registerCss(mux *httprouter.Router, errorChannel chan<- error) {
	mime.AddExtensionType(".css", "text/css; charset=utf-8")

	mux.GET("/css/:css", serveCss(errorChannel))
}
