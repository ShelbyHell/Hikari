package presets

import (
	"testing"

	"mikan/internal/proto"
)

func TestPresetNeeds(t *testing.T) {
	for _, p := range All {
		if p.ID == Custom {
			continue
		}
		config, err := NewConfig(p.ID, "")
		if err != nil {
			t.Fatal(err)
		}
		template, err := proto.Parse(config)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := p.Needs(), proto.NeedsOf(template); got != want {
			t.Errorf("%s catalog needs %+v, template needs %+v", p.ID, got, want)
		}
	}
}
