package tools

import (
	aiErrors "car-reg/ai/errors"
	"car-reg/db/sqlite/repository"
	"car-reg/model"
	"car-reg/model/domain"
	"car-reg/model/modelMappers"
	"car-reg/shared/utils/formatters"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-telegram/bot/models"
	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

func FindCarInGarageTool() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        string(FindCarInGarage),
			Description: "Finding car in the garage by extracting car model, car factory, year of car manufacture, gas, car VIN number.",
			Parameters: jsonschema.Definition{
				Type: jsonschema.Object,
				Properties: map[string]jsonschema.Definition{
					"car_factory": {
						Type:        jsonschema.String,
						Description: "Factory of the car. If not defined - empty string",
					},
					"car_model": {
						Type:        jsonschema.String,
						Description: "Model of the car.",
					},
					"year_of_manufacture": {
						Type:        jsonschema.String,
						Description: "Year of car manufacture. If not defined - empty string",
					},
					"gas": {
						Type:        jsonschema.String,
						Description: "Type of fuel: benzine, diesel, etanol, electro. If not defined - empty string",
					},
					"vin": {
						Type:        jsonschema.String,
						Description: "Vehicle VIN. If not defined - empty string",
					},
				},
			},
		},
	}
}

func FindInGarage(toolCall openai.ToolCall, ctx context.Context) (model.THandlerReply, error) {
	log.Printf("tool -> FindInGarage()\n")

	// 4. Declare your target structure variable
	rawArgs := model.TCarDetailsJson{}

	// 5. Unmarshal the stringified JSON payload into your Go variable
	err := json.Unmarshal([]byte(toolCall.Function.Arguments), &rawArgs)
	if err != nil {
		log.Printf("Failed to unmarshal AI tool arguments: %v", err)

		return model.THandlerReply{}, aiErrors.ErrFailedUnmarshal
	}

	// 6. Data is now parsed and safe to use
	fmt.Println("--- Successfully Extracted Arguments ---")
	fmt.Printf("CarFactory: %s\n", rawArgs.CarFactory)
	fmt.Printf("CarModel: %s\n", rawArgs.CarModel)
	fmt.Printf("YearOfManufacture: %s\n", rawArgs.YearOfManufacture)
	fmt.Printf("Gas: %s\n", rawArgs.Gas)
	fmt.Printf("VIN: %s\n", rawArgs.VIN)

	// 7. Pass this intermediate object into your mapper function
	domainModel, err := modelMappers.MapToDomainCardDetails(rawArgs)

	if err != nil {
		fmt.Printf("%v\n", err)

		return model.THandlerReply{}, aiErrors.ErrMapToDomainModel
	}

	db := ctx.Value("db").(*sql.DB)
	garageRepo := repository.NewGarageRepository(db)
	car, err := garageRepo.FindCar(ctx, domainModel)

	if err != nil {
		fmt.Printf("%v\n", err)

		return model.THandlerReply{}, err
	}

	cars := []domain.TGarageCar{car}

	htmlTable := formatters.Cars2HtmlTable(cars)

	return model.THandlerReply{Text: htmlTable, ParseMode: models.ParseModeHTML}, nil
}
