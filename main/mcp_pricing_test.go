package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestParseMCPPricingInvocationFlattensNestedParameters(t *testing.T) {
	parameters := map[string]any{
		"CommodityCode": "rds",
		"ModuleList": []any{map[string]any{
			"ModuleCode": "rds_instance",
			"Config":     map[string]any{"Region": "cn-shenzhen", "InstanceType": "db.mysql.s3.large"},
		}},
		"Period": 1,
	}
	payload, err := json.Marshal(parameters)
	if err != nil {
		t.Fatal(err)
	}
	_, got, err := parseMCPPricingInvocation([]string{"--mode", "subscription", "--parameters-json", string(payload)})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"bssopenapi", "GetSubscriptionPrice", "--cli-output=json",
		"--CommodityCode=rds",
		"--ModuleList.1.Config.InstanceType=db.mysql.s3.large",
		"--ModuleList.1.Config.Region=cn-shenzhen",
		"--ModuleList.1.ModuleCode=rds_instance",
		"--Period=1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parsed args = %#v, want %#v", got, want)
	}
}

func TestParseMCPPricingInvocationModes(t *testing.T) {
	for mode, action := range map[string]string{
		"products":        "QueryProductList",
		"commodities":     "QueryCommodityList",
		"price-entities":  "QueryPriceEntityList",
		"sku-list":        "QuerySkuPriceList",
		"pricing-modules": "DescribePricingModule",
		"subscription":    "GetSubscriptionPrice",
		"pay-as-you-go":   "GetPayAsYouGoPrice",
	} {
		t.Run(mode, func(t *testing.T) {
			payload, err := json.Marshal(map[string]string{"CommodityCode": "rds"})
			if err != nil {
				t.Fatal(err)
			}
			_, got, err := parseMCPPricingInvocation([]string{"--parameters-json=" + string(payload), "--mode=" + mode})
			if err != nil {
				t.Fatal(err)
			}
			if got[1] != action {
				t.Fatalf("action = %q, want %q", got[1], action)
			}
		})
	}
}

func TestParseMCPPricingInvocationRejectsInvalidInput(t *testing.T) {
	invalidNull, _ := json.Marshal(map[string]any{"Amount": nil})
	invalidKey, _ := json.Marshal(map[string]string{"Bad Key": "value"})
	valid, _ := json.Marshal(map[string]int{"A": 1})
	for name, args := range map[string][]string{
		"invalid mode":   {"--mode=other", "--parameters-json={}"},
		"invalid json":   {"--mode=subscription", "--parameters-json=not-json"},
		"null value":     {"--mode=subscription", "--parameters-json=" + string(invalidNull)},
		"bad key":        {"--mode=subscription", "--parameters-json=" + string(invalidKey)},
		"trailing value": {"--mode=subscription", "--parameters-json=" + string(valid) + " {}"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := parseMCPPricingInvocation(args); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestCompactMCPPriceEntitiesRemovesLargeValueEnumerations(t *testing.T) {
	response, err := json.Marshal(map[string]any{
		"Data": map[string]any{
			"PriceEntityInfoList": []any{map[string]any{
				"PriceEntityCode": "instance_type",
				"PriceFactorList": []any{map[string]any{
					"PriceFactorCode":      "instance_type",
					"PriceFactorValueList": []any{map[string]any{"Value": "ecs.c7.large"}, map[string]any{"Value": "ecs.c7.xlarge"}},
				}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := compactMCPPriceEntities(response)
	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil {
		t.Fatal(err)
	}
	data := parsed["Data"].(map[string]any)
	entities := data["PriceEntityInfoList"].([]any)
	entity := entities[0].(map[string]any)
	factors := entity["PriceFactorList"].([]any)
	factor := factors[0].(map[string]any)
	if factor["PriceFactorValueCount"] != float64(2) {
		t.Fatalf("value count = %#v, want 2", factor["PriceFactorValueCount"])
	}
	if _, exists := factor["PriceFactorValueList"]; exists {
		t.Fatal("large price-factor value list was not removed")
	}
}
