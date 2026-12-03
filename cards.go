/*
Copyright © 2026 Seednode <seednode@seedno.de>
*/

package main

import (
	"html/template"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strings"

	"github.com/julienschmidt/httprouter"
)

const cardSize = 6

type CardRow struct {
	Category string
	Question any
	Answer   any
	Color    string
}

type CardPage struct {
	ShowNavigation bool
	Version  string
	Theme    string
	Settings bool
	Rows     []CardRow
}

func cardCategoryName(category Category) string {
	name := strings.TrimSpace(string(category))
	if name == "" {
		return "General"
	}
	return name
}

// Draw categories uniformly, without replacement, then a random question
// from each selected category. The lock protects both maps during reloads.
func (q *Questions) drawCard(r *http.Request) []QuestionId {
	enabled := getCategories(r, q)
	q.mu.RLock()
	defer q.mu.RUnlock()

	groups := make(map[string][]QuestionId)
	seen := make(map[Category]bool)
	for _, name := range enabled {
		category := Category(name)
		if seen[category] {
			continue
		}
		seen[category] = true

		for _, id := range q.index[category] {
			t := q.list[id]
			if t == nil || t.Category != category {
				continue
			}
			key := strings.ToLower(cardCategoryName(t.Category))
			groups[key] = append(groups[key], id)
		}
	}

	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	rand.Shuffle(len(keys), func(i, j int) {
		keys[i], keys[j] = keys[j], keys[i]
	})

	if len(keys) > cardSize {
		keys = keys[:cardSize]
	}
	ids := make([]QuestionId, 0, len(keys))
	for _, key := range keys {
		group := groups[key]
		ids = append(ids, group[rand.IntN(len(group))])
	}
	return ids
}

var cardColorPattern = regexp.MustCompile(ValidHexColor)

// Resolve a shareable card URL atomically and reject missing questions or
// duplicate categories, including alternate capitalization of a category.
func (q *Questions) cardRows(ids []QuestionId, colors map[Category]Color) ([]CardRow, bool) {
	if len(ids) < 1 || len(ids) > cardSize {
		return nil, false
	}
	q.mu.RLock()
	defer q.mu.RUnlock()

	rows := make([]CardRow, 0, len(ids))
	seen := make(map[string]bool)
	for _, id := range ids {
		t := q.list[id]
		if t == nil {
			return nil, false
		}
		name := cardCategoryName(t.Category)
		key := strings.ToLower(name)
		if seen[key] {
			return nil, false
		}
		seen[key] = true

		color := DefaultColor.Hex
		if c, ok := colors[t.Category]; ok && cardColorPattern.MatchString(c.Hex) {
			color = c.Hex
		}
		row := CardRow{Category: name, Question: t.Question, Answer: t.Answer, Color: color}
		if html {
			row.Question = template.HTML(t.Question)
			row.Answer = template.HTML(t.Answer)
		}
		rows = append(rows, row)
	}
	return rows, true
}

