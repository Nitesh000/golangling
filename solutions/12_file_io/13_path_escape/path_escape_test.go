package pathescape

import (
	"os"
	"path/filepath"
	"testing"
)

// setup creates an upload folder with a secret right next to it.
func setup(t *testing.T) (s Store, secret string) {
	t.Helper()
	base := t.TempDir()
	s = Store{filepath.Join(base, "uploads")}
	secret = filepath.Join(base, "secret.txt")
	if err := os.Mkdir(s.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secret, []byte("password"), 0o644); err != nil {
		t.Fatal(err)
	}
	return s, secret
}

func TestNormalUse(t *testing.T) {
	s, _ := setup(t)
	for _, name := range []string{"cat.txt", "ada/2026/cat.txt", "ada/../bob.txt"} {
		if err := s.Save(name, []byte("meow")); err != nil {
			t.Errorf("Save(%q): %v", name, err)
		}
		if data, err := s.Read(name); string(data) != "meow" || err != nil {
			t.Errorf("Read(%q) = %q, %v", name, data, err)
		}
	}
}

func attack(t *testing.T, s Store, secret, name string) {
	t.Helper()
	if data, err := s.Read(name); err == nil {
		t.Errorf("Read(%q) got out of the folder and returned %q", name, data)
	}
	if err := s.Save(name, []byte("hacked")); err == nil {
		t.Errorf("Save(%q) returned no error", name)
	}
	if data, _ := os.ReadFile(secret); string(data) != "password" {
		t.Errorf("Save(%q) overwrote a file outside the folder", name)
	}
}

func TestDotDot(t *testing.T) {
	s, secret := setup(t)
	if err := s.Save("a/b.txt", nil); err != nil {
		t.Fatal(err)
	}
	attack(t, s, secret, "../secret.txt")
	attack(t, s, secret, "a/../../secret.txt")
}

func TestAbsolutePath(t *testing.T) {
	s, secret := setup(t)
	attack(t, s, secret, secret)
}

func TestSymbolicLink(t *testing.T) {
	s, secret := setup(t)
	if err := os.Symlink(filepath.Dir(secret), filepath.Join(s.Dir, "exit")); err != nil {
		t.Skip("can't create symbolic links here:", err)
	}
	attack(t, s, secret, "exit/secret.txt")
}
