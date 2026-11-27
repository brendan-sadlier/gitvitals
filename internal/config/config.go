// Package config loads, merges and validates .gitvitals.yml.
package config

import "runtime"

// FileName is the name of the configuration file for gitvitals.
const FileName = ".gitvitals.yml"

// Config is the root configuration.
type Config struct {
	Analysis Analysis `yaml:"analysis"`
}

// Analysis holds runtime analysis settings.
type Analysis struct {
	Workers int `yaml:"workers"`
}

// Default returns the built-in defaults.
func Default() *Config {
	return &Config{Analysis: Analysis{Workers: max(1, min(runtime.NumCPU(), 8))}}
}
