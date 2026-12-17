package main

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/aliyun/aliyun-cli/v3/canonicalmeta"
	runtimemeta "github.com/aliyun/aliyun-openapi-runtime/meta"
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
	pricing, _, err := root.Find([]string{"__mcp_price"})
	require.NoError(t, err)
	require.NotNil(t, pricing.Flags().Lookup("mode"))
	require.NotNil(t, pricing.Flags().Lookup("parameters-json"))
	require.NotNil(t, pricing.Flags().Lookup("include-factor-values"))
	api, _, err := root.Find([]string{"__mcp_cli", "ecs", "DescribeRegions"})
	require.NoError(t, err)
	require.NotNil(t, api.Flags().Lookup("cli-input-json"))
	require.Nil(t, api.Parent().Parent().RunE)
	deprecated, _, err := root.Find([]string{"__mcp_cli", "ecs", "OldAPI"})
	require.NoError(t, err)
	require.NotEqual(t, "OldAPI", deprecated.Name())
}

func TestMCPDefaultCatalogKeepsCoreProducts(t *testing.T) {
	require.Len(t, mcpDefaultProductOrder, 34)
	require.Contains(t, mcpDefaultProductOrder, "Ecs")
	require.Contains(t, mcpDefaultProductOrder, "Vpc")
	require.Contains(t, mcpDefaultProductOrder, "Sas")
	require.Contains(t, mcpDefaultProductOrder, "waf-openapi")
	require.NotContains(t, mcpDefaultProductOrder, "live")
	require.NotContains(t, mcpDefaultProductOrder, "Iot")
}

func TestMCPRootRegistersCuratedProductsOnly(t *testing.T) {
	root, err := newMCPRootWithMetadata(mcpTestMetadata())
	require.NoError(t, err)
	apiRoot, _, err := root.Find([]string{"__mcp_cli"})
	require.NoError(t, err)
	for _, product := range apiRoot.Commands() {
		require.NotEqual(t, "live", product.Name())
	}
}

func TestMCPActionPriorityUsesCommonOperationsWhenScoresAreMissing(t *testing.T) {
	require.Greater(t, mcpAPIActionPriority("DescribeInstances"), mcpAPIActionPriority("RefreshUnusualSpecializedState"))
	require.Greater(t, mcpAPIActionPriority("CreateInstance"), mcpAPIActionPriority("RefreshUnusualSpecializedState"))
}

func TestMCPSelectionCapsAndBalancesToolsByProduct(t *testing.T) {
	indexes := make(map[string]*canonicalmeta.VersionIndex)
	for _, product := range []string{"ecs", "vpc"} {
		index := &canonicalmeta.VersionIndex{APIs: make(map[string]canonicalmeta.VersionAPIEntry, 1000)}
		for i := 0; i < 1000; i++ {
			name := fmt.Sprintf("Operation%04d", i)
			scoreValue := float64(1000-i) / 1000
			score := runtimemeta.NewImportanceScore(&scoreValue)
			index.APIs[name] = canonicalmeta.VersionAPIEntry{ImportanceScore: score}
		}
		indexes[product] = index
	}
	selected := selectMCPAPIs(indexes)
	require.Len(t, selected["ecs"], mcpMaxOpenAPITools/2)
	require.Len(t, selected["vpc"], mcpMaxOpenAPITools/2)
	require.Contains(t, selected["ecs"], "Operation0000")
	require.Contains(t, selected["vpc"], "Operation0899")
	require.NotContains(t, selected["ecs"], "Operation0900")
}

func mcpTestMetadata() fstest.MapFS {
	return fstest.MapFS{
		"metadatas/products.json":        &fstest.MapFile{Data: []byte(`{"products":[{"code":"ecs","version":"v1"},{"code":"live","version":"v1"}]}`)},
		"canonical/ecs/v1/version.json":  &fstest.MapFile{Data: []byte(`{"apis":{"DescribeRegions":{"description_en":"List regions"},"OldAPI":{"deprecated":true}}}`)},
		"canonical/live/v1/version.json": &fstest.MapFile{Data: []byte(`{"apis":{"DescribeLiveStreams":{"description_en":"List live streams"}}}`)},
	}
}

func TestMCPCommandArgsRetainCommandPath(t *testing.T) {
	require.Equal(t, []string{"mcp", "stream", "--port", "8080"},
		mcpCommandArgs([]string{"stream", "--port", "8080"}))
}
