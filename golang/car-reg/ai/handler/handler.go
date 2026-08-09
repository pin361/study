package aihandler

import (
	"context"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"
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
		result = resp.Choices[0].Message.Content
	}

	return result
}
