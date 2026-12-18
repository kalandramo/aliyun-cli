---
name: aliyun-cloud-pricing
description: Guide Aliyun pricing workflows, prepare quote requests, analyze supplied billing data, and use connected MCP tools for live catalog or account-specific prices when available. Apply when estimating Alibaba Cloud costs or comparing product prices.
---

# Aliyun Cloud Pricing

This skill has live and offline modes. Live mode uses Aliyun MCP tools exposed by the current workspace: inspect the available tool list for a product-specific API, the generic CLI tool, or the dedicated BSS pricing tool, then follow its input schema. MCP availability is optional for installing or loading this skill.

When no suitable MCP tool is connected, continue in offline mode: help identify the right API and required inputs from available schemas or user-provided data, prepare a request payload, and analyze supplied invoices or quotes with assumptions labeled. Never claim to have executed a live query or returned an official price in offline mode. State which MCP call remains to be run when live verification is needed. Do not conclude that an API is unavailable just because it has no individually registered MCP tool; first check for the generic CLI MCP tool.

Choose the quote API that matches the transaction. BSS pricing is suitable for catalog and general account quote workflows. For changing an existing resource, prefer that product's own price or resize API when available; a generic BSS quote may not model resource-specific upgrade semantics.

When the dedicated BSS pricing tool is connected, it supports these BssOpenApi modes:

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

The MCP service is remote or workspace-provided. A local Aliyun CLI, Python/Node SDK, virtual environment, package installation, network access, or Aliyun credentials are not prerequisites for installing or using the offline mode of this skill. Do not try to install a local SDK as a fallback for an unavailable MCP connection. Live account-specific quotes require credentials configured wherever the MCP service runs; never ask the user to expose secrets in chat.

For an unfamiliar product, follow this sequence:

1. Query products and identify the exact ProductCode.
2. Query commodities for that ProductCode and select the exact CommodityCode and billing model.
3. Query price entities and inspect required factors. Request full factor values only when necessary; the default response may be compact.
4. For a configured quote, inspect pricing modules and supply required module/configuration fields defined by that product's API.
5. Call subscription or pay-as-you-go according to the selected commodity. Use sku-list to discover catalog configurations, not as a substitute for an account-specific quote.

## Existing Tair / Redis instance resize

For an existing Tair (Redis-compatible) instance, use the product API `R-kvstore DescribePrice` to estimate a configuration change. For a prepaid resize, pass `OrderType=Upgrade`, the existing `InstanceId`, its `RegionId`, and the desired configuration. For a cloud-native cluster, set `ShardCount` to the target shard count (for example, 64 when resizing to 64 shards). Check the current instance's `InstanceClass`, charge type, and other required dimensions before quoting.

`Quantity` means the number of instances being purchased; it is not the shard count. Do not use it to represent a 32-to-64 shard resize. If `R-kvstore DescribePrice` is not individually exposed, check for the generic Aliyun CLI MCP tool (currently `aliyun___mcp_cli`) and call it through its `command-json` argument. First use that tool's help/schema path to confirm the exact API flags, then invoke `R-kvstore DescribePrice` with the required parameters. If neither MCP path is connected, continue offline: prepare the required request fields from available information and clearly say the live quote still needs to be run. If an API call fails, report the exact error and do not substitute a BSS quote or multiply a catalog unit price as if it were an official resize quote. You may calculate an explicitly labeled estimate from a user-provided bill, but state the linear-pricing and time-proration assumptions. Treat the console's pre-submit resize price as the final confirmation.

Do not guess product codes, commodity codes, price entity codes, module codes, or required dimensions. If a value is not discoverable from the API response, consult the corresponding API schema or ask for the missing configuration. Paginate discovery APIs rather than assuming the first page is complete.

Report the currency, region, billing model, period, quantity, configuration, and returned original and discounted amounts when available. Clearly label catalog prices separately from account-specific quotes. Do not apply a guessed contract discount or present extrapolated monthly/yearly totals as returned API values.

For resource information, call the relevant product's describe/list APIs. Add cross-product inventory aggregation only when the user needs a unified account-wide inventory with shared filtering or pagination; ordinary product resource queries do not require aggregation.
