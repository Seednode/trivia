/*
Copyright © 2026 Seednode <seednode@seedno.de>
*/

package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

type SelectedCategories struct {
	Categories []string `json:"categories"`
}

type CategoryToggle struct {
	BackURL         string
	ShowNavigation  bool
	Version         string
	Theme           string
	Categories      []CategoryOption
}

type CategoryOption struct {
	Name    string
	Checked bool
}

func getSettingsTemplate() string {
	return `<!DOCTYPE html>
<html lang="en-US">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="Description" content="A very basic trivia webapp." />
    <title>Trivia — Settings</title>
    <link rel="preload" href="/css/AtkinsonHyperlegibleNext.ttf?v=92a357554bdc" as="font" type="font/ttf" crossorigin="anonymous" />
    <script src="/js/toggleCategories.js" defer></script>
	<script src="/js/toggleTheme.js" defer></script>
    <script src="/js/toggleNavigation.js" defer></script>
    <link id="theme-stylesheet" rel="stylesheet" href="/css/{{.Theme}}.css" />
	<link rel="stylesheet" href="/css/trivia.css" />
    <link rel="apple-touch-icon" sizes="180x180" href="/favicons/apple-touch-icon.webp" />
    <link rel="icon" type="image/webp" sizes="32x32" href="/favicons/favicon-32x32.webp" />
    <link rel="icon" type="image/webp" sizes="16x16" href="/favicons/favicon-16x16.webp" />
    <link rel="manifest" href="/favicons/site.webmanifest" crossorigin="use-credentials" />
    <link rel="mask-icon" href="/favicons/safari-pinned-tab.svg" color="#5bbad5" />
    <meta name="msapplication-TileColor" content="#da532c" />
    <meta name="theme-color" content="#ffffff" />
    <meta property="og:site_name" content="https://github.com/Seednode/trivia" />
    <meta property="og:title" content="Trivia v{{.Version}}" />
    <meta property="og:description" content="A very basic trivia webapp." />
    <meta property="og:url" content="https://github.com/Seednode/trivia" />
    <meta property="og:type" content="website" />
    <meta property="og:image" content="/favicons/apple-touch-icon.webp" />
  </head>
  <body class="settings-page">
    <header class="site-header">
      <a class="brand" href="/" aria-label="Trivia home">trivia</a>
      <a class="button secondary nav-button" href="{{if .BackURL}}{{.BackURL}}{{else}}/{{end}}"> <span aria-hidden="true">←</span> Back</a>
    </header>
    <main class="settings-layout" id="main">
      <div class="page-intro">
        <h1>Settings</h1>
      </div>
      <div class="settings-grid">
        <section class="settings-card" aria-labelledby="categories-heading">
          <div class="section-heading">
            <h2 id="categories-heading">Categories</h2>
          </div>
          {{if .Categories}}
          <div class="category-toolbar">
            <label class="sr-only" for="category-search">Search categories</label>
            <input type="search" id="category-search" placeholder="Search categories…" autocomplete="off" />
            <div class="selection-tools">
              <span class="selection-count" id="category-count" aria-live="polite"></span>
              <div class="select-buttons">
                <button type="button" id="select-all" class="button secondary compact">Select all</button>
                <button type="button" id="select-none" class="button secondary compact">Clear all</button>
              </div>
            </div>
          </div>
          <ul class="category-list" id="category-list">
            {{range .Categories}}
            <li><label class="choice"><input type="checkbox" name="{{.Name}}" {{if .Checked}}checked{{end}}/><span>{{.Name}}</span></label></li>
            {{end}}
          </ul>
          <p id="no-category-results" class="empty-state" hidden>No matching categories.</p>
          <div class="settings-actions">
            <button type="button" id="set-categories" class="button primary">Save categories</button>
            <p class="status" id="category-status" role="status"></p>
          </div>
          {{else}}
          <p class="empty-state">No categories are available yet.</p>
          {{end}}
        </section>
        <section class="settings-card theme-card" aria-labelledby="theme-heading">
          <div class="section-heading">
            <h2 id="theme-heading">Appearance</h2>
          </div>
          <fieldset class="theme-options">
            <legend class="sr-only">Color theme</legend>
            <label class="theme-choice">
              <input type="radio" id="light-mode" name="theme" value="lightMode" {{if eq .Theme "lightMode"}}checked{{end}} />
              <span class="theme-preview preview-light" aria-hidden="true"><i></i><i></i><i></i></span>
              <span class="theme-name">Light</span>
            </label>
            <label class="theme-choice">
              <input type="radio" id="dark-mode" name="theme" value="darkMode" {{if eq .Theme "darkMode"}}checked{{end}} />
              <span class="theme-preview preview-dark" aria-hidden="true"><i></i><i></i><i></i></span>
              <span class="theme-name">Dark</span>
            </label>
          </fieldset>
          <div class="settings-actions">
            <button type="button" id="set-theme" class="button primary">Save appearance</button>
            <p class="status" id="theme-status" role="status"></p>
          </div>
          <div class="navigation-setting">
            <h3>Navigation</h3>
            <label class="choice navigation-choice" for="show-navigation"><span>Show navigation buttons</span><input type="checkbox" id="show-navigation" {{if .ShowNavigation}}checked{{end}} /></label>
            <p class="status" id="navigation-status" role="status"></p>
          </div>
        </section>
      </div>
      <noscript><p class="empty-state">Enable JavaScript to save your settings.</p></noscript>
    </main>
    <footer class="site-footer"><span>Trivia v{{.Version}}</span><a href="https://github.com/Seednode/trivia">Source code <span aria-hidden="true">↗</span></a></footer>
  </body>
</html>`
}

