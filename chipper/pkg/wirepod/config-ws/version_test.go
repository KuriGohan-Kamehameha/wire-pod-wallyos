package webserver

import "testing"

func TestUpdateAvailable(t *testing.T) {
	for _, c := range []struct {
		installed, latest string
		want              bool
	}{
		{"1.2.8", "1.2.9", true}, {"1.2.9", "1.2.8", false}, {"1.2.9", "1.2.9", false},
		{"1.2.9", "1.2.10", true}, {"1.9.9", "2.0.0", true}, {"1.2", "1.2.1", true}, {"dev", "1.2.9", true},
	} {
		if got := updateAvailable(c.installed, c.latest); got != c.want {
			t.Errorf("%s -> %s: %v", c.installed, c.latest, got)
		}
	}
}

func TestSameCommit(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"fe15442", "fe15442", true}, {"fe154421", "fe15442\n", true}, {"fe15442", "213093a", false}, {"", "213093a", false}} {
		if got := sameCommit(c.a, c.b); got != c.want {
			t.Errorf("sameCommit(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
