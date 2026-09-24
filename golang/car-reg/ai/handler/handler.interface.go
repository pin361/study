package aihandler

import (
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
