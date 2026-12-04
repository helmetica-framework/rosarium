package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The UI bundle's stylesheet name carries a content hash that changes with
// every bundle release: no override may pin it.
func TestUIOverridesDoNotPinBundleAssets(t *testing.T) {
	hashed := regexp.MustCompile(`css/site-[0-9a-f]+\.css`)
	err := filepath.WalkDir("../ui", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if hashed.Match(b) {
			t.Errorf("%s pins a hashed bundle asset", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("../ui/partials/helmetica-styles.hbs"); err != nil {
		t.Error("helmetica-styles.hbs missing")
	}
}

// Generated pages have no source file of their own: the toolbar falls back
// to the page-edit-url attribute rosarium writes into them.
func TestToolbarFallsBackToEditURLAttribute(t *testing.T) {
	b, err := os.ReadFile("../ui/partials/toolbar.hbs")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"page.editUrl", "page.attributes.edit-url", "Edit this Page"} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).Match(b) {
			t.Errorf("toolbar.hbs lacks %s", want)
		}
	}
}

// GitHub Pages cannot proxy /js and /api/event, which the UI bundle's own
// Plausible snippet expects, so the hosted script is loaded from a partial.
func TestAnalyticsLoadsHostedPlausible(t *testing.T) {
	head, err := os.ReadFile("../ui/partials/head.hbs")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\{\{> helmetica-analytics\}\}`).Match(head) {
		t.Error("head.hbs does not include helmetica-analytics")
	}
	b, err := os.ReadFile("../ui/partials/helmetica-analytics.hbs")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"site.keys.plausibleHostedScript", `src="https://plausible.io/js/{{this}}"`, "plausible.init()"} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).Match(b) {
			t.Errorf("helmetica-analytics.hbs lacks %s", want)
		}
	}
	if regexp.MustCompile(`/api/event`).Match(b) {
		t.Error("helmetica-analytics.hbs points at a same-origin endpoint GitHub Pages does not serve")
	}
}
