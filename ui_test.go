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
			Category: "Art & Culture", Color: "#925749", Abbreviation: "(AC)",
		}
		if err := tpl.Execute(&rendered, q); err != nil {
			t.Fatal(err)
		}
		for _, expected := range []string{
			"/css/" + theme + ".css", ".footer {background-color:#925749;}",
			"Art &amp; Culture", "(AC)", "What is &lt;b&gt;this&lt;/b&gt;?",
			"<details", "<summary", "id=\"answer\"", "id=\"next-question\"",
			"aria-keyshortcuts=\"Space\"", "aria-keyshortcuts=\"ArrowRight N\"",
			"id=\"previous-question\"", "aria-keyshortcuts=\"ArrowLeft\" disabled",
			"aria-label=\"Question navigation\"",
		} {
			if !strings.Contains(rendered.String(), expected) {
				t.Errorf("theme %s: missing %q", theme, expected)
			}
		}
		for _, unwanted := range []string{"Think of your answer", "Random question</span>", "The answer</p>", "keyboard-shortcuts", "Source code"} {
			if strings.Contains(rendered.String(), unwanted) {
				t.Errorf("unexpected nonessential copy %q", unwanted)
			}
		}
		if strings.Contains(rendered.String(), "id=\"settings-link\"") {
			t.Error("settings link should be absent when disabled")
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
	} {
		if !strings.Contains(rendered.String(), expected) {
			t.Errorf("missing %q", expected)
		}
	}
	for _, unwanted := range []string{"Make it yours", "Choose what you want to play", "Choose which topics", "Pick the theme"} {
		if strings.Contains(rendered.String(), unwanted) {
			t.Errorf("unexpected nonessential copy %q", unwanted)
		}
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
