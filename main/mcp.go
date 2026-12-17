package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-cli/v3/bundledmeta"
	"github.com/aliyun/aliyun-cli/v3/canonicalmeta"
	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
)

type mcpCLIInput struct {
	Command []string `json:"command"`
}

func runMCPCommand(args []string) {
	root, err := newMCPRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
		return
	}
	root.SetArgs(mcpCommandArgs(args))
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
	}
}

func mcpCommandArgs(args []string) []string {
	return append([]string{"mcp"}, args...)
}

func newMCPRoot() (*cobra.Command, error) {
	return newMCPRootWithMetadata(bundledmeta.Metadatas)
}

func newMCPRootWithMetadata(metadata fs.FS) (*cobra.Command, error) {
	root := &cobra.Command{Use: "aliyun", SilenceUsage: true, SilenceErrors: true}
	root.AddCommand(cobramcp.Command(&cobramcp.Config{
		CommandName:    "mcp",
		ToolNamePrefix: "aliyun",
		Selectors:      []cobramcp.Selector{{}},
	}))
	tool := &cobra.Command{Use: "__mcp_cli_raw", Short: "Run any Aliyun CLI command", RunE: func(*cobra.Command, []string) error { return nil }}
	tool.Flags().String("command-json", "", "JSON array of aliyun CLI arguments")
	root.AddCommand(tool)
	apiRoot := &cobra.Command{Use: "__mcp_cli", Short: "Aliyun OpenAPI commands"}
	root.AddCommand(apiRoot)
	count, err := addOpenAPIMCPCommands(apiRoot, metadata)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, fmt.Errorf("no OpenAPI commands found in metadata")
	}
	return root, nil
}

func addOpenAPIMCPCommands(root *cobra.Command, metadata fs.FS) (int, error) {
	repo := canonicalmeta.NewRepository(metadata)
	products, err := repo.GetProducts()
	if err != nil {
		return 0, err
	}
	count := 0
	productEntries := append([]canonicalmeta.ProductEntry(nil), products.Products...)
	sort.Slice(productEntries, func(i, j int) bool {
		return strings.ToLower(productEntries[i].Code) < strings.ToLower(productEntries[j].Code)
	})
	for _, product := range productEntries {
		if product.Version == "" {
			continue
		}
		index, err := repo.GetVersionIndex(product.Code, product.Version)
		if err != nil {
			continue
		}
		productCmd := &cobra.Command{Use: product.Code, Short: fmt.Sprintf("%s OpenAPI commands", product.Code)}
		apiNames := make([]string, 0, len(index.APIs))
		for apiName := range index.APIs {
			apiNames = append(apiNames, apiName)
		}
		sort.Strings(apiNames)
		for _, apiName := range apiNames {
			api := index.APIs[apiName]
			if api.Deprecated {
				continue
			}
			description := api.TitleOrDescription("en")
			if description == "" {
				description = fmt.Sprintf("Execute %s %s OpenAPI", product.Code, apiName)
			}
			apiCmd := &cobra.Command{
				Use:   apiName,
				Short: description,
				RunE:  func(*cobra.Command, []string) error { return nil },
			}
			apiCmd.Flags().String("cli-input-json", "", "JSON object containing API parameters")
			productCmd.AddCommand(apiCmd)
			count++
		}
		if len(productCmd.Commands()) > 0 {
			root.AddCommand(productCmd)
		}
	}
	return count, nil
}

func runMCPCLIInvocation(args []string) {
	command, err := parseMCPCLIInput(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(2)
		return
	}
	Main(command)
}

func parseMCPCLIInput(args []string) ([]string, error) {
	if len(args) != 2 || args[0] != "--command-json" {
		return nil, fmt.Errorf("mcp cli tool expects --command-json")
	}
	var input mcpCLIInput
	if err := json.Unmarshal([]byte(args[1]), &input); err != nil {
		return nil, fmt.Errorf("invalid command-json: %w", err)
	}
	if len(input.Command) == 0 {
		return nil, fmt.Errorf("command-json must contain a non-empty command array")
	}
	return input.Command, nil
}
