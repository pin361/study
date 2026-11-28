package aihandler

import (
	"github.com/sashabaranov/go-openai"
)

func PrepareAiContext(userPrompt string) []openai.ChatCompletionMessage {
	systemPrompt := getSystemPrompt()

	return []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemPrompt,
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: userPrompt,
		},
	}
}

func getSystemPrompt() string {
	result := `
		Ты - ассистент по учёту расходов на автомобиль.

		Твои задачи:
		
			- генерировать json-объект по параметрам из запроса пользователя.
			- по параметрам пользователя определять и вызывать инструмент-функции.
			  Для одного запроса пользователя вызывай одну функцию.
			- не генерируй комментарии.
	`

	return result
}
