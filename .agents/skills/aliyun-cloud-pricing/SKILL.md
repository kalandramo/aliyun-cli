---
name: aliyun-cloud-pricing
description: Use connected Aliyun BSS pricing MCP tools to discover products, inspect pricing factors, and retrieve catalog or account-specific quotes. Apply when estimating Alibaba Cloud costs or comparing product prices.
---

# Aliyun Cloud Pricing

Use the Aliyun MCP tools exposed by the current workspace. First inspect the available tool list for a product-specific price API or the dedicated BSS pricing tool, then follow that tool's input schema. The skill can be installed even when the MCP server is not available in the installation environment. Do not conclude that an API is unavailable just because it has no individually registered MCP tool.

Choose the quote API that matches the transaction. BSS pricing is suitable for catalog and general account quote workflows. For changing an existing resource, prefer that product's own price or resize API when available; a generic BSS quote may not model resource-specific upgrade semantics.

The pricing tool supports these BssOpenApi modes when exposed by the connected server:

| mode | API action | Purpose |
|---|---|---|
| products | QueryProductList | Find product codes; paginate results. |
| commodities | QueryCommodityList | Find billable commodity codes for a product. |
| price-entities | QueryPriceEntityList | Discover price entities and required factors. Large factor value lists may be omitted by default. |
| sku-list | QuerySkuPriceList | Find SKU catalog prices and available configurations. |
| pricing-modules | DescribePricingModule | Discover modules and valid module configuration for a quote. |
| subscription | GetSubscriptionPrice | Request a subscription quote for the supplied commodity and configuration. |
| pay-as-you-go | GetPayAsYouGoPrice | Request a pay-as-you-go quote for the supplied configuration. |

Pass API parameters as a JSON object using the field defined by the connected tool's schema. Nested objects and arrays are supported when the schema allows them. Use exact, case-sensitive field names and structures from the API schema. Do not convert the JSON to command-line flags yourself; the connected MCP service owns request translation and execution.

The MCP service is remote or workspace-provided. Do not require a local `aliyun` executable or local Aliyun credentials for this skill. Account-specific quotes require credentials configured wherever that MCP service runs; never ask the user to expose secrets in chat.

For an unfamiliar product, follow this sequence:

1. Query products and identify the exact ProductCode.
2. Query commodities for that ProductCode and select the exact CommodityCode and billing model.
3. Query price entities and inspect required factors. Request full factor values only when necessary; the default response may be compact.
4. For a configured quote, inspect pricing modules and supply required module/configuration fields defined by that product's API.
5. Call subscription or pay-as-you-go according to the selected commodity. Use sku-list to discover catalog configurations, not as a substitute for an account-specific quote.

## Existing Tair / Redis instance resize

For an existing Tair (Redis-compatible) instance, use the product API `R-kvstore DescribePrice` to estimate a configuration change. For a prepaid resize, pass `OrderType=Upgrade`, the existing `InstanceId`, its `RegionId`, and the desired configuration. For a cloud-native cluster, set `ShardCount` to the target shard count (for example, 64 when resizing to 64 shards). Check the current instance's `InstanceClass`, charge type, and other required dimensions before quoting.

`Quantity` means the number of instances being purchased; it is not the shard count. Do not use it to represent a 32-to-64 shard resize. If `R-kvstore DescribePrice` is not individually exposed, check for the generic Aliyun CLI MCP tool (currently `aliyun___mcp_cli`) and call it through its `command-json` argument. First use that tool's help/schema path to confirm the exact API flags, then invoke `R-kvstore DescribePrice` with the required parameters. Only report the API as unavailable when neither a dedicated product tool nor the generic CLI MCP tool is registered. If an API call fails, report the exact error and do not substitute a BSS quote or multiply a catalog unit price as if it were an official resize quote. Treat the console's pre-submit resize price as the final confirmation.

Do not guess product codes, commodity codes, price entity codes, module codes, or required dimensions. If a value is not discoverable from the API response, consult the corresponding API schema or ask for the missing configuration. Paginate discovery APIs rather than assuming the first page is complete.

Report the currency, region, billing model, period, quantity, configuration, and returned original and discounted amounts when available. Clearly label catalog prices separately from account-specific quotes. Do not apply a guessed contract discount or present extrapolated monthly/yearly totals as returned API values.

For resource information, call the relevant product's describe/list APIs. Add cross-product inventory aggregation only when the user needs a unified account-wide inventory with shared filtering or pagination; ordinary product resource queries do not require aggregation.
