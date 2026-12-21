package data

import (
	_ "embed"
	"encoding/json"
)

//go:embed operations_art.json
var artJSON []byte

//go:embed token_spins.json
var spinsJSON []byte

type ArtItem struct {
	ID, Batch, Family, Draw, Display string
	Size                             int
	Options                          []string
}

func ArtItems() []ArtItem {
	var catalog struct{ Items []ArtItem }
	if json.Unmarshal(artJSON, &catalog) != nil {
		return nil
	}
	var spins struct {
		Batch   string
		Options []string
	}
	if json.Unmarshal(spinsJSON, &spins) == nil && spins.Batch != "" {
		catalog.Items = append(catalog.Items, ArtItem{ID: "paired-spins", Family: "spin", Batch: spins.Batch, Size: 256, Display: "120, 48, 24", Options: spins.Options})
	}
	return catalog.Items
}
