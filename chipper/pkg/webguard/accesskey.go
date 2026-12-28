package webguard

// Access key: an optional secret for API clients such as Home Assistant. wire-pod makes it.
//
// - /api-ha/ always needs it (Authorization: Bearer <key>).
// - Only a hash of the key is saved. The key is shown once, when it is made.
//
// Page password: the owner's own password that locks the settings page and the robot API.
//
// - Browsers sign in once and get a cookie; scripts send the access key as a Bearer header. Endpoints the
//   robots call themselves stay open.
// - It has nothing to do with the access key: either one can be changed or removed without touching the other.
// - Before 1.4.3 the access key itself locked the page. Such a lock keeps working until a password is set.
// - Lost: it can be turned off from the device wire-pod runs on (onThisDevice).

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
	"github.com/wlynxg/anet"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "wirepod_session"

// paths the robots call themselves; they never need the key
var robotPaths = map[string]bool{
	"/api-sdk/wally_report": true,
	"/api-sdk/wally_event":  true,
	"/api/is_api_v3":        true,
}

var robotPrefixes = []string{"/api-auth/"}

// ExemptRobotPath marks another path that robots call themselves (no key needed)
func ExemptRobotPath(p string) {
	robotPaths[p] = true
}

func keyHash(key string) string {
	s := sha256.Sum256([]byte(key))
	return hex.EncodeToString(s[:])
}

// InstanceID returns this wire-pod's id, made on first use
func InstanceID() string {
	if id := vars.Config().Access.ID; id != "" {
		return id
	}
	id := uuid.NewString()
	vars.UpdateConfig(func(c *vars.APIConfig) {
		if c.Access.ID == "" {
			c.Access.ID = id
		}
		id = c.Access.ID
	})
	vars.WriteConfigToDisk()
	return id
}

func sessionValue(a vars.AccessConfig) string {
	secret, of := a.Secret, a.KeyHash
	if a.PassHash != "" {
		secret, of = a.PassSecret, "page:"+a.PassHash
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(of))
	return hex.EncodeToString(m.Sum(nil))
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func keyMatches(a vars.AccessConfig, key string) bool {
	if a.KeyHash == "" || key == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(keyHash(key)), []byte(a.KeyHash)) == 1
}

// Authorized: the request carries the key (Bearer) or a valid browser sign-in
func Authorized(r *http.Request) bool {
	a := vars.Config().Access
	if b := bearer(r); b != "" {
		if a.KeyHash == "" {
			return false
		}
		if keyMatches(a, b) {
			return true
		}
		failDelay()
		return false
	}
	canSignIn := (a.PassHash != "" && a.PassSecret != "") || (a.PassHash == "" && a.KeyHash != "" && a.Secret != "")
	if c, err := r.Cookie(sessionCookie); err == nil && canSignIn {
		return subtle.ConstantTimeCompare([]byte(c.Value), []byte(sessionValue(a))) == 1
	}
	return false
}

// AccessKeySet: a key exists
func AccessKeySet() bool {
	return vars.Config().Access.KeyHash != ""
}

// locked: the page asks for its password (or, for a lock from before the password, for the access key)
func locked(a vars.AccessConfig) bool {
	return a.LockAll && (a.PassHash != "" || a.KeyHash != "")
}

