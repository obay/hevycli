package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Config holds all configuration values
type Config struct {
	API     APIConfig     `mapstructure:"api" yaml:"api"`
	Display DisplayConfig `mapstructure:"display" yaml:"display"`

	// ExposedFile is the config file Load read, when it holds an API key and
	// its mode lets group or others read it; otherwise it is empty. It is
	// never saved.
	ExposedFile string `mapstructure:"-" yaml:"-"`

	// UnknownSettings names what the config file holds besides hevycli's own
	// settings, sorted, such as "services" or "display.theme". SaveTo would
	// lose them. It is never saved.
	UnknownSettings []string `mapstructure:"-" yaml:"-"`

	// MultipleDocuments reports whether the config file has more than one YAML
	// document. Only the first is read, so SaveTo would lose the others. It is
	// never saved.
	MultipleDocuments bool `mapstructure:"-" yaml:"-"`

	// outputFormatSource is where Load found Display.OutputFormat: the name
	// of an environment variable, or the path of the config file.
	outputFormatSource string

	// file is the path of the config file, whether or not it exists.
	file string
}

// APIConfig holds API-related configuration
type APIConfig struct {
	Key     string `mapstructure:"key" yaml:"key,omitempty"`
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
}

// DisplayConfig holds display-related configuration
type DisplayConfig struct {
	OutputFormat string `mapstructure:"output_format" yaml:"output_format"`
	Color        bool   `mapstructure:"color" yaml:"color"`
	Units        string `mapstructure:"units" yaml:"units"`
	DateFormat   string `mapstructure:"date_format" yaml:"date_format"`
	TimeFormat   string `mapstructure:"time_format" yaml:"time_format"`
}

// DefaultConfig returns configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		API: APIConfig{
			BaseURL: "https://api.hevyapp.com/v1",
		},
		Display: DisplayConfig{
			OutputFormat: "table",
			Color:        true,
			Units:        "metric",
			DateFormat:   "2006-01-02",
			TimeFormat:   "15:04",
		},
	}
}

// ConfigDir returns the configuration directory path, ~/.hevycli. It returns
// an error when the home directory cannot be determined (for example HOME is
// unset), rather than a path relative to the current directory.
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate the config directory: %w", err)
	}
	return filepath.Join(home, ".hevycli"), nil
}

// ConfigPath returns the full path to config file
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// EnsureConfigDir creates config directory if it doesn't exist
func EnsureConfigDir() error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	return nil
}

// Load returns the settings that commands use: the config file with the
// HEVYCLI_* environment variables applied over it. Never save them: use
// LoadFile to change a config file.
func Load(cfgFile string) (*Config, error) {
	return load(cfgFile, true)
}

// LoadFile returns the settings in the config file alone, with the defaults
// for what it leaves out. Commands that save settings start from these, so
// that no environment variable, such as the API key, ends up in the file.
func LoadFile(cfgFile string) (*Config, error) {
	return load(cfgFile, false)
}

