package vars

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomicKeepsLinks(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	if err := os.Mkdir(data, 0755); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{
		"absolute.json": filepath.Join(data, "absolute.json"),
		"relative.json": filepath.Join("data", "relative.json"),
	} {
		link := filepath.Join(dir, name)
		if err := os.Symlink(target, link); err != nil {
			t.Skip("no links here: ", err)
		}
		// the first write makes the file the link points to, the second replaces it
		for _, want := range []string{"one", "two"} {
			if err := WriteFileAtomic(link, []byte(want), 0600); err != nil {
				t.Fatal(err)
			}
			if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("%s is no longer a link", name)
			}
			if got, _ := os.ReadFile(filepath.Join(data, name)); string(got) != want {
				t.Fatalf("%s: got %q, want %q", name, got, want)
			}
		}
	}
}
