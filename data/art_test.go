package data

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestOperationsArt(t *testing.T) {
	var cat struct {
		Style    string
		Families map[string]string
		Items    []ArtItem
	}
	if err := json.Unmarshal(artJSON, &cat); err != nil {
		t.Fatal(err)
	}
	if cat.Style == "" || len(cat.Items) == 0 {
		t.Fatal("missing brief")
	}
	seen := map[string]bool{}
	safe := regexp.MustCompile("^[a-z0-9-]+$")
	for _, item := range cat.Items {
		if !safe.MatchString(item.ID) || !safe.MatchString(item.Batch) || seen[item.ID] || cat.Families[item.Family] == "" || item.Draw == "" || item.Display == "" || item.Size < 1 || len(item.Options) != 3 {
			t.Fatal(item.ID)
		}
		seen[item.ID] = true
		options := map[string]bool{}
		for _, direction := range item.Options {
			if direction == "" || options[direction] {
				t.Fatal(item.ID)
			}
			options[direction] = true
		}
	}
}
