package tools

import (
	"bytes"
	"car-reg/db/sqlite/repository"
	"car-reg/model"
	"car-reg/model/domain"
	"context"
	"database/sql"
	"fmt"
	"log"
	"text/tabwriter"

	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"
)

func ShowGarageTool() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name: "show_garage",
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

	return formatGarage(cars), nil
}

func formatGarage(cars []domain.TGarageCar) model.THandlerReply {
	var tableBuffer bytes.Buffer
	writer := tabwriter.NewWriter(&tableBuffer, 0, 0, 2, ' ', 0)

	fmt.Fprintln(writer, "Brand\tModel\tYear\tGas\tVIN")
	fmt.Fprintln(writer, "--\t-----\t-----\t--\t--\t----")

	for _, car := range cars {
		fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\n",
			car.CarFactory, car.CarModel, car.YearOfManufacture, car.Gas, car.VIN)
	}
	writer.Flush()

	htmlMessage := fmt.Sprintf("<pre>%s</pre>", tableBuffer.String())

	return model.THandlerReply{Text: htmlMessage, ParseMode: models.ParseModeHTML}
}
