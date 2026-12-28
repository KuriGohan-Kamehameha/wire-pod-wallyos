package webguard

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

func setAccess(a vars.AccessConfig) {
	vars.UpdateConfig(func(c *vars.APIConfig) { c.Access = a })
}

func TestKeyRequired(t *testing.T) {
	setAccess(vars.AccessConfig{})
	for p, want := range map[string]bool{"/api-ha/info": true, "/api-sdk/say_text": false, "/api/get_config": false, "/": false} {
		if keyRequired(p) != want {
			t.Fatalf("no key, %s: want %v", p, want)
		}
	}
	setAccess(vars.AccessConfig{KeyHash: keyHash("wp_x"), LockAll: true, Secret: "s"})
	for p, want := range map[string]bool{
		"/api-ha/info": true, "/api-sdk/say_text": true, "/api/get_config": true, "/cam-stream": true, "/delete_bot": true,
		"/api-sdk/wally_report": false, "/api-sdk/wally_event": false,
		"/api-auth/status": false, "/": false, "/index.html": false, "/js/app.js": false, "/session-certs/x": false,
	} {
		if keyRequired(p) != want {
			t.Fatalf("locked, %s: want %v", p, want)
		}
	}
	setAccess(vars.AccessConfig{})
}

func TestAuthorized(t *testing.T) {
	a := vars.AccessConfig{KeyHash: keyHash("wp_right"), Secret: "secret"}
	setAccess(a)
	defer setAccess(vars.AccessConfig{})
	r := httptest.NewRequest("GET", "/api-ha/info", nil)
	r.Header.Set("Authorization", "Bearer wp_right")
	if !Authorized(r) {
		t.Fatal("right key refused")
	}
	r = httptest.NewRequest("GET", "/api-sdk/x", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: sessionValue(a)})
	if !Authorized(r) {
		t.Fatal("signed-in browser refused")
	}
	r = httptest.NewRequest("GET", "/api-sdk/x", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "forged"})
	if Authorized(r) {
		t.Fatal("forged cookie accepted")
	}
	setAccess(vars.AccessConfig{})
	r = httptest.NewRequest("GET", "/api-ha/info", nil)
	if Authorized(r) {
		t.Fatal("authorized without a key set")
	}
}

func TestNewKey(t *testing.T) {
	k1, _ := newKey()
	k2, _ := newKey()
	if k1 == k2 || len(k1) < 40 || k1[:3] != "wp_" {
		t.Fatalf("bad keys %q %q", k1, k2)
	}
}

