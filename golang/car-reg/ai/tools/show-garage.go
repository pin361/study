package tools

import (
	"car-reg/db/sqlite/repository"
	"car-reg/model"
	"car-reg/shared/utils/formatters"
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"
)

func ShowGarageTool() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name: string(ShowGarage),
			Description: `
				If user requests to show it's cars - get cars from the garage and list them as table.
			`,
		},
	}
}

func ShowFromGarage(ctx context.Context) (model.THandlerReply, error) {
	log.Printf("tool -> GetCars()\n")

	db := ctx.Value("db").(*sql.DB)
	garageRepo := repository.NewGarageRepository(db)
	cars, err := garageRepo.GetCars(ctx)

	if err != nil {
		fmt.Printf("%v\n", err)

		return model.THandlerReply{}, err
	}

	htmlTable := formatters.Cars2HtmlTable(cars)
	result := model.THandlerReply{Text: htmlTable, ParseMode: models.ParseModeHTML}

	return result, nil
}