func keyRequired(p string) bool {
	if p == "/api-ha" || strings.HasPrefix(p, "/api-ha/") {
		return true
	}
	a := vars.Config().Access
	if !locked(a) {
		return false
	}
	if robotPaths[p] {
		return false
	}
	for _, pre := range robotPrefixes {
		if strings.HasPrefix(p, pre) {
			return false
		}
	}
	return isGuardedPath(p) || p == "/delete_bot" || strings.HasPrefix(p, "/sdk-app")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func denyNoKey(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="wire-pod"`)
	msg := "access key needed"
	if locked(vars.Config().Access) {
		msg = "this wire-pod is locked: sign in on its page"
	} else if !AccessKeySet() {
		msg = "no access key yet: make one on wire-pod's settings page (Home Assistant section)"
	}
	writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msg})
}

// a wrong key costs a second; after 10 wrong tries in a minute, 10 seconds each
var (
	failMu     sync.Mutex
	failWindow time.Time
	failCount  int
)

func failDelay() {
	failMu.Lock()
	if time.Since(failWindow) > time.Minute {
		failWindow, failCount = time.Now(), 0
	}
	failCount++
	n := failCount
	failMu.Unlock()
	if n > 10 {
		time.Sleep(10 * time.Second)
		return
	}
	time.Sleep(time.Second)
}

func setSession(w http.ResponseWriter, a vars.AccessConfig) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sessionValue(a),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(365 * 24 * time.Hour),
	})
}

func newKey() (key string, err error) {
	b := make([]byte, 25)
	if _, err = rand.Read(b); err != nil {
		return "", err
	}
	return "wp_" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)), nil
}

func newSecret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type accessStatus struct {
	KeySet   bool   `json:"key_set"`
	KeyHint  string `json:"key_hint"`
	Created  string `json:"created"`
	LockAll  bool   `json:"lock_all"`
	SignedIn bool   `json:"signed_in"`
	PassSet  bool   `json:"pass_set"`
	OnDevice bool   `json:"on_device"` // asked from the device wire-pod runs on: the lock can go off without the password
}

const minPassword = 6

// onThisDevice: the request comes from the device wire-pod runs on, straight from a browser or a terminal there.
// What a proxy or tunnel on this device passes on also comes from here, but not from someone who sits at it.
func onThisDevice(r *http.Request) bool {
	for _, h := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-Ip", "Via", "Cf-Connecting-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	for _, h := range extraHosts {
		if stripPort(r.Host) == h {
			return false
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	host, _, _ = strings.Cut(host, "%") // an IPv6 address can carry its network card's name
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	addrs, err := anet.InterfaceAddrs() // works on Android too
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	return false
}

// AccessAPI: /api-auth/status, new_key, remove_key, set_password, unlock, forgot, sign_in, sign_out
func AccessAPI(w http.ResponseWriter, r *http.Request) {
	a := vars.Config().Access
	action := strings.TrimPrefix(r.URL.Path, "/api-auth/")
	if action == "status" {
		writeJSON(w, http.StatusOK, accessStatus{a.KeyHash != "", a.KeyHint, a.Created, locked(a), Authorized(r), a.PassHash != "", onThisDevice(r)})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST"})
		return
	}
	if !RequireJSON(w, r) {
		return
	}
	var body struct {
		Key      string `json:"key"`
		Password string `json:"password"`
	}
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
	// with the lock on, changing the key or the password needs a signed-in browser (or the key)
	mayChange := !locked(a) || Authorized(r)
	switch action {
	case "sign_in":
		if a.PassHash != "" {
			if bcrypt.CompareHashAndPassword([]byte(a.PassHash), []byte(body.Password)) != nil {
				failDelay()
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "that password doesn't match"})
				return
			}
		} else if !keyMatches(a, strings.TrimSpace(body.Key)) {
			failDelay()
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "that key doesn't match"})
			return
		}
		setSession(w, a)
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "sign_out":
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "new_key":
		if !mayChange {
			denyNoKey(w)
			return
		}
		key, err := newKey()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		vars.UpdateConfig(func(c *vars.APIConfig) {
			c.Access.KeyHash = keyHash(key)
			c.Access.KeyHint = key[len(key)-4:]
			c.Access.Created = time.Now().UTC().Format(time.RFC3339)
			c.Access.Secret = newSecret()
			a = c.Access
		})
		vars.WriteConfigToDisk()
		InstanceID()
		if locked(a) && a.PassHash == "" {
			setSession(w, a) // the key locks the page: this browser stays signed in
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key})
	case "remove_key":
		if !mayChange {
			denyNoKey(w)
			return
		}
		vars.UpdateConfig(func(c *vars.APIConfig) {
			c.Access.KeyHash, c.Access.KeyHint, c.Access.Created, c.Access.Secret = "", "", "", ""
			if c.Access.PassHash == "" {
				c.Access.LockAll = false
			}
		})
		vars.WriteConfigToDisk()
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "set_password":
		if !mayChange {
			denyNoKey(w)
			return
		}
		if utf8.RuneCountInString(body.Password) < minPassword {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "use at least 6 characters"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil { // bcrypt takes 72 bytes at most
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "that password is too long"})
			return
		}
		vars.UpdateConfig(func(c *vars.APIConfig) {
			c.Access.PassHash, c.Access.PassSecret, c.Access.LockAll = string(hash), newSecret(), true
			a = c.Access
		})
		vars.WriteConfigToDisk()
		setSession(w, a) // this browser stays signed in, the others sign in again
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case "unlock", "forgot":
		// the lock goes off; the access key stays, so Home Assistant keeps working
		if action == "unlock" && !mayChange {
			denyNoKey(w)
			return
		}
		if action == "forgot" && !onThisDevice(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "this only works on the device wire-pod runs on"})
			return
		}
		vars.UpdateConfig(func(c *vars.APIConfig) {
			c.Access.PassHash, c.Access.PassSecret, c.Access.LockAll = "", "", false
		})
		vars.WriteConfigToDisk()
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	}
}