func getCardTemplate() string {
	return `<!DOCTYPE html>
<html lang="en-US">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />
    <meta name="Description" content="A very basic trivia webapp." />
    <title>Trivia</title>
    <link rel="preload" href="/css/AtkinsonHyperlegibleNext.ttf?v=92a357554bdc" as="font" type="font/ttf" crossorigin="anonymous" />
    <link rel="stylesheet" href="/css/{{.Theme}}.css" />
	<link rel="stylesheet" href="/css/trivia.css" />
    <script src="/js/toggleAnswer.js" defer></script>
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
  <body class="play-page card-page">
    <header class="site-header">
      <a class="brand" href="/" aria-label="Trivia home">trivia</a>
      <div class="play-header-actions">
        <a class="button secondary nav-button" href="/">Single mode</a>
        {{if .Settings}}<a class="button secondary nav-button" href="/settings?mode=card">Settings <span aria-hidden="true">⚙</span></a>{{end}}
      </div>
    </header>
    <main class="play-layout card-layout" id="main" data-mode="card">
      {{if .Rows}}
      <article class="trivia-sheet" aria-label="Trivia card">
        {{range .Rows}}
        <details class="trivia-row">
          <summary class="trivia-row-question">
            <span class="trivia-row-category">
              <svg class="trivia-row-color" width="14" height="14" viewBox="0 0 14 14" aria-hidden="true"><circle cx="7" cy="7" r="6" fill="{{.Color}}" stroke="currentColor" stroke-opacity=".25"/></svg>
              <span>{{.Category}}</span>
            </span>
            <span class="trivia-question-text">{{.Question}}</span>
            <svg class="trivia-chevron" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>
          </summary>
          <div class="trivia-row-answer">{{.Answer}}</div>
        </details>
        {{end}}
      </article>
      {{else}}
      <p class="card-empty">No questions available in the selected categories.</p>
      {{end}}
      <nav class="question-navigation card-navigation" id="navigation-buttons" aria-label="Card navigation" {{if not .ShowNavigation}}hidden{{end}}>
        <button type="button" class="button secondary previous-button" id="previous-question" aria-keyshortcuts="ArrowLeft" disabled><span aria-hidden="true">←</span> Previous</button>
        <a class="button secondary next-button" id="next-question" href="/card" aria-keyshortcuts="ArrowRight N">Next <span aria-hidden="true">→</span></a>
      </nav>
      {{if not .ShowNavigation}}<noscript><a class="button primary new-card" href="/card">New card <span aria-hidden="true">→</span></a></noscript>{{end}}
      <div class="navigation-guide" id="navigation-guide" hidden>
        <div class="keyboard-guide" role="img" aria-label="Left arrow: previous card. Right arrow: next card.">
          <span class="guide-item" aria-hidden="true"><kbd>←</kbd><span>Previous</span></span>
          <span class="guide-item" aria-hidden="true"><kbd>→</kbd><span>Next</span></span>
        </div>
        <div class="swipe-guide" role="img" aria-label="Swipe right for previous card; swipe left for next card.">
          <span class="guide-item swipe-item" aria-hidden="true"><svg width="70" height="38" viewBox="0 0 70 38" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="10" cy="10" r="3" class="swipe-origin"/><path d="M16 10h34m-6-6 6 6-6 6"/><g transform="translate(54 2)"><path d="M0 22V8a2.5 2.5 0 0 1 5 0v7l7 2a4 4 0 0 1 3 4v4l-2 5H4l-5-6a2.5 2.5 0 0 1 3-4l3 2" fill="var(--background)" stroke-linejoin="round"/></g></svg><span class="swipe-direction">Swipe right</span><span>Previous</span></span>
          <span class="guide-item swipe-item" aria-hidden="true"><svg width="70" height="38" viewBox="0 0 70 38" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="60" cy="10" r="3" class="swipe-origin"/><path d="M54 10H20m6-6-6 6 6 6"/><g transform="translate(16 2)"><path d="M0 22V8a2.5 2.5 0 0 1 5 0v7l7 2a4 4 0 0 1 3 4v4l-2 5H4l-5-6a2.5 2.5 0 0 1 3-4l3 2" fill="var(--background)" stroke-linejoin="round"/></g></svg><span class="swipe-direction">Swipe left</span><span>Next</span></span>
        </div>
      </div>
    </main>
  </body>
</html>`
}

func renderCard(w http.ResponseWriter, r *http.Request, tpl *template.Template, rows []CardRow, errorChannel chan<- error) {
	w.Header().Set("Content-Type", "text/html;charset=UTF-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self';")
	w.Header().Set("Cache-Control", "no-store")
	securityHeaders(w)

	if err := tpl.Execute(w, CardPage{
		Version: ReleaseVersion, Theme: getTheme(r), Settings: settings, Rows: rows,
		ShowNavigation: getNavigationButtons(r),
	}); err != nil {
		errorChannel <- err
	}
}

func serveNewCard(questions *Questions, tpl *template.Template, errorChannel chan<- error) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		w.Header().Set("Cache-Control", "no-store")
		ids := questions.drawCard(r)
		if len(ids) == 0 {
			renderCard(w, r, tpl, nil, errorChannel)
			return
		}
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = string(id)
		}
		http.Redirect(w, r, "/card/"+strings.Join(parts, ","), http.StatusSeeOther)
	}
}

func serveCard(questions *Questions, colors map[Category]Color, tpl *template.Template, errorChannel chan<- error) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		w.Header().Set("Cache-Control", "no-store")
		parts := strings.Split(p.ByName("ids"), ",")
		if len(parts) > cardSize {
			http.Redirect(w, r, "/card", http.StatusSeeOther)
			return
		}
		ids := make([]QuestionId, len(parts))
		for i, part := range parts {
			ids[i] = QuestionId(part)
		}
		rows, ok := questions.cardRows(ids, colors)
		if !ok {
			http.Redirect(w, r, "/card", http.StatusSeeOther)
			return
		}
		renderCard(w, r, tpl, rows, errorChannel)
	}
}

func registerCards(mux *httprouter.Router, colors map[Category]Color, questions *Questions, errorChannel chan<- error) {
	tpl, err := template.New("card").Parse(getCardTemplate())
	if err != nil {
		errorChannel <- err
		return
	}
	mux.GET("/card", serveNewCard(questions, tpl, errorChannel))
	mux.GET("/card/:ids", serveCard(questions, colors, tpl, errorChannel))
}
