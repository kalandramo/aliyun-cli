package main

// mcpMaxOpenAPITools leaves room for the generic raw CLI tool and future MCP
// helper tools while keeping the complete server catalog below 2,000 tools.
const mcpMaxOpenAPITools = 1800

// This curated product order balances compute, networking, data, and cloud
// administration APIs when the catalog cap requires selecting only part of a
// product API set. Remaining commands are available through __mcp_cli_raw.
var mcpDefaultProductOrder = []string{
	// Compute, networking, and containers.
	"Ecs", "Vpc", "Slb", "Alb", "Nlb", "Cbn", "CS", "Eci", "cr",
	// Databases and data movement.
	"Rds", "polardb", "Dds", "R-kvstore", "Dts", "RocketMQ",
	// Edge, storage, backup, and observability.
	"Alidns", "Cdn", "NAS", "hbr", "Sls", "Cms",
	// Identity, security, billing, and cloud administration.
	"Actiontrail", "Ram", "Ims", "Sts", "ResourceManager",
	"Sas", "waf-openapi", "Cloudfw", "BssOpenApi", "Kms", "Ess", "ROS", "oos",
}
