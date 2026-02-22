package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

type Tool struct {
	Spec    openai.ChatCompletionToolUnionParam
	Execute func(argsJSON string) (string, error)
}

var AllTools = map[string]Tool{
	"read_file":  ReadFile,
	"write_file": WriteFile,
	"bash":       BashTool,
}

func ToolSpecs() []openai.ChatCompletionToolUnionParam {
	specs := make([]openai.ChatCompletionToolUnionParam, 0, len(AllTools))
	for _, t := range AllTools {
		specs = append(specs, t.Spec)
	}
	return specs
}

var ReadFile = Tool{
	Spec: openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
		Name:        "read_file",
		Description: openai.String("Read and return the contents of a file"),
		Parameters: shared.FunctionParameters{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "The path to the file to read",
				},
			},
			"required": []string{"file_path"},
		},
	}),
	Execute: func(argsJSON string) (string, error) {
		var args struct {
			FilePath string `json:"file_path"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("parsing arguments: %w", err)
		}
		content, err := os.ReadFile(args.FilePath)
		if err != nil {
			return "", fmt.Errorf("reading file: %w", err)
		}
		return string(content), nil
	},
}

var WriteFile = Tool{
	Spec: openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
		Name:        "write_file",
		Description: openai.String("Write content to a file"),
		Parameters: shared.FunctionParameters{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "The path of the file to write to",
				},
				"content": map[string]interface{}{
					"type":        "string",
					"description": "The content to write to the file",
				},
			},
			"required": []string{"file_path", "content"},
		},
	}),
	Execute: func(argsJSON string) (string, error) {
		var args struct {
			FilePath string `json:"file_path"`
			Content  string `json:"content"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("parsing arguments: %w", err)
		}
		if err := os.WriteFile(args.FilePath, []byte(args.Content), 0644); err != nil {
			return "", fmt.Errorf("writing file: %w", err)
		}
		return fmt.Sprintf("Successfully wrote to %s", args.FilePath), nil
	},
}

var BashTool = Tool{
	Spec: openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
		Name:        "bash",
		Description: openai.String("Execute a bash command and return its output"),
		Parameters: shared.FunctionParameters{
			"type": "object",
			"properties": map[string]interface{}{
				"command": map[string]interface{}{
					"type":        "string",
					"description": "The bash command to execute",
				},
			},
			"required": []string{"command"},
		},
	}),
	Execute: func(argsJSON string) (string, error) {
		var args struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("parsing arguments: %w", err)
		}
		cmd := exec.Command("bash", "-c", args.Command)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Sprintf("%s\nexit status: %v", string(output), err), nil
		}
		return string(output), nil
	},
}
