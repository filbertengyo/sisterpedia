package catalog

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestShippedCatalogFramesImages(t *testing.T) {
	c, err := Load("../../../data/catalog.json")
	if err != nil {
		t.Fatal(err)
	}

	p, err := c.Product("P001")
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(p)

	for _, want := range []string{`"zoom":1`, `"pan_x":0.5`, `"pan_y":0`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s missing %s", out, want)
		}
	}

	if strings.Contains(string(out), "series") || strings.Contains(string(out), "sister_of") {
		t.Errorf("unexpected reference-only field in %s", out)
	}
}

func TestParseRejectsBadFraming(t *testing.T) {
	for _, framing := range []string{`"zoom":0.5`, `"pan_x":-0.1`, `"pan_y":1.2`} {
		doc := `{"products":[{"product_id":"P1","base_price":1,` + framing + `}],"discounts":[{"code":"NONE"}]}`
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("accepted %s", framing)
		}
	}
}
