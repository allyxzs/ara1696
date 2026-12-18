package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	d := Demo()
	if d.Total != 4 || d.OverdueCount != 1 || d.CompleteCount != 3 {
		t.Fatalf("demo = %+v", d)
	}
}
func TestCompletenessAndOverdue(t *testing.T) {
	s, err := Analyze([]byte(`[{"date":"2026-12-01","title":"A","observation":"o","result":"r","next_step":"n","due":"2026-12-02"}]`))
	if err != nil || s.Items[0].Score != 100 || !s.Items[0].Overdue || s.Items[0].Category != "Overdue next step" {
		t.Fatalf("%+v %v", s, err)
	}
	s, err = Analyze([]byte(`[{"date":"2026-12-01","title":"B"}]`))
	if err != nil || s.Items[0].Score != 33 {
		t.Fatalf("%+v %v", s, err)
	}
}
func TestRejectsBadInput(t *testing.T) {
	if _, err := Analyze([]byte(`[]`)); err == nil {
		t.Fatal("empty accepted")
	}
	if _, err := Analyze([]byte(`[{"date":"nope","title":"A"}]`)); err == nil {
		t.Fatal("bad date accepted")
	}
}
func TestChartDeterministic(t *testing.T) {
	if Chart() != Chart() || !strings.Contains(Chart(), "Buffer titration") {
		t.Fatal("chart")
	}
}
func TestTrilingualPageAndReadmes(t *testing.T) {
	i18n := PAGE[strings.Index(PAGE, "const I18N="):strings.Index(PAGE, "const EXAMPLE=")]
	for _, k := range []string{"title", "subtitle", "hero", "demo", "run", "input", "result", "total", "average", "top", "search", "filter", "all", "privacy", "language", "score", "category", "detail", "open", "port", "empty", "limit"} {
		if strings.Count(i18n, `"`+k+`":`) != 3 {
			t.Fatalf("i18n key %s count != 3", k)
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(PAGE, s) {
			t.Fatal("missing " + s)
		}
	}
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("readme links")
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.md") {
			t.Fatal(f)
		}
	}
}
func TestAPI(t *testing.T) {
	code, _, body := handle("GET", "/api/health", nil)
	if code != 200 || !strings.Contains(string(body), `"ok":true`) {
		t.Fatal(string(body))
	}
	code, _, _ = handle("POST", "/api/review", []byte(`{bad`))
	if code != 400 {
		t.Fatal(code)
	}
}
