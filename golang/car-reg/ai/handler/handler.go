package aihandler

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot"
	"github.com/sashabaranov/go-openai"

	tools "car-reg/ai/tools"
	dbErrors "car-reg/db/errors"
	"car-reg/model"
)

func HandleUserPrompt(ctx context.Context, opt *THandleUserPrompt) model.THandlerReply {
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
			Messages: PrepareAiContext(opt.UserPrompt),
			Tools:    tools.GetAvailableTools(),
		},
	)

	// Шаг 5: Обработка ответа ИИ
	var result model.THandlerReply

	if errChatCompletion != nil {
		log.Printf("Ошибка Ollama API: %v\n", errChatCompletion)
		result = model.THandlerReply{
			Text: `
				❌ Ошибка: Не удалось получить ответ от локальной нейросети.
				Проверьте, запущена ли Ollama.
			`}
	} else {
		result = HandleAIResponse(opt.AiClient, resp, ctx)
	}

	return result
}

func HandleAIResponse(
	aiClient *openai.Client,
	resp openai.ChatCompletionResponse,
	ctx context.Context) model.THandlerReply {
	// 1. Extract the main message packet from the first choice slot
	message := resp.Choices[0].Message

	// 2. Check if the AI model decided to call a function/tool
	if len(message.ToolCalls) == 0 {
		fmt.Printf("Attention! Tool not recognized\n")
		fmt.Printf("Message content: %s\n", message.Content)

		return model.THandlerReply{
			Text: "Не могу подобрать инструмент. Повторите запрос",
		}
	}

	// 3. Process the requested tool call
	toolCall := message.ToolCalls[0]

	switch tools.ToolName(toolCall.Function.Name) {
	case tools.Add2Garage:
		{
			_, err := tools.AddCard2Garage(toolCall, ctx)

			if err != nil {
				if err == dbErrors.ErrRecordAlreadyExists {
					return model.THandlerReply{Text: "☑️ Запись уже существует!"}
				}

				return model.THandlerReply{Text: "⚠️ Возникла ошибка, повторите запрос позднее!"}
			}

			return model.THandlerReply{Text: "✅ Машина добавлена в гараж"}
		}

	case tools.FindCarInGarage:
		{
			car, err := tools.FindInGarage(toolCall, ctx)

			if err != nil {
				return model.THandlerReply{Text: err.Error()}
			}

			return car
		}

	case tools.RegisterVisit:
		{
			result := tools.RegisterCarvisit(toolCall)

			return model.THandlerReply{Text: result}
		}

	case tools.ShowGarage:
		{
			cars, err := tools.ShowFromGarage(ctx)

			if err != nil {
				return model.THandlerReply{Text: err.Error()}
			}

			return cars
		}
	}

	return model.THandlerReply{Text: "Error: Unknown tool"}
}
