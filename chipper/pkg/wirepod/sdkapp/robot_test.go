package sdkapp

import (
	"path/filepath"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/botconn"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

func TestRobotCurrent(t *testing.T) {
	old := vars.BotInfoPath
	vars.BotInfoPath = filepath.Join(t.TempDir(), "botSdkInfo.json")
	defer func() { vars.BotInfoPath = old }()
	const esn = "00testab"
	record := func(ip, guid string) {
		t.Helper()
		if err := vars.RecordBot(esn, ip, guid); err != nil {
			t.Fatal(err)
		}
	}
	connect := func() *Robot {
		info, err := botconn.Lookup(esn)
		if err != nil {
			t.Fatal(err)
		}
		return &Robot{ESN: esn, GUID: info.GUID, Target: info.Target}
	}
	record("192.0.2.1", "first")
	r := connect()
	if !r.current() {
		t.Error("a fresh connection isn't current")
	}
	record("192.0.2.1", "second")
	if r.current() {
		t.Error("still current after pairing again")
	}
	r = connect()
	record("192.0.2.2", "")
	if r.current() {
		t.Error("still current after his address changed")
	}
	if !connect().current() {
		t.Error("the new connection isn't current")
	}
}
