package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain points HOME at a throwaway directory for the whole package, so no
// test can read or write the developer's real ~/.hevycli, and clears every
// HEVYCLI_* variable, so a key or setting exported in the developer's shell
// cannot override what a test configures. Tests that need one set it with
// t.Setenv.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "HEVYCLI_") && name != shellEnvGuard {
			_ = os.Unsetenv(name)
		}
	}
	home, err := os.MkdirTemp("", "hevycli-config-test-home-")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("HOME", home)
	_ = os.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assert.Equal(t, "https://api.hevyapp.com/v1", cfg.API.BaseURL)
	assert.Equal(t, "", cfg.API.Key)
	assert.Equal(t, "table", cfg.Display.OutputFormat)
	assert.Equal(t, "metric", cfg.Display.Units)
	assert.True(t, cfg.Display.Color)
	assert.Equal(t, "2006-01-02", cfg.Display.DateFormat)
	assert.Equal(t, "15:04", cfg.Display.TimeFormat)
}

func TestSaveAndLoad(t *testing.T) {
	// Create temp directory for test config
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	// Create config to save
	cfg := DefaultConfig()
	cfg.API.Key = "test-api-key-12345"
	cfg.Display.Units = "imperial"
	cfg.Display.OutputFormat = "json"

	// Save config
	err := SaveTo(cfg, cfgFile)
	require.NoError(t, err)

	// Verify file exists
	_, err = os.Stat(cfgFile)
	require.NoError(t, err)

	// Load config
	loaded, err := LoadFrom(cfgFile)
	require.NoError(t, err)

	// Verify loaded values
	assert.Equal(t, "test-api-key-12345", loaded.API.Key)
	assert.Equal(t, "imperial", loaded.Display.Units)
	assert.Equal(t, "json", loaded.Display.OutputFormat)
	assert.Equal(t, "https://api.hevyapp.com/v1", loaded.API.BaseURL)
}

// HEV-86: the file holds the API key, so a save leaves it readable by its
// owner only, even when the file was there before with a looser mode.
func TestSaveToRestrictsExistingFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no owner, group and other permission bits")
	}
	cfg := DefaultConfig()
	cfg.API.Key = "test-key"

	for _, link := range []bool{false, true} {
		t.Run(fmt.Sprintf("symlink=%t", link), func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "config.yaml")
			// Longer than what is saved, so a leftover tail would show.
			old := "# " + strings.Repeat("old ", 500) + "\n"
			require.NoError(t, os.WriteFile(file, []byte(old), 0o600))
			require.NoError(t, os.Chmod(file, 0o644)) // whatever the umask
			path := file
			if link {
				path = filepath.Join(t.TempDir(), "link.yaml")
				require.NoError(t, os.Symlink(file, path))
			}

			require.NoError(t, SaveTo(cfg, path))

			info, err := os.Stat(file)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
			data, err := os.ReadFile(file)
			require.NoError(t, err)
			assert.Contains(t, string(data), "key: test-key")
			assert.NotContains(t, string(data), "old")
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid config",
			config:      DefaultConfig(),
			expectError: false,
		},
		{
			name: "invalid output format",
			config: &Config{
				Display: DisplayConfig{
					OutputFormat: "xml",
					Units:        "metric",
				},
			},
			expectError: true,
			errorMsg:    "invalid output format",
		},
		{
			name: "invalid units",
			config: &Config{
				Display: DisplayConfig{
					OutputFormat: "table",
					Units:        "stones",
				},
			},
			expectError: true,
			errorMsg:    "invalid units",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetAPIKey(t *testing.T) {
	// Test config key
	cfg := DefaultConfig()
	cfg.API.Key = "config-key"
	assert.Equal(t, "config-key", cfg.GetAPIKey())

	// Test env var takes precedence
	t.Setenv("HEVYCLI_API_KEY", "env-key")

	assert.Equal(t, "env-key", cfg.GetAPIKey())
}

func TestConfigDir(t *testing.T) {
	dir, err := ConfigDir()
	require.NoError(t, err)
	assert.Contains(t, dir, ".hevycli")
}

func TestConfigPath(t *testing.T) {
	path, err := ConfigPath()
	require.NoError(t, err)
	assert.Contains(t, path, ".hevycli")
	assert.Contains(t, path, "config.yaml")
}

// unsetHome makes os.UserHomeDir fail and moves the test into an empty
// working directory, so a relative ".hevycli" would land there.
func unsetHome(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "") // os.UserHomeDir on Windows
	t.Setenv("home", "")        // os.UserHomeDir on Plan 9
	cwd := t.TempDir()
	t.Chdir(cwd)
	return cwd
}

