package appconfig

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestResolveHomeDirectoryUsesCurrentPrecedence(t *testing.T) {
	tests := []struct {
		name        string
		environment map[string]string
		fallback    string
		want        string
	}{
		{
			name:        "USERPROFILE wins on every platform",
			environment: map[string]string{"USERPROFILE": "/profile", "HOME": "/home"},
			fallback:    "/fallback",
			want:        "/profile",
		},
		{
			name:        "HOME is second",
			environment: map[string]string{"HOME": "/home"},
			fallback:    "/fallback",
			want:        "/home",
		},
		{
			name:     "user home fallback",
			fallback: "/fallback",
			want:     "/fallback",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveHomeDirectory(func(key string) string { return test.environment[key] }, func() (string, error) { return test.fallback, nil })
			if err != nil {
				t.Fatalf("resolveHomeDirectory() returned an error: %v", err)
			}
			if got != test.want {
				t.Fatalf("resolveHomeDirectory() = %q, want %q", got, test.want)
			}
		})
	}

	if _, err := resolveHomeDirectory(func(string) string { return "" }, func() (string, error) { return "", errors.New("unavailable") }); err == nil {
		t.Fatal("resolveHomeDirectory() returned nil error for an unavailable fallback")
	}

	store, err := New(Dependencies{
		Environment: func(key string) string {
			if key == "USERPROFILE" {
				return "/profile"
			}
			return ""
		},
		UserHomeDir: func() (string, error) { return "/fallback", nil },
	})
	if err != nil {
		t.Fatalf("New() returned an error: %v", err)
	}
	if got, want := store.configPath(), filepath.Join("/profile", ".hackycy", "cli", "config.json"); got != want {
		t.Fatalf("configPath() = %q, want %q", got, want)
	}
}

func TestConfigKeyDirectory(t *testing.T) {
	home, data := t.TempDir(), t.TempDir()
	for _, tc := range []struct{ platform, xdg, local, root string }{
		{"linux", "", data, filepath.Join(home, ".local", "share")},
		{"linux", "relative", "", filepath.Join(home, ".local", "share")},
		{"linux", data, "", data},
		{"darwin", data, data, filepath.Join(home, "Library", "Application Support")},
		{"windows", data, "", filepath.Join(home, "AppData", "Local")},
		{"windows", "", data, data},
	} {
		env := map[string]string{"XDG_DATA_HOME": tc.xdg, "LOCALAPPDATA": tc.local}
		got := configKeyDirectory(home, tc.platform, func(key string) string { return env[key] })
		if want := filepath.Join(tc.root, "hackycy", "cli"); got != want {
			t.Errorf("%s key directory = %q, want %q", tc.platform, got, want)
		}
	}
}
