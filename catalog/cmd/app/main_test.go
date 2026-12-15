package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMissingConfig(t *testing.T) {
	t.Setenv("configPath", t.TempDir()+"/missing.yaml")
	require.Panics(t, main)
}
