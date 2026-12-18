package api

import (
	"testing"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
)

func TestDecode(t *testing.T) {
	entries, err := decode([]adapter.File{{Path: "SKILL.md", Text: "---\nname: notes\n---\n"}, {Path: "logo.png", Data: "iVBORw0K"}})
	if err != nil || string(entries[0].Data) != "---\nname: notes\n---\n" || len(entries[1].Data) != 6 {
		t.Fatalf("decode = %+v, %v", entries, err)
	}
	for name, file := range map[string]adapter.File{
		"both":    {Path: "a.md", Text: "a", Data: "YQ=="},
		"invalid": {Path: "a.png", Data: "not base64"},
	} {
		if _, err := decode([]adapter.File{file}); err == nil {
			t.Errorf("%s: decode accepted %+v", name, file)
		}
	}
}
