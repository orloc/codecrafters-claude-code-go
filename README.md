# claude-code-go - An LLM Coding Assistant in Go

An LLM-powered coding assistant built from scratch in Go as part of the [CodeCrafters "Build Your Own Claude Code"](https://codecrafters.io/challenges/claude-code) challenge. Uses the OpenAI-compatible API via OpenRouter to call Anthropic's Claude, with an agent loop and tool calling.

## Features

- **Agent loop**: iterative LLM conversation with automatic tool dispatch until task completion
- **Read tool**: read file contents and return them to the model
- **Write tool**: create or overwrite files
- **Bash tool**: execute shell commands, capturing stdout and stderr

## Architecture

```
app/main.go      entry point, arg parsing, client setup, agent loop
app/tools.go     Tool type, tool registry, tool definitions (read, write, bash)
```

### Key design decisions

- **`Tool` struct**: pairs an OpenAI function spec with an `Execute` func, keeping definition and implementation together
- **`AllTools` registry**: map-based lookup by name for dispatch; `ToolSpecs()` collects specs for the API request
- **Error recovery**: tool execution errors are returned as strings to the LLM rather than crashing, allowing the model to adapt

## Usage

```sh
export OPENROUTER_API_KEY=your_key
./your_program.sh -p "your prompt here"
```

Optionally override the API endpoint:

```sh
export OPENROUTER_BASE_URL=http://localhost:8080
```

## Requirements

- Go 1.25+
- [github.com/openai/openai-go/v3](https://github.com/openai/openai-go) (OpenAI-compatible SDK)

## License

MIT License. See [LICENSE](LICENSE) for details.
