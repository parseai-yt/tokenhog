package catalog

import (
	"os"
	"testing"
)

func TestDefaultsAreValid(t *testing.T) {
	if err := C.Validate(C.Defaults); err != nil {
		t.Fatal(err)
	}
	for name, th := range C.Themes {
		if len(th.Gradient) < 2 || len(th.Title) < 1 || th.Pill == "" {
			t.Errorf("theme %s is missing gradient, title or pill", name)
		}
	}
}

func TestSiteHasTheSameCatalog(t *testing.T) {
	got, err := os.ReadFile("../site/catalog.js")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "window.CATALOG = "+string(Raw)+";\n" {
		t.Fatal("site/catalog.js is out of date, run scripts/build-site.sh")
	}
}
