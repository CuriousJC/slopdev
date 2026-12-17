package data

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
)

//go:embed lang/*/ui.json
var locales embed.FS

type Catalog map[string]map[string]string

func Load() (Catalog, error) {
	c := Catalog{}
	dirs, err := fs.ReadDir(locales, "lang")
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		b, err := locales.ReadFile("lang/" + d.Name() + "/ui.json")
		if err != nil {
			return nil, err
		}
		var words map[string]string
		if err = json.Unmarshal(b, &words); err != nil {
			return nil, err
		}
		c[d.Name()] = words
	}
	if len(c["en"]) == 0 {
		return nil, fmt.Errorf("missing English catalog")
	}
	return c, nil
}

func (c Catalog) Word(lang, key string) string {
	if w := c[lang][key]; w != "" {
		return w
	}
	if w := c["en"][key]; w != "" {
		return w
	}
	return "[" + key + "]"
}
