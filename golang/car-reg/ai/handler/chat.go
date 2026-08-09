package aihandler

import (
	"fmt"
	"time"

	"github.com/sashabaranov/go-openai"
)

func GetChatMessages(userPrompt string) []openai.ChatCompletionMessage {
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
	currentTime := time.Now()
	currentDateStr := currentTime.Format("2006-01-02 15:04:05 +0000 MSK")
	currentYear := currentTime.Format("2006")

	result := fmt.Sprintf(`
		Ты - ассистент по учёту расходов на автомобиль.

		Твоя задача - генерировать json-объект по параметрам из запроса пользователя.
		Не генерируй комментарии.

		Интерфейс json-объекта:

		{
			date: Date;
			car: {
					factory: string,
					model: string,
			},
			tasks: [{
				group: 'service' | 'gas';
				jobs: string[];
			}],
			cost: {
				value: number;
				currency: 'RUR' | 'USD' | 'RB'
			},
		}
			
		Требования к определению полей json-объекта:

		1. Все поля обязательны. Если какие-то поля не получается определить - задавай вопросы.
		2. Поля объекта должны содержать конкретные конечные значения.
		3. Если производитель не указан, определи производителя (car.factory) по модели машины.
		4. Текущая дата: %s. Текущий год: %s. Всегда отталкивайся от указанной текущей даты.
		5. Если пользователь задаёт дату как "завтра", "послезавтра", "вчера" и т.д, определяй дату на основе указанной текущей даты.
		   Сохраняй дату как JS Date в формате ISO 8601.
		6. Определи группу: 'service' - посещение сервиса, 'gas' - заправка топливом.
		7. Если пользователь указал несколько работ - создай для каждой работы отдельный элемент в jobs.
		8. Определи валюту по локальным настройкаи пользователя
	`, currentDateStr, currentYear)

	return result
}
