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

func cardTestQuestions() *Questions {
	q := &Questions{index: map[Category][]QuestionId{}, list: map[QuestionId]*Trivia{}}
	for _, category := range []Category{"History", "Geography", "Science", "Art", "Music", "Sports", "Literature", "history"} {
		for _, suffix := range []string{"1", "2"} {
			id := QuestionId(string(category) + suffix)
			q.index[category] = append(q.index[category], id)
			q.list[id] = &Trivia{Question: "Question " + suffix, Answer: "Answer " + suffix, Category: category}
		}
	}
	return q
}

func TestDrawCardDistinctCategories(t *testing.T) {
	q := cardTestQuestions()
	r := httptest.NewRequest(http.MethodGet, "/card", nil)
	for i := 0; i < 100; i++ {
		ids := q.drawCard(r)
		if len(ids) != cardSize {
			t.Fatalf("draw contains %d questions", len(ids))
		}
		rows, ok := q.cardRows(ids, nil)
		if !ok {
			t.Fatal("draw has a repeated category or invalid question")
		}
		seen := map[string]bool{}
		for _, row := range rows {
			key := strings.ToLower(row.Category)
			if seen[key] {
				t.Fatalf("duplicate category: %s", row.Category)
			}
			seen[key] = true
		}
	}
}

func TestDrawCardFiltersAndSmallPool(t *testing.T) {
	old := settings
	settings = true
	t.Cleanup(func() { settings = old })
	q := cardTestQuestions()
	r := httptest.NewRequest(http.MethodGet, "/card", nil)
	r.AddCookie(&http.Cookie{Name: "enabledCategories", Value: "History,History,history,Science,Missing"})
	ids := q.drawCard(r)
	if len(ids) != 2 {
		t.Fatalf("expected two distinct available categories, got %v", ids)
	}
	rows, ok := q.cardRows(ids, nil)
	if !ok {
		t.Fatal("invalid card")
	}
	for _, row := range rows {
		if !strings.EqualFold(row.Category, "History") && row.Category != "Science" {
			t.Fatalf("unexpected category %q", row.Category)
		}
	}
	empty := &Questions{}
	if len(empty.drawCard(r)) != 0 {
		t.Fatal("empty database must return no questions")
	}
}

func TestCardRejectsDuplicateAndMissingQuestions(t *testing.T) {
	q := cardTestQuestions()
	for _, ids := range [][]QuestionId{
		{"History1", "History2"},
		{"History1", "history2"},
		{"History1", "missing"},
		{},
		{"History1", "Geography1", "Science1", "Art1", "Music1", "Sports1", "Literature1"},
	} {
		if _, ok := q.cardRows(ids, nil); ok {
			t.Fatalf("accepted invalid card %v", ids)
		}
	}
}

func TestCardUI(t *testing.T) {
	old := html
	html = false
	t.Cleanup(func() { html = old })
	q := cardTestQuestions()
	q.list["History1"].Question = "What is <b>this</b>?"
	q.list["History1"].Answer = "A <script> tag"
	tpl := template.Must(template.New("card").Parse(getCardTemplate()))
	rows, ok := q.cardRows([]QuestionId{"History1", "Science1"}, map[Category]Color{"History": {Hex: "#925749"}})
	if !ok {
		t.Fatal("invalid card")
	}
	for _, theme := range []string{"lightMode", "darkMode"} {
		var rendered bytes.Buffer
		if err := tpl.Execute(&rendered, CardPage{Theme: theme, Rows: rows, Settings: true}); err != nil {
			t.Fatal(err)
		}
		page := rendered.String()
		for _, expected := range []string{
			"/css/" + theme + ".css", "rel=\"preload\" href=\"/css/AtkinsonHyperlegibleNext.ttf?v=92a357554bdc\" as=\"font\" type=\"font/ttf\" crossorigin=\"anonymous\"", "fill=\"#925749\"", "What is &lt;b&gt;this&lt;/b&gt;?",
			"A &lt;script&gt; tag", "href=\"/card\"", "href=\"/settings?mode=card\"",
			"Single mode", "<noscript>", "id=\"main\" data-mode=\"card\"",
			"id=\"navigation-buttons\" aria-label=\"Card navigation\" hidden",
			"id=\"previous-question\"", "id=\"next-question\"", "src=\"/js/toggleAnswer.js\"",
		} {
			if !strings.Contains(page, expected) {
				t.Errorf("missing %q", expected)
			}
		}
		if strings.Count(page, "New card") != 1 || !strings.Contains(page, "<noscript><a class=\"button primary new-card\"") {
			t.Error("new card button must be a no-script fallback only")
		}
		if strings.Count(page, "<details class=\"trivia-row\">") != 2 {
			t.Error("expected two independent, initially closed disclosures")
		}
		rendered.Reset()
		if err := tpl.Execute(&rendered, CardPage{Theme: theme, Rows: rows, ShowNavigation: true}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(rendered.String(), "aria-label=\"Card navigation\" hidden") || strings.Contains(rendered.String(), "New card") {
			t.Error("optional navigation buttons should be visible without the fallback")
		}
	}

	html = true
	rows, ok = q.cardRows([]QuestionId{"History1"}, nil)
	if !ok {
		t.Fatal("invalid HTML card")
	}
	if _, ok := rows[0].Question.(template.HTML); !ok {
		t.Error("HTML mode should preserve trusted question markup")
	}
}

func TestCardRoutes(t *testing.T) {
	q := cardTestQuestions()
	errs := make(chan error, 10)
	mux := httprouter.New()
	registerCards(mux, nil, q, errs)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/card", nil))
	if w.Code != http.StatusSeeOther || !strings.HasPrefix(w.Header().Get("Location"), "/card/") {
		t.Fatalf("expected a shareable card redirect, got %d %q", w.Code, w.Header().Get("Location"))
	}
	location := w.Header().Get("Location")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, location, nil))
	if w.Code != http.StatusOK || strings.Count(w.Body.String(), "<details class=\"trivia-row\">") != cardSize {
		t.Fatalf("card route did not render six questions: %d", w.Code)
	}
	for _, path := range []string{"/card/History1,History2", "/card/missing"} {
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/card" {
			t.Errorf("invalid card must redirect to a fresh draw: %s", path)
		}
	}
	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
}
