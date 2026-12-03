/*
Copyright © 2026 Seednode <seednode@seedno.de>
*/

package main

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func TestQuestionUI(t *testing.T) {
	tpl := template.Must(template.New("question").Parse(getQuestionTemplate()))
	for _, theme := range []string{"lightMode", "darkMode"} {
		var rendered bytes.Buffer
		q := Question{
			Theme: theme, Question: "What is <b>this</b>?", Answer: "An answer",
			Category: "Art & Culture", Color: "#925749",
		}
		if err := tpl.Execute(&rendered, q); err != nil {
			t.Fatal(err)
		}
		for _, expected := range []string{
			"/css/" + theme + ".css", "rel=\"preload\" href=\"/css/AtkinsonHyperlegibleNext.ttf?v=92a357554bdc\" as=\"font\" type=\"font/ttf\" crossorigin=\"anonymous\"", ".footer {background-color:#925749;}",
			"Art &amp; Culture</span>", "What is &lt;b&gt;this&lt;/b&gt;?",
			"<details", "<summary", "id=\"answer\"", "id=\"answer-popup\"", "id=\"next-question\"",
			"aria-controls=\"answer\"",
			"aria-keyshortcuts=\"Space\"", "aria-keyshortcuts=\"ArrowRight N\"",
			"id=\"previous-question\"", "aria-keyshortcuts=\"ArrowLeft\" disabled",
			"aria-label=\"Question navigation\" hidden",
			"id=\"navigation-guide\" hidden", "Swipe right for previous question",
			"Left arrow: previous question", "<noscript>", "<title>Trivia</title>",
			"aria-label=\"Trivia home\">\n        trivia\n", "Swipe right</span>", "Swipe left</span>",
			"viewport-fit=cover", "class=\"question-stage\"", "class=\"question-body\"", "class=\"question-category\"",
		} {
			if !strings.Contains(rendered.String(), expected) {
				t.Errorf("theme %s: missing %q", theme, expected)
			}
		}
		for _, unwanted := range []string{"Think of your answer", "Random question</span>", "The answer</p>", "keyboard-shortcuts", "Source code", "Random question</title>", "brand-mark", "brand-period", "question-card", "card-top", "card-bottom", "brand-icon", "(AC)"} {
			if strings.Contains(rendered.String(), unwanted) {
				t.Errorf("unexpected nonessential copy %q", unwanted)
			}
		}
		if strings.Contains(rendered.String(), "id=\"settings-link\"") {
			t.Error("settings link should be absent when disabled")
		}

		rendered.Reset()
		q.ShowNavigation = true
		if err := tpl.Execute(&rendered, q); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(rendered.String(), "aria-label=\"Question navigation\" hidden") ||
			strings.Contains(rendered.String(), "<noscript>") {
			t.Error("enabled navigation must render visible controls without the fallback")
		}
	}
}

func TestSettingsUI(t *testing.T) {
	tpl := template.Must(template.New("settings").Parse(getSettingsTemplate()))
	var rendered bytes.Buffer
	data := CategoryToggle{
		Theme: "lightMode",
		Categories: []CategoryOption{
			{Name: "Art & Culture", Checked: true},
			{Name: "<script>"},
		},
	}
	if err := tpl.Execute(&rendered, data); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"name=\"Art &amp; Culture\" checked", "&lt;script&gt;",
		"id=\"category-search\"", "value=\"lightMode\" checked",
		"id=\"category-status\"", "id=\"theme-status\"",
		"id=\"show-navigation\"", "Show navigation buttons",
		"rel=\"preload\" href=\"/css/AtkinsonHyperlegibleNext.ttf?v=92a357554bdc\" as=\"font\" type=\"font/ttf\" crossorigin=\"anonymous\"",
		"aria-label=\"Trivia home\">trivia</a>",
	} {
		if !strings.Contains(rendered.String(), expected) {
			t.Errorf("missing %q", expected)
		}
	}
	for _, unwanted := range []string{"Make it yours", "Choose what you want to play", "Choose which topics", "Pick the theme", "brand-mark", "brand-period", "brand-icon"} {
		if strings.Contains(rendered.String(), unwanted) {
			t.Errorf("unexpected nonessential copy %q", unwanted)
		}
	}
	if strings.Contains(rendered.String(), "id=\"show-navigation\" checked") {
		t.Error("navigation buttons should be disabled by default")
	}
	if strings.Contains(rendered.String(), "<script>") {
		t.Error("category markup must be escaped")
	}

	rendered.Reset()
	if err := tpl.Execute(&rendered, CategoryToggle{Theme: "darkMode"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "No categories are available yet.") {
		t.Error("missing empty state")
	}
}

func TestThemeSettingsValidation(t *testing.T) {
	for _, theme := range []string{"lightMode", "darkMode", "invalid"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/settings/theme/"+theme, nil)
		serveThemeSettings()(w, r, httprouter.Params{{Key: "theme", Value: theme}})
		if theme == "invalid" {
			if w.Code != http.StatusBadRequest || len(w.Result().Cookies()) != 0 {
				t.Error("invalid theme must not set a cookie")
			}
			continue
		}
		cookies := w.Result().Cookies()
		if w.Code != http.StatusOK || len(cookies) != 1 || cookies[0].Value != theme {
			t.Errorf("theme %s was not saved", theme)
		}
	}
}

func TestNavigationSettings(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if getNavigationButtons(r) {
		t.Fatal("navigation buttons must default to off")
	}
	for _, mode := range []string{"on", "off", "invalid"} {
		w := httptest.NewRecorder()
		serveNavigationSettings()(w, r, httprouter.Params{{Key: "mode", Value: mode}})
		cookies := w.Result().Cookies()
		if mode == "invalid" {
			if w.Code != http.StatusBadRequest || len(cookies) != 0 {
				t.Error("invalid mode must not set a cookie")
			}
			continue
		}
		if w.Code != http.StatusNoContent || len(cookies) != 1 || cookies[0].Value != mode {
			t.Errorf("navigation mode %s was not saved", mode)
			continue
		}
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.AddCookie(cookies[0])
		if getNavigationButtons(request) != (mode == "on") {
			t.Errorf("navigation mode %s was not read correctly", mode)
		}
	}
}
