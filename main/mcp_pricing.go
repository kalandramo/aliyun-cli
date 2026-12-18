package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type mcpPricingRequest struct {
	Mode                string
	Parameters          map[string]any
	IncludeFactorValues bool
}

func runMCPPricingInvocation(args []string) {
	request, cliArgs, err := parseMCPPricingInvocation(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(2)
		return
	}

	toolPath, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot locate CLI executable")
		exit(1)
		return
	}
	command := exec.Command(toolPath, append([]string{"__mcp_cli"}, cliArgs...)...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			_, _ = os.Stderr.Write(stderr.Bytes())
			exit(exitErr.ExitCode())
			return
		}
		fmt.Fprintln(os.Stderr, "failed to run BssOpenApi pricing query")
		exit(1)
		return
	}
	_, _ = os.Stderr.Write(stderr.Bytes())

	result := stdout.Bytes()
	if request.Mode == "price-entities" && !request.IncludeFactorValues {
		result = compactMCPPriceEntities(result)
	}
	_, _ = os.Stdout.Write(result)
	if len(result) == 0 || result[len(result)-1] != '\n' {
		fmt.Fprintln(os.Stdout)
	}
}

func parseMCPPricingInvocation(args []string) (mcpPricingRequest, []string, error) {
	var request mcpPricingRequest
	var parametersJSON string
	seen := make(map[string]bool, 3)
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(strings.TrimPrefix(args[i], "--"), "=")
		if name == args[i] {
			return mcpPricingRequest{}, nil, fmt.Errorf("pricing tool expects --mode and --parameters-json flags")
		}
		if !hasValue {
			if name == "include-factor-values" {
				value = "true"
			} else {
				i++
				if i >= len(args) {
					return mcpPricingRequest{}, nil, fmt.Errorf("missing value for --%s", name)
				}
				value = args[i]
			}
		}
		if seen[name] {
			return mcpPricingRequest{}, nil, fmt.Errorf("duplicate --%s flag", name)
		}
		seen[name] = true
		switch name {
		case "mode":
			request.Mode = strings.ToLower(strings.TrimSpace(value))
		case "parameters-json":
			parametersJSON = value
		case "include-factor-values":
			if value != "true" && value != "false" {
				return mcpPricingRequest{}, nil, fmt.Errorf("--include-factor-values must be true or false")
			}
			request.IncludeFactorValues = value == "true"
		default:
			return mcpPricingRequest{}, nil, fmt.Errorf("unknown pricing tool flag --%s", name)
		}
	}
	if request.Mode == "" {
		return mcpPricingRequest{}, nil, fmt.Errorf("--mode is required")
	}
	if parametersJSON == "" {
		return mcpPricingRequest{}, nil, fmt.Errorf("--parameters-json is required")
	}

	action, ok := map[string]string{
		"products":        "QueryProductList",
		"commodities":     "QueryCommodityList",
		"price-entities":  "QueryPriceEntityList",
		"sku-list":        "QuerySkuPriceList",
		"pricing-modules": "DescribePricingModule",
		"subscription":    "GetSubscriptionPrice",
		"pay-as-you-go":   "GetPayAsYouGoPrice",
	}[request.Mode]
	if !ok {
		return mcpPricingRequest{}, nil, fmt.Errorf("unsupported pricing mode %q", request.Mode)
	}

	decoder := json.NewDecoder(strings.NewReader(parametersJSON))
	decoder.UseNumber()
	if err := decoder.Decode(&request.Parameters); err != nil || request.Parameters == nil {
		return mcpPricingRequest{}, nil, fmt.Errorf("invalid --parameters-json: expected a JSON object")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return mcpPricingRequest{}, nil, fmt.Errorf("invalid --parameters-json: trailing JSON value")
	}
	if len(request.Parameters) == 0 {
		return mcpPricingRequest{}, nil, fmt.Errorf("--parameters-json must contain at least one API parameter")
	}

	cliArgs := []string{"bssopenapi", action, "--cli-output=json"}
	for _, key := range sortedMapKeys(request.Parameters) {
		if err := appendMCPPricingParameter(&cliArgs, key, request.Parameters[key]); err != nil {
			return mcpPricingRequest{}, nil, err
		}
	}
	return request, cliArgs, nil
}

func appendMCPPricingParameter(args *[]string, path string, value any) error {
	if !validMCPPricingPath(path) {
		return fmt.Errorf("invalid BssOpenApi parameter name %q", path)
	}
	switch value := value.(type) {
	case map[string]any:
		if len(value) == 0 {
			return fmt.Errorf("parameter %q must not be an empty object", path)
		}
		for _, key := range sortedMapKeys(value) {
			if err := appendMCPPricingParameter(args, path+"."+key, value[key]); err != nil {
				return err
			}
		}
	case []any:
		if len(value) == 0 {
			return fmt.Errorf("parameter %q must not be an empty array", path)
		}
		for i, item := range value {
			if err := appendMCPPricingParameter(args, path+"."+strconv.Itoa(i+1), item); err != nil {
				return err
			}
		}
	case string:
		*args = append(*args, "--"+path+"="+value)
	case json.Number:
		*args = append(*args, "--"+path+"="+value.String())
	case bool:
		*args = append(*args, "--"+path+"="+strconv.FormatBool(value))
	case nil:
		return fmt.Errorf("parameter %q cannot be null", path)
	default:
		return fmt.Errorf("parameter %q has unsupported JSON value", path)
	}
	return nil
}

func compactMCPPriceEntities(response []byte) []byte {
	var result map[string]any
	if err := json.Unmarshal(response, &result); err != nil {
		return response
	}
	data, ok := result["Data"].(map[string]any)
	if !ok {
		return response
	}
	entities, ok := data["PriceEntityInfoList"].([]any)
	if !ok {
		return response
	}
	for _, rawEntity := range entities {
		entity, ok := rawEntity.(map[string]any)
		if !ok {
			continue
		}
		factors, ok := entity["PriceFactorList"].([]any)
		if !ok {
			continue
		}
		for _, rawFactor := range factors {
			factor, ok := rawFactor.(map[string]any)
			if !ok {
				continue
			}
			values, exists := factor["PriceFactorValueList"]
			if !exists {
				continue
			}
			if list, ok := values.([]any); ok {
				factor["PriceFactorValueCount"] = len(list)
			}
			delete(factor, "PriceFactorValueList")
		}
	}
	compacted, err := json.Marshal(result)
	if err != nil {
		return response
	}
	return compacted
}

func sortedMapKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func validMCPPricingPath(path string) bool {
	if path == "" {
		return false
	}
	for _, segment := range strings.Split(path, ".") {
		if segment == "" {
			return false
		}
		for _, r := range segment {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
				continue
			}
			return false
		}
	}
	return true
}