func load(cfgFile string, useEnv bool) (*Config, error) {
	v := viper.New()

	// The default file is exactly ConfigPath, the one Save writes. Without a
	// home directory, or a file there, only defaults and environment variables
	// apply.
	readFile := true
	if cfgFile == "" {
		path, err := ConfigPath()
		cfgFile, readFile = path, err == nil && isFile(path)
	}
	v.SetConfigFile(cfgFile)
	v.SetConfigType("yaml") // whatever its extension: SaveTo writes YAML

	// Set defaults
	v.SetDefault("api.base_url", "https://api.hevyapp.com/v1")
	v.SetDefault("display.output_format", "table")
	v.SetDefault("display.color", true)
	v.SetDefault("display.units", "metric")
	v.SetDefault("display.date_format", "2006-01-02")
	v.SetDefault("display.time_format", "15:04")

	// Read config file (ignore if not found)
	exposedFile := ""
	var unknown []string
	multipleDocuments := false
	if readFile {
		data, err := readOnce(cfgFile)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		settings := append(v.AllKeys(), "api.key") // the only one without a default
		if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		if unknown, err = unknownSettings(data, settings); err != nil {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		multipleDocuments = hasMultipleDocuments(data)
		// Before the environment is bound, so this is the key in the file
		if v.GetString("api.key") != "" && readableByOthers(v.ConfigFileUsed()) {
			exposedFile = v.ConfigFileUsed()
		}
	}

	formatSource := cfgFile
	if useEnv {
		// Environment variable support
		v.SetEnvPrefix("HEVYCLI")
		v.AutomaticEnv()
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		// Bind specific environment variables
		_ = v.BindEnv("api.key", "HEVYCLI_API_KEY")
		_ = v.BindEnv("display.output_format", "HEVYCLI_OUTPUT_FORMAT")
		_ = v.BindEnv("display.units", "HEVYCLI_UNITS")
		_ = v.BindEnv("display.color", "HEVYCLI_COLOR")
		formatSource = outputFormatSource(cfgFile)
	}

	// Unmarshal into Config struct
	cfg := &Config{ExposedFile: exposedFile, UnknownSettings: unknown, MultipleDocuments: multipleDocuments, outputFormatSource: formatSource, file: cfgFile}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// An empty base_url in the file or environment means the default API
	if cfg.API.BaseURL == "" {
		cfg.API.BaseURL = DefaultConfig().API.BaseURL
	}

	// Likewise, an empty output_format means the default format
	if cfg.Display.OutputFormat == "" {
		cfg.Display.OutputFormat = DefaultConfig().Display.OutputFormat
	}

	// And a blank date or time format, which would print no date or time
	if strings.TrimSpace(cfg.Display.DateFormat) == "" {
		cfg.Display.DateFormat = DefaultConfig().Display.DateFormat
	}
	if strings.TrimSpace(cfg.Display.TimeFormat) == "" {
		cfg.Display.TimeFormat = DefaultConfig().Display.TimeFormat
	}

	return cfg, nil
}

// filesRead holds the content of each config file read so far, by path.
var filesRead sync.Map

// readOnce returns the content of the file at path, and reads it only the first
// time. A command loads its config more than once, but a pipe, such as
// --config <(op inject ...), gives its content only once and is empty after
// that. SaveTo makes the next call read the file again.
func readOnce(path string) ([]byte, error) {
	if data, ok := filesRead.Load(path); ok {
		return data.([]byte), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	filesRead.Store(path, data)
	return data, nil
}

// unknownSettings returns the sorted names of what the YAML in data holds that
// is not in settings. Like viper, it ignores case and reads "api.key: x" as
// key in the api section. An unknown section is named once, not per setting.
func unknownSettings(data []byte, settings []string) ([]string, error) {
	var root map[string]any
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, err
	}

	known := map[string]bool{}
	sections := map[string]bool{}
	for _, name := range settings {
		known[name] = true
		section, _, _ := strings.Cut(name, ".")
		sections[section] = true
	}

	var unknown []string
	for name, value := range root {
		lower := strings.ToLower(name)
		section, isSection := value.(map[string]any)
		switch {
		case known[lower], sections[lower] && value == nil:
		case sections[lower] && isSection:
			for key := range section {
				if !known[lower+"."+strings.ToLower(key)] {
					unknown = append(unknown, name+"."+key)
				}
			}
		default:
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return unknown, nil
}

// hasMultipleDocuments reports whether anything follows the first YAML document
// in data, even if it is empty or not valid YAML.
func hasMultipleDocuments(data []byte) bool {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return false
	}
	return !errors.Is(decoder.Decode(&document), io.EOF)
}

// outputFormatSource returns the environment variable that sets the output
// format, or else cfgFile. viper reads the variables in this order and ignores
// empty ones.
func outputFormatSource(cfgFile string) string {
	for _, name := range []string{"HEVYCLI_DISPLAY_OUTPUT_FORMAT", "HEVYCLI_OUTPUT_FORMAT"} {
		if os.Getenv(name) != "" {
			return name
		}
	}
	return cfgFile
}

// isFile reports whether path can be reached and is not a directory.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// readableByOthers reports whether the mode of the file at path lets group or
// others read it. Windows has no such mode bits, so there it is always false.
// It is also false for anything but a regular file: a pipe does not keep the
// key, and its mode is not the user's to change.
func readableByOthers(path string) bool {
	if runtime.GOOS == "windows" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o044 != 0
}

// LoadFrom loads configuration from a specific file path
func LoadFrom(cfgFile string) (*Config, error) {
	return Load(cfgFile)
}

// Save writes the configuration to the default config path
func Save(cfg *Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveTo(cfg, path)
}

// SaveTo writes the configuration to a specific file path. The file holds the
// API key, so only its owner can read it afterwards, whatever its mode before.
// Only a regular file is made private; a device or pipe keeps its mode.
func SaveTo(cfg *Config, path string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal config to YAML
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	filesRead.Delete(path)
	if err := writePrivate(path, data); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// CheckWritable returns an error if SaveTo could not write the file at path. It
// leaves nothing behind and does not change the file, so it can run before the
// user is asked for anything. SaveTo can still fail afterwards.
func CheckWritable(path string) error {
	// Without O_CREATE and O_TRUNC, opening the file does not change it.
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err == nil {
		return f.Close()
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	// SaveTo creates the target of a link to a missing file. Which directory
	// that is in is not worked out here: SaveTo reports it if it fails.
	if _, err := os.Lstat(path); err == nil {
		return nil
	}

	// SaveTo creates the file and any missing directories, so the closest
	// directory that exists has to accept a new entry. Only trying tells that
	// on every system: permission bits leave out ACLs and read-only disks.
	missing, dir := path, filepath.Dir(path)
	for dir != filepath.Dir(dir) {
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			break
		}
		missing, dir = dir, filepath.Dir(dir)
	}
	probe, err := os.MkdirTemp(dir, ".hevycli-check-")
	if err == nil {
		return os.Remove(probe)
	}
	// Name what SaveTo would create, not the probe.
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	return fmt.Errorf("failed to create %s: %w", missing, err)
}

// writePrivate replaces the content of the file at path and leaves it readable
// and writable by its owner only. os.WriteFile applies its mode only to a file
// it creates, so an existing file would keep looser permissions. The mode
// changes before anything is written: if it cannot, the old content stays.
// Anything but a regular file, such as /dev/null, is only written to: its mode
// is not ours to change, and it has no old content to remove.
func writePrivate(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Mode().IsRegular() {
		if err := f.Chmod(0600); err != nil {
			return err
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
	}
	_, err = f.Write(data)
	return err
}

// GetAPIKey returns the API key with precedence: env > config
func (c *Config) GetAPIKey() string {
	// Check environment variable first
	if key := os.Getenv("HEVYCLI_API_KEY"); key != "" {
		return key
	}
	return c.API.Key
}

// GetBaseURL returns the API address with precedence: env > config
func (c *Config) GetBaseURL() string {
	if url := os.Getenv(baseURLEnv); url != "" {
		return url
	}
	return c.API.BaseURL
}

// baseURLEnv is the environment variable that overrides api.base_url.
const baseURLEnv = "HEVYCLI_API_BASE_URL"

// BaseURLFromEnv reports whether GetBaseURL returns the address in the
// environment, not the one in the config file.
func BaseURLFromEnv() bool {
	return os.Getenv(baseURLEnv) != ""
}

// BaseURLRule says in words what IsBaseURL checks.
const BaseURLRule = "must start with http:// or https://, name a host and, if any, a valid port, and have no spaces, ? or #"

// IsBaseURL reports whether API requests can be sent to value. Request paths
// are appended to it as text, so it cannot have a query or a fragment, or end
// in a space.
func IsBaseURL(value string) bool {
	if strings.ContainsAny(value, "?#") || strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	if port := u.Port(); port != "" {
		_, err = strconv.ParseUint(port, 10, 16)
	}
	return err == nil
}

// ValidateBaseURL checks that API requests can be sent to GetBaseURL. The
// error names the environment variable or file that holds the address.
func (c *Config) ValidateBaseURL() error {
	value := c.GetBaseURL()
	if IsBaseURL(value) {
		return nil
	}
	source := ""
	if BaseURLFromEnv() {
		source = " in " + baseURLEnv
	} else if c.file != "" {
		source = " in " + c.file
	}
	return fmt.Errorf("invalid base URL %q%s: %s", value, source, BaseURLRule)
}

// ValidateOutputFormat checks that the output format is one hevycli can print.
// The error names the environment variable or file that Load read it from.
func (c *Config) ValidateOutputFormat() error {
	switch c.Display.OutputFormat {
	case "json", "table", "plain":
		return nil
	}
	source := ""
	if c.outputFormatSource != "" {
		source = " in " + c.outputFormatSource
	}
	return fmt.Errorf("invalid output format %q%s: must be json, table or plain", c.Display.OutputFormat, source)
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if err := c.ValidateOutputFormat(); err != nil {
		return err
	}

	// Validate units
	switch c.Display.Units {
	case "metric", "imperial":
		// Valid
	default:
		return fmt.Errorf("invalid units: %s (must be metric or imperial)", c.Display.Units)
	}

	return nil
}