func serveSettingsPage(questions *Questions, tpl *template.Template, errorChannel chan<- error) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		w.Header().Set("Content-Type", "text/html;charset=UTF-8")

		w.Header().Set("Content-Security-Policy", "default-src 'self';")

		securityHeaders(w)

		selected := getCategories(r, questions)
		options := make([]CategoryOption, 0)

		for _, category := range questions.CategoryStrings() {
			options = append(options, CategoryOption{
				Name:    category,
				Checked: slices.Contains(selected, category),
			})
		}

		backURL := "/"
		if r.URL.Query().Get("mode") == "card" {
			backURL = "/card"
		}

		categoryToggle := CategoryToggle{
			BackURL:         backURL,
			Version:         ReleaseVersion,
			Theme:           getTheme(r),
			Categories:      options,
			ShowNavigation:  getNavigationButtons(r),
		}

		err := tpl.Execute(w, categoryToggle)
		if err != nil {
			errorChannel <- err
		}
	}
}

func serveCategorySettings(questions *Questions, errorChannel chan<- error) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		startTime := time.Now()

		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "Unable to read category settings", http.StatusBadRequest)
			errorChannel <- err

			return
		}

		var selected SelectedCategories
		err = json.Unmarshal(data, &selected)
		if err != nil {
			http.Error(w, "Invalid category settings", http.StatusBadRequest)
			errorChannel <- err

			return
		}

		enabled := questions.CategoryStrings()

		c := []string{}

		for _, s := range selected.Categories {
			for _, e := range enabled {
				if s == e {
					c = append(c, s)
				}
			}
		}

		setCookie("enabledCategories", strings.Join(c, ","), w)

		if verbose {
			fmt.Printf("%s | %s => %s (Selected %d/%d categories)\n",
				startTime.Format(logDate),
				realIP(r),
				r.RequestURI,
				len(c),
				len(enabled))
		}
	}
}

func serveThemeSettings() httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		startTime := time.Now()

		theme := p.ByName("theme")
		if theme != "lightMode" && theme != "darkMode" {
			http.Error(w, "Invalid theme", http.StatusBadRequest)
			return
		}

		setCookie("colorTheme", theme, w)

		if verbose {
			fmt.Printf("%s | %s => %s\n",
				startTime.Format(logDate),
				realIP(r),
				r.RequestURI)
		}
	}
}

func serveNavigationSettings() httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		mode := p.ByName("mode")
		if mode != "on" && mode != "off" {
			http.Error(w, "Invalid navigation setting", http.StatusBadRequest)
			return
		}

		setCookie("showNavigationButtons", mode, w)
		w.WriteHeader(http.StatusNoContent)
	}
}

func registerSettingsPage(mux *httprouter.Router, questions *Questions, errorChannel chan<- error) {
	template, err := template.New("settings").Parse(getSettingsTemplate())
	if err != nil {
		errorChannel <- err

		return
	}

	mux.GET("/settings", serveSettingsPage(questions, template, errorChannel))
	mux.POST("/settings/categories", serveCategorySettings(questions, errorChannel))
	mux.POST("/settings/theme/:theme", serveThemeSettings())
	mux.POST("/settings/navigation/:mode", serveNavigationSettings())
}
