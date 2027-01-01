package proto

import "testing"

func TestSudokuPaddingAcrossCoreVersions(t *testing.T) {
	for _, tc := range []struct {
		fields   string
		min, max int
		rate     float64
	}{
		{"padding-min: 2\npadding-max: 7", 2, 7, .07},
		{"padding-min: 50", 50, 50, .5},
		{"padding-max: 5", 5, 5, .05},
		{"", 10, 30, .3},
		{"padding-rate: 0.075", 0, 8, .075},
		{"padding-rate: 0", 0, 0, 0},
		{"padding-rate: 1", 0, 100, 1},
	} {
		tpl := mustParse(t, "type: sudoku\nkey: shared\n"+tc.fields)
		l, err := Listener(tpl, "v1", "", "7443", slots, Cert{}, Options{})
		if err != nil || l["padding-rate"] != tc.rate || l["padding-max"] != nil || l["padding-min"] != nil || l["users"] != nil {
			t.Fatalf("%s listener = %v, err %v", tc.fields, l, err)
		}
		c, err := ClientConfig(tpl, ClientInput{Slot: slots[0]})
		m := c.Mihomo
		if err != nil || m["padding-rate"] != tc.rate || m["padding-min"] != tc.min || m["padding-max"] != tc.max || m["key"] != "shared" {
			t.Fatalf("%s client = %v, err %v", tc.fields, m, err)
		}
	}
	for _, bad := range []string{"padding-rate: 1.1", "padding-rate: .nan", "padding-rate: true",
		"padding-min: -1", "padding-max: 101", "padding-min: 5\npadding-max: 4", "padding-rate: 0.1\npadding-min: 2"} {
		if Validate(mustParse(t, "type: sudoku\nkey: shared\n"+bad), Options{}) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
