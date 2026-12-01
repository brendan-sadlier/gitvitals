package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"

	"gopkg.in/yaml.v3"
)

// fileRule uses pointers so a partial rule block (e.g. only `severity`)
// doesn't reset the other fields to their zero values
type fileRule struct {
	Enabled  *bool          `yaml:"enabled"`
	Severity *string        `yaml:"severity"`
	Options  map[string]any `yaml:",inline"`
}

type fileConfig struct {
	Version    int                 `yaml:"version"`
	Analysis   Analysis            `yaml:"analysis"`
	Rules      map[string]fileRule `yaml:"rules"`
	Reporting  Reporting           `yaml:"reporting"`
	CI         CI                  `yaml:"ci"`
	Exclusions Exclusions          `yaml:"exclusions"`
}

// Load reads the file at path, merges it on top of Default(), and validates
// the result. Unknown keys are rejected.
func Load(path string) (*Config, error) {
	f, err := os.Open(path) //nolint:gosec // config file is user-controlled
	if err != nil {
		return nil, fmt.Errorf("open config %q: %w", path, err)
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to close config %q: %v\n", path, err)
		}
	}(f)

	cfg, err := decode(f)
	if err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config %q: %w", path, err)
	}
	return cfg, nil
}

// LoadOptional is like Load but returns defaults if the file does not exist.
// found reports whether a file was read
func LoadOptional(path string) (cfg *Config, found bool, err error) {
	if _, statErr := os.Stat(path); errors.Is(statErr, fs.ErrNotExist) {
		return Default(), false, nil
	}
	cfg, err = Load(path)
	return cfg, err == nil, err
}

func decode(r io.Reader) (*Config, error) {
	def := Default()
	fc := fileConfig{
		Version:    def.Version,
		Analysis:   def.Analysis,
		Reporting:  def.Reporting,
		CI:         def.CI,
		Exclusions: def.Exclusions,
	}

	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&fc); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("config must contain a single YAML document")
	}

	cfg := &Config{
		Version:    fc.Version,
		Analysis:   fc.Analysis,
		Rules:      def.Rules,
		Reporting:  fc.Reporting,
		CI:         fc.CI,
		Exclusions: fc.Exclusions,
	}
	for id, fr := range fc.Rules {
		rule, ok := cfg.Rules[id]
		if !ok {
			rule = Rule{Enabled: true} // Validate() reports the unknown ID.
		}
		if fr.Enabled != nil {
			rule.Enabled = *fr.Enabled
		}
		if fr.Severity != nil {
			rule.Severity = *fr.Severity
		}
		if len(fr.Options) > 0 {
			if rule.Options == nil {
				rule.Options = map[string]any{}
			}
			maps.Copy(rule.Options, fr.Options)
		}
		cfg.Rules[id] = rule
	}
	return cfg, nil
}

// Marshal renders the config as YAML (used by `config show` and `init`).
func (c *Config) Marshal() ([]byte, error) { return yaml.Marshal(c) }
