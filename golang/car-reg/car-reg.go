package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"

	aiconfig "car-reg/ai/config"
	aihandler "car-reg/ai/handler"
	"car-reg/db/sqlite"
	"car-reg/envreader"
	"fmt"
)

// Глобальная переменная для клиента ИИ
var aiClient *openai.Client
var aiModelConfig = aiconfig.GetOllamaConfig()

func main() {
	// Создаем контекст, который умеет слушать сигналы завершения (Ctrl+C)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	carRegEnv := envreader.TCarRegEnv{}
	err := carRegEnv.ReadEnv()

	if err != nil {
		fmt.Printf("%s", err)
		return
	}

	// DB - SQLite
	db := sqlite.Init()
	ctx = context.WithValue(ctx, "db", db)
	defer db.Close()

	// config openai
	config := openai.DefaultConfig(aiModelConfig.Token)
	config.BaseURL = aiModelConfig.BaseUrl

	// connect Ollama
	aiClient = openai.NewClientWithConfig(config)
	if aiClient == nil {
		log.Fatalf("Ошибка инициализации модели")
	}

	// Setup context
	ctx = context.WithValue(ctx, "userid", carRegEnv.Userid)
	ctx = context.WithValue(ctx, "aimodel", aiModelConfig.Name)

	// Настраиваем опции бота и вешаем главный обработчик сообщений
	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	tgBot, err := bot.New(carRegEnv.Token, opts...)
	if err != nil {
		log.Fatalf("Ошибка инициализации бота: %v", err)
	}

	log.Println("Робот-агент успешно запущен. Нажмите Ctrl+C для выхода.")

	// Запускаем бесконечный цикл опроса серверов Telegram (Long Polling)
	tgBot.Start(ctx)
}

// handler срабатывает при каждом новом сообщении пользователя
func handler(ctx context.Context, tgBot *bot.Bot, update *models.Update) {
	if !validateRequest(ctx, update) {
		return
	}

	// Handle user propmpt in ai
	handlerReply := aihandler.HandleUserPrompt(
		ctx,
		&aihandler.THandleUserPrompt{
			AiClient:   aiClient,
			Update:     update,
			UserPrompt: update.Message.Text,
			TgBot:      tgBot,
		},
	)

	// Отправляем эхо-ответ обратно пользователю
	_, errSendTgBot := tgBot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    update.Message.Chat.ID,
		Text:      handlerReply.Text,
		ParseMode: handlerReply.ParseMode,
	})

	if errSendTgBot != nil {
		log.Printf("Ошибка отправки сообщения: %v", errSendTgBot)
	}
}

func validateRequest(ctx context.Context, update *models.Update) bool {
	// Проверяем, что пришло именно текстовое сообщение
	if update.Message == nil || update.Message.Text == "" {
		return false
	}

	// Check user id
	var userid = ctx.Value("userid").(int64)

	if update.Message.From.ID != userid {
		log.Printf("Попытка доступа от постороннего пользователя ID: %d\n", update.Message.From.ID)

		return false
	}

	return true
}
