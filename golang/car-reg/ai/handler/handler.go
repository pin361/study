package aihandler

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"

	tools "car-reg/ai/tools"
)

type THandleUserPrompt struct {
	AiClient   *openai.Client
	Update     *models.Update
	UserPrompt string
	TgBot      *bot.Bot
}

func HandleUserPrompt(ctx context.Context, opt *THandleUserPrompt) string {
	aiModelName := ctx.Value("aimodel").(string)

	// Шаг 3: Отправка уведомления пользователю, что бот «думает»
	// (Для долгих локальных запросов это хороший UX)
	_, _ = opt.TgBot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: opt.Update.Message.Chat.ID,
		Text:   "🤖 ИИ анализирует запрос...",
	})

	resp, errChatCompletion := opt.AiClient.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    aiModelName,
			Messages: GetChatMessages(opt.UserPrompt),
			Tools: []openai.Tool{
				tools.GetAddCarToGarageTool(),
				tools.GetCarVisitTool(),
			},
		},
	)

	// Шаг 5: Обработка ответа ИИ
	var result string

	if errChatCompletion != nil {
		log.Printf("Ошибка Ollama API: %v\n", errChatCompletion)
		result = `
			❌ Ошибка: Не удалось получить ответ от локальной нейросети.
			Проверьте, запущена ли Ollama.
		`
	} else {
		// TODO tooling
		// result = resp.Choices[0].Message.Content
		HandleAIResponse(resp, ctx)
	}

	return result
}

func HandleAIResponse(resp openai.ChatCompletionResponse, ctx context.Context) string {
	// 1. Extract the main message packet from the first choice slot
	message := resp.Choices[0].Message

	// 2. Check if the AI model decided to call a function/tool
	if len(message.ToolCalls) == 0 {
		fmt.Printf("AI directly replied with text: %s\n", message.Content)

		return "waiting..."
	}

	// 3. Process the requested tool call
	toolCall := message.ToolCalls[0]

	switch toolCall.Function.Name {
	case "add_car_2_garage":
		return tools.AddCard2Garage(toolCall, ctx)

	case "register_car_visit":
		return tools.RegisterCarvisit(toolCall)
	}

	return "error"
}
