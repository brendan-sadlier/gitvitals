package config

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestYAMLDependencyAvailable(t *testing.T) {
	var v struct {
		Version int `yaml:"version"`
	}
	require.NoError(t, yaml.Unmarshal([]byte("version: 1"), &v))
	require.Equal(t, 1, v.Version)
	require.Equal(t, ".gitvitals.yml", FileName)
}