// HEV-10: with no home directory, the config location is an error, never a
// path relative to the current directory.
func TestConfigDirErrorsWhenHomeUnset(t *testing.T) {
	unsetHome(t)

	dir, err := ConfigDir()
	require.Error(t, err)
	assert.Empty(t, dir)

	path, err := ConfigPath()
	require.Error(t, err)
	assert.Empty(t, path)
}

// HEV-10: EnsureConfigDir and Save report the error and create nothing in the
// current directory.
func TestEnsureConfigDirAndSaveErrorWhenHomeUnset(t *testing.T) {
	cwd := unsetHome(t)

	require.Error(t, EnsureConfigDir())
	require.Error(t, Save(DefaultConfig()))

	_, err := os.Stat(filepath.Join(cwd, ".hevycli"))
	assert.True(t, os.IsNotExist(err), "no .hevycli may be created in the current directory")
}

// HEV-10: Load never reads a config file relative to the current directory.
// Without a home directory it uses defaults and environment variables only, so
// HEVYCLI_API_KEY keeps working in contexts with no HOME.
func TestLoadIgnoresRelativeConfigWhenHomeUnset(t *testing.T) {
	cwd := unsetHome(t)
	t.Setenv("HEVYCLI_API_KEY", "")
	require.NoError(t, os.MkdirAll(filepath.Join(cwd, ".hevycli"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(cwd, ".hevycli", "config.yaml"),
		[]byte("api:\n  key: relative-key\n"), 0600))

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Empty(t, cfg.API.Key, "config must not be read from ./.hevycli")

	t.Setenv("HEVYCLI_API_KEY", "env-key")
	cfg, err = Load("")
	require.NoError(t, err)
	assert.Equal(t, "env-key", cfg.API.Key)
}

func TestEnsureConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	err := EnsureConfigDir()
	require.NoError(t, err)

	want := filepath.Join(home, ".hevycli")
	got, err := ConfigDir()
	require.NoError(t, err)
	assert.Equal(t, want, got)
	info, err := os.Stat(want)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	assert.Equal(t, os.FileMode(0700), info.Mode().Perm())
}

// HEV-7: no test in this package may read or write the developer's real
// ~/.hevycli. Every test must see a home directory under the temp dir.
func TestTestsUseTemporaryHome(t *testing.T) {
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	require.NoError(t, err)
	cfgDir, err := ConfigDir()
	require.NoError(t, err)
	dir, err := filepath.EvalSymlinks(filepath.Dir(cfgDir))
	require.NoError(t, err, "home directory used by ConfigDir must exist")

	assert.True(t, strings.HasPrefix(dir, tmp+string(filepath.Separator)),
		"ConfigDir() = %q must be under the temp dir %q, not the real home", cfgDir, tmp)
}

// shellEnvGuard marks the child run of TestSuitePassesWithHevycliEnvSet, so it
// does not start another one.
const shellEnvGuard = "HEVYCLI_CONFIG_TEST_CHILD"

// HEV-24: a developer with HEVYCLI_* variables exported (the normal setup) must
// still get a green suite. Re-run this package's tests with every variable the
// config reads set to a value that contradicts what the tests expect.
func TestSuitePassesWithHevycliEnvSet(t *testing.T) {
	if os.Getenv(shellEnvGuard) != "" {
		t.Skip("child run")
	}

	cmd := exec.Command(os.Args[0], "-test.run=.", "-test.count=1")
	cmd.Env = append(os.Environ(),
		shellEnvGuard+"=1",
		"HEVYCLI_API_KEY=shell-key",
		"HEVYCLI_API_BASE_URL=https://shell.example.invalid",
		"HEVYCLI_OUTPUT_FORMAT=plain",
		"HEVYCLI_DISPLAY_OUTPUT_FORMAT=plain",
		"HEVYCLI_UNITS=metric",
		"HEVYCLI_DISPLAY_UNITS=metric",
		"HEVYCLI_COLOR=false",
		"HEVYCLI_DISPLAY_COLOR=false",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "config tests fail with HEVYCLI_* set in the environment:\n%s", out)
}
