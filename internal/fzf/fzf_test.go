package fzf

import "testing"

func TestSelectionUsesIndexNotLabel(t *testing.T) {
	items := []Item{{"same", "a"}, {"same", "b\t c\n"}}
	got, err := parseSelection("ctrl-t\x001\x00", items)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "ctrl-t" || got.Value != items[1].Value {
		t.Fatalf("got %+v", got)
	}
	for _, bad := range []string{"", "\x00-1\x00", "\x002\x00", "\x00x\x00"} {
		if _, err := parseSelection(bad, items); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
