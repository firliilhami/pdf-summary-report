package sheets

import "testing"

func TestMonthTab(t *testing.T) {
	cases := map[string]string{
		"2026-07-05": "2026-07",
		"2026-01-01": "2026-01",
		"2026-12":    "2026-12",
		"not-a-date": "unknown",
		"":           "unknown",
	}
	for in, want := range cases {
		if got := monthTab(in); got != want {
			t.Errorf("monthTab(%q) = %q, want %q", in, got, want)
		}
	}
}
