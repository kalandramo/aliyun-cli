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
	pricing := &cobra.Command{
		Use:   "__mcp_price",
		Short: "Query Alibaba Cloud catalog or account-specific prices",
		RunE:  func(*cobra.Command, []string) error { return nil },
	}
	pricing.Flags().String("mode", "", "Pricing step: products, commodities, price-entities, sku-list, pricing-modules, subscription, or pay-as-you-go")
	pricing.Flags().String("parameters-json", "", "JSON object of BssOpenApi parameters; nested objects and arrays are supported")
	pricing.Flags().Bool("include-factor-values", false, "Include every price-factor value; use only when you need the full enumeration")
	root.AddCommand(pricing)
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
	productByCode := make(map[string]canonicalmeta.ProductEntry, len(products.Products))
	for _, product := range products.Products {
		productByCode[strings.ToLower(product.Code)] = product
	}
	indexes := make(map[string]*canonicalmeta.VersionIndex, len(mcpDefaultProductOrder))
	for _, code := range mcpDefaultProductOrder {
		product, ok := productByCode[strings.ToLower(code)]
		if !ok || product.Version == "" {
			continue
		}
		index, err := repo.GetVersionIndex(product.Code, product.Version)
		if err != nil {
			continue
		}
		indexes[strings.ToLower(product.Code)] = index
	}
	selected := selectMCPAPIs(indexes)
	count := 0
	for _, code := range mcpDefaultProductOrder {
		product, ok := productByCode[strings.ToLower(code)]
		if !ok {
			continue
		}
		index := indexes[strings.ToLower(code)]
		if index == nil {
			continue
		}
		apiNames := make([]string, 0, len(selected[strings.ToLower(code)]))
		for apiName := range selected[strings.ToLower(code)] {
			apiNames = append(apiNames, apiName)
		}
		if len(apiNames) == 0 {
			continue
		}
		sort.Strings(apiNames)
		productCmd := &cobra.Command{Use: product.Code, Short: fmt.Sprintf("%s OpenAPI commands", product.Code)}
		for _, apiName := range apiNames {
			api := index.APIs[apiName]
			description := api.TitleOrDescription("en")
			if description == "" {
				description = fmt.Sprintf("Execute %s %s OpenAPI", product.Code, apiName)
			}
			apiCmd := &cobra.Command{
				Use:   apiName,
				Short: description,
				RunE:  func(*cobra.Command, []string) error { return nil },
			}
			apiCmd.Flags().String("cli-input-json", "", "Inline JSON object or path to a JSON file containing API parameters")
			productCmd.AddCommand(apiCmd)
			count++
		}
		if len(productCmd.Commands()) > 0 {
			root.AddCommand(productCmd)
		}
	}
	return count, nil
}

type mcpAPICandidate struct {
	name           string
	importance     *float64
	actionPriority int
}

type mcpProductCandidates struct {
	code       string
	candidates []mcpAPICandidate
}

func selectMCPAPIs(indexes map[string]*canonicalmeta.VersionIndex) map[string]map[string]struct{} {
	byProduct := make([]mcpProductCandidates, 0, len(mcpDefaultProductOrder))
	for _, code := range mcpDefaultProductOrder {
		index := indexes[strings.ToLower(code)]
		if index == nil {
			continue
		}
		candidates := make([]mcpAPICandidate, 0, len(index.APIs))
		for name, api := range index.APIs {
			if api.Deprecated {
				continue
			}
			var score *float64
			if api.ImportanceScore != nil {
				score = api.ImportanceScore.Value()
			}
			candidates = append(candidates, mcpAPICandidate{name: name, importance: score, actionPriority: mcpAPIActionPriority(name)})
		}
		sort.Slice(candidates, func(i, j int) bool {
			left, right := candidates[i], candidates[j]
			if (left.importance != nil) != (right.importance != nil) {
				return left.importance != nil
			}
			if left.importance != nil && *left.importance != *right.importance {
				return *left.importance > *right.importance
			}
			if left.actionPriority != right.actionPriority {
				return left.actionPriority > right.actionPriority
			}
			return left.name < right.name
		})
		byProduct = append(byProduct, mcpProductCandidates{code: strings.ToLower(code), candidates: candidates})
	}

	selected := make(map[string]map[string]struct{}, len(byProduct))
	for _, product := range byProduct {
		selected[product.code] = make(map[string]struct{})
	}
	count := 0
	for rank := 0; count < mcpMaxOpenAPITools; rank++ {
		added := false
		for _, product := range byProduct {
			if rank >= len(product.candidates) {
				continue
			}
			selected[product.code][product.candidates[rank].name] = struct{}{}
			count++
			added = true
			if count == mcpMaxOpenAPITools {
				break
			}
		}
		if !added {
			break
		}
	}
	return selected
}

func mcpAPIActionPriority(name string) int {
	switch {
	case strings.HasPrefix(name, "Describe"), strings.HasPrefix(name, "Get"), strings.HasPrefix(name, "List"), strings.HasPrefix(name, "Query"):
		return 100
	case strings.HasPrefix(name, "Create"), strings.HasPrefix(name, "Modify"), strings.HasPrefix(name, "Update"), strings.HasPrefix(name, "Delete"), strings.HasPrefix(name, "Start"), strings.HasPrefix(name, "Stop"), strings.HasPrefix(name, "Run"), strings.HasPrefix(name, "Reboot"):
		return 90
	case strings.HasPrefix(name, "Add"), strings.HasPrefix(name, "Remove"), strings.HasPrefix(name, "Attach"), strings.HasPrefix(name, "Detach"), strings.HasPrefix(name, "Allocate"), strings.HasPrefix(name, "Release"), strings.HasPrefix(name, "Associate"), strings.HasPrefix(name, "Disassociate"), strings.HasPrefix(name, "Tag"), strings.HasPrefix(name, "Untag"), strings.HasPrefix(name, "Enable"), strings.HasPrefix(name, "Disable"):
		return 80
	case strings.HasPrefix(name, "Renew"), strings.HasPrefix(name, "Cancel"), strings.HasPrefix(name, "Set"), strings.HasPrefix(name, "Reset"), strings.HasPrefix(name, "Check"), strings.HasPrefix(name, "Validate"), strings.HasPrefix(name, "Upgrade"):
		return 70
	default:
		return 50
	}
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
