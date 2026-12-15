package locale

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/message/catalog"
)

var Default = language.MustParse("en-US")

type Catalog struct {
	tags     []language.Tag
	printers []*message.Printer
	matcher  language.Matcher
}

func Load(sources ...fs.FS) (*Catalog, error) {
	builder := catalog.NewBuilder(catalog.Fallback(Default))
	tags := []language.Tag{Default}
	for _, source := range sources {
		if source == nil {
			continue
		}
		err := fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || path.Ext(name) != ".json" {
				return err
			}
			tag, err := language.Parse(strings.TrimSuffix(path.Base(name), ".json"))
			if err != nil {
				return fmt.Errorf("locale %s: %w", name, err)
			}
			data, err := fs.ReadFile(source, name)
			if err != nil {
				return err
			}
			var entries map[string]string
			if err := json.Unmarshal(data, &entries); err != nil {
				return fmt.Errorf("locale %s: %w", name, err)
			}
			for key, value := range entries {
				if err := builder.SetString(tag, key, value); err != nil {
					return fmt.Errorf("locale %s: %w", name, err)
				}
			}
			if !slices.Contains(tags, tag) {
				tags = append(tags, tag)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	printers := make([]*message.Printer, len(tags))
	for i, tag := range tags {
		printers[i] = message.NewPrinter(tag, message.Catalog(builder))
	}
	return &Catalog{tags: tags, printers: printers, matcher: language.NewMatcher(tags)}, nil
}

func (c *Catalog) Negotiate(accept string) (language.Tag, *message.Printer) {
	desired, _, _ := language.ParseAcceptLanguage(accept)
	_, index, _ := c.matcher.Match(desired...)
	return c.tags[index], c.printers[index]
}
