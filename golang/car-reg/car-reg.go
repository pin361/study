package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func readEnv(envName string) (string, error) {
	result := os.Getenv(envName)

	if result == "" {
		return "", errors.New("Ошибка: Переменная окружения " + envName + "не задана")
	}

	return result, nil
}

func readToken() (string, error) {
	const EnvBotToken = "TELEGRAM_BOT_TOKEN"

	token, errToken := readEnv(EnvBotToken)
	if errToken != nil {
		return "", errToken
	}

	return token, nil
}

func readUserId() (int64, error) {
	const EnvBotUserId = "TELEGRAM_BOT_USER_ID"

	userIdStr, errUserid := readEnv(EnvBotUserId)
	if errUserid != nil {
		return -1, errUserid
	}

	var intUserId, errIntUserId = strconv.ParseInt(userIdStr, 10, 64)
	if errIntUserId != nil {
		return -1, errIntUserId
	}

	return intUserId, nil
}

func main() {
	// Создаем контекст, который умеет слушать сигналы завершения (Ctrl+C)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	token, errToken := readToken()
	if errToken != nil {
		return
	}

	userid, errUserid := readUserId()
	if errUserid != nil {
		return
	}

	log.Printf("token=%v\n", token)
	log.Printf("userid=%v\n", userid)

	ctx = context.WithValue(ctx, "userid", userid)

	var userid1 = ctx.Value("userid")
	log.Printf("userid1=%v\n", userid1)

	// Настраиваем опции бота и вешаем главный обработчик сообщений
	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	b, err := bot.New(token, opts...)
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
