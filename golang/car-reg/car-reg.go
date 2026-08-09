package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"envreader"
)

func main() {
	// Создаем контекст, который умеет слушать сигналы завершения (Ctrl+C)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	carRegEnv := envreader.TCarRegEnv{}
	err := carRegEnv.ReadEnv()

	if err != nil {
		return
	}

	ctx = context.WithValue(ctx, "userid", carRegEnv.Userid)

	// Настраиваем опции бота и вешаем главный обработчик сообщений
	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(carRegEnv.Token, opts...)
	if err != nil {
		log.Fatalf("Ошибка инициализации бота: %v", err)
	}

	log.Println("Робот-агент успешно запущен. Нажмите Ctrl+C для выхода.")

	// Запускаем бесконечный цикл опроса серверов Telegram (Long Polling)
	b.Start(ctx)
}

// handler срабатывает при каждом новом сообщении пользователя
func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	// Проверяем, что пришло именно текстовое сообщение
	if update.Message == nil || update.Message.Text == "" {
		return
	}

	// 2. userid
	var userid = ctx.Value("userid").(int64)

	if update.Message.From.ID != userid {
		log.Printf("Попытка доступа от постороннего пользователя ID: %d", update.Message.From.ID)
		return
	}

	// Отправляем эхо-ответ обратно пользователю
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Вы написали: " + update.Message.Text,
	})

	if err != nil {
		log.Printf("Ошибка отправки сообщения: %v", err)
	}
}
