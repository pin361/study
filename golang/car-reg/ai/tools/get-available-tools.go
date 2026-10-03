package tools

import "github.com/sashabaranov/go-openai"

func GetAvailableTools() []openai.Tool {
	return []openai.Tool{
		GetAddCarToGarageTool(),
		FindCarInGarageTool(),
		GetCarVisitTool(),
		ShowGarageTool(),
	}
}
