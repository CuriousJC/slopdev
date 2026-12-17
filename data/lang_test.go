package data

import (
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for lang, words := range c {
		for key, v := range words {
			original := c["en"][key]
			if original == "" || v == "" || strings.Count(original, "%d") != strings.Count(v, "%d") {
				t.Errorf("%s/%s invalid", lang, key)
			}
		}
	}
	if c.Word("missing", "play") != "Play" {
		t.Fatal("English fallback")
	}
}
