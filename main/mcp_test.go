package main

import (
	"testing"
	"testing/fstest"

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
	root, err := newMCPRootWithMetadata(mcpTestMetadata())
	require.NoError(t, err)
	start, _, err := root.Find([]string{"mcp", "start"})
	require.NoError(t, err)
	require.NotNil(t, start.RunE)
	stream, _, err := root.Find([]string{"mcp", "stream"})
	require.NoError(t, err)
	require.NotNil(t, stream.RunE)
	adapter, _, err := root.Find([]string{"__mcp_cli_raw"})
	require.NoError(t, err)
	require.NotNil(t, adapter.Flags().Lookup("command-json"))
	api, _, err := root.Find([]string{"__mcp_cli", "ecs", "DescribeRegions"})
	require.NoError(t, err)
	require.NotNil(t, api.Flags().Lookup("cli-input-json"))
	require.Nil(t, api.Parent().Parent().RunE)
	deprecated, _, err := root.Find([]string{"__mcp_cli", "ecs", "OldAPI"})
	require.NoError(t, err)
	require.NotEqual(t, "OldAPI", deprecated.Name())
}

func mcpTestMetadata() fstest.MapFS {
	return fstest.MapFS{
		"metadatas/products.json":       &fstest.MapFile{Data: []byte(`{"products":[{"code":"ecs","version":"v1"}]}`)},
		"canonical/ecs/v1/version.json": &fstest.MapFile{Data: []byte(`{"apis":{"DescribeRegions":{"description_en":"List regions"},"OldAPI":{"deprecated":true}}}`)},
	}
}

func TestMCPCommandArgsRetainCommandPath(t *testing.T) {
	require.Equal(t, []string{"mcp", "stream", "--port", "8080"},
		mcpCommandArgs([]string{"stream", "--port", "8080"}))
}
