package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseMCPCLIInput(t *testing.T) {
	got, err := parseMCPCLIInput([]string{"--command-json", "{\"command\":[\"ecs\",\"DescribeRegions\",\"--region-id\",\"cn-hangzhou\"]}"})
	require.NoError(t, err)
	require.Equal(t, []string{"ecs", "DescribeRegions", "--region-id", "cn-hangzhou"}, got)
}

func TestParseMCPCLIInputRejectsInvalidPayloads(t *testing.T) {
	tests := [][]string{{}, {"--command-json", "not-json"}, {"--command-json", "{\"command\":[]}"}}
	for _, args := range tests {
		_, err := parseMCPCLIInput(args)
		require.Error(t, err)
	}
}

func TestMCPRootRegistersStdioServerAndCLIAdapter(t *testing.T) {
	root := newMCPRoot()
	start, _, err := root.Find([]string{"mcp", "start"})
	require.NoError(t, err)
	require.NotNil(t, start.RunE)
	adapter, _, err := root.Find([]string{"__mcp_cli"})
	require.NoError(t, err)
	require.NotNil(t, adapter.Flags().Lookup("command-json"))
}
