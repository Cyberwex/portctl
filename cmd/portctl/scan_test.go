package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRange_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		low   uint16
		high  uint16
	}{
		{"normal range", "8000-9000", 8000, 9000},
		{"single port range", "80-80", 80, 80},
		{"with spaces", " 3000 - 4000 ", 3000, 4000},
		{"max range", "1-65535", 1, 65535},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := parseRange(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.low, r[0])
			assert.Equal(t, tt.high, r[1])
		})
	}
}

func TestParseRange_Invalid(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		errContains string
	}{
		{"no dash", "8080", "doesn't look right"},
		{"reversed", "9000-8000", "flip them"},
		{"non-numeric start", "abc-9000", "bad start port"},
		{"non-numeric end", "8000-xyz", "bad end port"},
		{"overflow", "8000-99999", "bad end port"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseRange(tt.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}

func TestScanCmd_HasFlags(t *testing.T) {
	assert.NotNil(t, scanCmd.Flags().Lookup("port"))
	assert.NotNil(t, scanCmd.Flags().Lookup("range"))
	assert.NotNil(t, scanCmd.Flags().Lookup("filter"))
	assert.NotNil(t, scanCmd.Flags().Lookup("docker"))
	assert.NotNil(t, scanCmd.Flags().Lookup("profile"))
}

func TestScanCmd_FlagShorthand(t *testing.T) {
	assert.Equal(t, "p", scanCmd.Flags().Lookup("port").Shorthand)
	assert.Equal(t, "r", scanCmd.Flags().Lookup("range").Shorthand)
	assert.Equal(t, "f", scanCmd.Flags().Lookup("filter").Shorthand)
	assert.Equal(t, "d", scanCmd.Flags().Lookup("docker").Shorthand)
}
