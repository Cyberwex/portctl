package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePorts_Valid(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		ports []uint16
	}{
		{"single port", []string{"3000"}, []uint16{3000}},
		{"multiple ports", []string{"3000", "8080", "443"}, []uint16{3000, 8080, 443}},
		{"zero", []string{"0"}, []uint16{0}},
		{"max port", []string{"65535"}, []uint16{65535}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ports, err := parsePorts(tt.args)
			require.NoError(t, err)
			assert.Equal(t, tt.ports, ports)
		})
	}
}

func TestParsePorts_Invalid(t *testing.T) {
	tests := []struct {
		name        string
		errContains string
		args        []string
	}{
		{name: "non-numeric", args: []string{"abc"}, errContains: "isn't a valid port"},
		{name: "overflow", args: []string{"99999"}, errContains: "isn't a valid port"},
		{name: "negative", args: []string{"-1"}, errContains: "isn't a valid port"},
		{name: "mixed valid and invalid", args: []string{"3000", "xyz"}, errContains: "isn't a valid port"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parsePorts(tt.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}

func TestKillCmd_HasFlags(t *testing.T) {
	assert.NotNil(t, killCmd.Flags().Lookup("force"))
	assert.NotNil(t, killCmd.Flags().Lookup("dry-run"))
	assert.NotNil(t, killCmd.Flags().Lookup("yes"))
}

func TestKillCmd_FlagShorthand(t *testing.T) {
	assert.Equal(t, "F", killCmd.Flags().Lookup("force").Shorthand)
	assert.Equal(t, "y", killCmd.Flags().Lookup("yes").Shorthand)
}

func TestKillCmd_RequiresArgs(t *testing.T) {
	// The kill command requires at least one argument.
	err := killCmd.Args(killCmd, nil)
	assert.Error(t, err)

	err = killCmd.Args(killCmd, []string{})
	assert.Error(t, err)

	err = killCmd.Args(killCmd, []string{"3000"})
	assert.NoError(t, err)
}

func TestRootCmd_HasGlobalFlags(t *testing.T) {
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("json"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("no-color"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("quiet"))
	assert.NotNil(t, rootCmd.PersistentFlags().Lookup("verbose"))
}

func TestRootCmd_HasSubcommands(t *testing.T) {
	cmds := rootCmd.Commands()
	names := make([]string, 0, len(cmds))
	for _, c := range cmds {
		names = append(names, c.Name())
	}
	assert.Contains(t, names, "scan")
	assert.Contains(t, names, "kill")
	assert.Contains(t, names, "doctor")
}
