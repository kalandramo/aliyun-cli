package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
)

type mcpCLIInput struct {
	Command []string `json:"command"`
}

func runMCPCommand(args []string) {
	root := newMCPRoot()
	root.SetArgs(mcpCommandArgs(args))
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
	}
}

func mcpCommandArgs(args []string) []string {
	return append([]string{"mcp"}, args...)
}

func newMCPRoot() *cobra.Command {
	root := &cobra.Command{Use: "aliyun", SilenceUsage: true, SilenceErrors: true}
	root.AddCommand(cobramcp.Command(&cobramcp.Config{
		CommandName:    "mcp",
		ToolNamePrefix: "aliyun",
		Selectors:      []cobramcp.Selector{{}},
	}))
	tool := &cobra.Command{Use: "__mcp_cli", Short: "Run an Aliyun CLI command", RunE: func(*cobra.Command, []string) error { return nil }}
	tool.Flags().String("command-json", "", "JSON array of aliyun CLI arguments")
	root.AddCommand(tool)
	return root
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
