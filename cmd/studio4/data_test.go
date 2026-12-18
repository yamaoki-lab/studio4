package main

import (
	"path/filepath"
	"testing"
)

func TestDefaultDataDir(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	local := filepath.Join(home, "local")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", local)
	for _, tc := range []struct {
		name, goos, xdg, want string
	}{
		{"macOS", "darwin", xdg, filepath.Join(home, "Library", "Application Support", "studio4-experimental")},
		{"Linux XDG", "linux", xdg, filepath.Join(xdg, "studio4-experimental")},
		{"Linux fallback", "linux", "", filepath.Join(home, ".local", "share", "studio4-experimental")},
		{"Windows", "windows", xdg, filepath.Join(local, "studio4-experimental")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", tc.xdg)
			got, err := defaultDataDir(tc.goos)
			if err != nil || got != tc.want {
				t.Fatalf("データディレクトリが %q, %v でした. 期待値は %q です", got, err, tc.want)
			}
		})
	}
	t.Setenv("LOCALAPPDATA", "")
	if _, err := defaultDataDir("windows"); err == nil {
		t.Fatal("LOCALAPPDATA がない場合はエラーが発生するはずです")
	}
}