func authRequest(action, body, remote string, headers map[string]string) *http.Request {
	r := httptest.NewRequest("POST", "http://localhost:8080/api-auth/"+action, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = remote
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

func auth(t *testing.T, action, body, remote string, headers map[string]string, want int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	Guard(http.HandlerFunc(AccessAPI)).ServeHTTP(w, authRequest(action, body, remote, headers))
	if w.Code != want {
		t.Fatalf("%s %s from %s: code %d, want %d (%s)", action, body, remote, w.Code, want, w.Body)
	}
	return w
}

func cookieOf(w *httptest.ResponseRecorder) map[string]string {
	for _, c := range w.Result().Cookies() {
		return map[string]string{"Cookie": c.Name + "=" + c.Value}
	}
	return nil
}

func opens(headers map[string]string, path string) bool {
	r := authRequest("x", "", "192.0.2.7:1", headers)
	r.URL.Path = path
	return !keyRequired(path) || Authorized(r)
}

const lan, here = "192.0.2.7:5000", "127.0.0.1:5000"

func tempConfig(t *testing.T) {
	old := vars.ApiConfigPath
	vars.ApiConfigPath = filepath.Join(t.TempDir(), "apiConfig.json")
	t.Cleanup(func() { vars.ApiConfigPath = old; setAccess(vars.AccessConfig{}) })
}

func TestPagePassword(t *testing.T) {
	tempConfig(t)
	ha := map[string]string{"Authorization": "Bearer wp_x"}
	setAccess(vars.AccessConfig{ID: "id", KeyHash: keyHash("wp_x"), Secret: "s"})
	auth(t, "set_password", `{"password":"short"}`, lan, nil, 400)
	auth(t, "set_password", `{"password":"`+strings.Repeat("a", 73)+`"}`, lan, nil, 400)
	owner := cookieOf(auth(t, "set_password", `{"password":"grüner Käse"}`, lan, nil, 200))
	if !opens(owner, "/api/get_config") || opens(nil, "/api/get_config") {
		t.Fatal("the password doesn't lock the page")
	}
	if !opens(ha, "/api-ha/info") || opens(nil, "/api-ha/info") || !opens(nil, "/api-sdk/wally_report") {
		t.Fatal("Home Assistant or the robots are cut off")
	}
	auth(t, "set_password", `{"password":"attacker"}`, lan, nil, 401)
	auth(t, "unlock", `{}`, lan, nil, 401)
	auth(t, "new_key", `{}`, lan, nil, 401)
	auth(t, "sign_in", `{"password":"wrong one"}`, lan, nil, 401)
	auth(t, "sign_in", `{"key":"wp_x"}`, lan, nil, 401)
	other := cookieOf(auth(t, "sign_in", `{"password":"grüner Käse"}`, lan, nil, 200))
	// the key and the password don't touch each other
	auth(t, "new_key", `{}`, lan, owner, 200)
	if !opens(owner, "/api/get_config") || !opens(other, "/api/get_config") || opens(ha, "/api-ha/info") {
		t.Fatal("replacing the key signed a browser out or kept the old key")
	}
	auth(t, "remove_key", `{}`, lan, owner, 200)
	if opens(nil, "/api/get_config") || !opens(owner, "/api/get_config") {
		t.Fatal("deleting the key changed the lock")
	}
	// a new password signs the other browsers out
	owner = cookieOf(auth(t, "set_password", `{"password":"second password"}`, lan, owner, 200))
	if opens(other, "/api/get_config") || !opens(owner, "/api/get_config") {
		t.Fatal("changing the password")
	}
	auth(t, "unlock", `{}`, lan, owner, 200)
	if a := vars.Config().Access; !opens(nil, "/api/get_config") || a.PassHash != "" || a.LockAll {
		t.Fatal("still locked")
	}
}

func TestOldLock(t *testing.T) {
	tempConfig(t)
	old := vars.AccessConfig{ID: "id", KeyHash: keyHash("wp_x"), LockAll: true, Secret: "s"}
	setAccess(old)
	if opens(nil, "/api/get_config") {
		t.Fatal("an old lock went off")
	}
	in := cookieOf(auth(t, "sign_in", `{"key":"wp_x"}`, lan, nil, 200))
	if !opens(in, "/api/get_config") {
		t.Fatal("the key doesn't open an old lock")
	}
	in = cookieOf(auth(t, "new_key", `{}`, lan, in, 200))
	if !opens(in, "/api/get_config") {
		t.Fatal("replacing the key locked the owner out")
	}
	auth(t, "set_password", `{"password":"my own one"}`, lan, in, 200)
	auth(t, "sign_in", `{"password":"my own one"}`, lan, nil, 200)
	setAccess(old)
	in = cookieOf(auth(t, "sign_in", `{"key":"wp_x"}`, lan, nil, 200))
	auth(t, "remove_key", `{}`, lan, in, 200)
	if !opens(nil, "/api/get_config") {
		t.Fatal("deleting the key left an old lock nobody can open")
	}
}

func TestForgot(t *testing.T) {
	tempConfig(t)
	for _, a := range []vars.AccessConfig{
		{KeyHash: keyHash("wp_x"), LockAll: true, Secret: "s"},
		{KeyHash: keyHash("wp_x"), LockAll: true, Secret: "s", PassHash: "x", PassSecret: "p"},
	} {
		for _, c := range []struct {
			remote  string
			headers map[string]string
			code    int
		}{
			{here, nil, 200},
			{"[::1]:5000", nil, 200},
			{here, map[string]string{"Origin": "http://localhost:8080"}, 200},
			{lan, nil, 403},
			{here, map[string]string{"X-Forwarded-For": "192.0.2.7"}, 403},
			{here, map[string]string{"Cf-Connecting-Ip": "192.0.2.7"}, 403},
			{here, map[string]string{"Origin": "http://example.com"}, 403},
		} {
			setAccess(a)
			auth(t, "forgot", `{}`, c.remote, c.headers, c.code)
			if now := vars.Config().Access; now.LockAll != (c.code != 200) || now.KeyHash != a.KeyHash {
				t.Fatalf("%s %v: locked %v, key kept %v", c.remote, c.headers, now.LockAll, now.KeyHash == a.KeyHash)
			}
		}
	}
}
