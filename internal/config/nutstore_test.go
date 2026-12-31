package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNutstoreLoginSaveAndLogout(t *testing.T) {
	t.Setenv("ZLIB_DATA_DIR", t.TempDir())
	creds := NutstoreCredentials{Email: "test@example.com", Password: "fixture"}
	if err := SaveNutstore(creds); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(os.Getenv("ZLIB_DATA_DIR"), "nutstore.json")
	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Errorf("credential file permission: %v", info.Mode())
	}
	loaded, err := LoadNutstore()
	if err != nil || loaded != creds {
		t.Fatalf("loaded: %+v, %v", loaded, err)
	}
	removed, err := RemoveNutstore()
	if err != nil || !removed {
		t.Fatalf("logout: %t, %v", removed, err)
	}
	if _, err := LoadNutstore(); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected login instruction: %v", err)
	}
}
