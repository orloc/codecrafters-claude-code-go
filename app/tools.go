package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

type Tool struct {
	Spec    openai.ChatCompletionToolUnionParam
	Execute func(argsJSON string) (string, error)
}

var AllTools = map[string]Tool{
	"read_file": ReadFile,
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
