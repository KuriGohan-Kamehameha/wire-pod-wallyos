package wirepod_ttr

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// the date and snake score phrases are only for robots that can show them
func TestIntentsFor(t *testing.T) {
	b, err := os.ReadFile("../../../intent-data/en-US.json")
	if err != nil {
		t.Fatal(err)
	}
	var all []vars.JsonIntent
	if err := json.Unmarshal(b, &all); err != nil {
		t.Fatal(err)
	}
	old := RobotHas
	defer func() { RobotHas = old }()
	RobotHas = func(esn, f string) bool { return esn == "new" && (f == "show_date" || f == "snake_best") }
	if n, o := len(intentsFor("new", all)), len(intentsFor("old", all)); n != len(all) || o != len(all)-2 {
		t.Fatalf("new robot %d, old robot %d of %d", n, o, len(all))
	}
	// no other intent may already own one of the phrases
	owner := map[string]string{}
	for _, i := range all {
		for _, k := range i.Keyphrases {
			k = strings.ToLower(k)
			if o, ok := owner[k]; ok && o != i.Name && (intentFeature[i.Name] != "" || intentFeature[o] != "") {
				t.Errorf("%q belongs to %s and %s", k, o, i.Name)
			}
			owner[k] = i.Name
		}
	}
}
