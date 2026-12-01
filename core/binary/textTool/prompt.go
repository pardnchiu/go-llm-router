package textTool

import _ "embed"

const DEFAULT_TOOL = "{.DEFAULT_TOOL}"

var (
	//go:embed prompts/base.md
	BasePrompt string

	//go:embed prompts/protocol.md
	ProtocolPrompt string
)
