package tools

import (
	aiErrors "car-reg/ai/errors"
	"car-reg/db/sqlite/repository"
	"car-reg/model"
	"car-reg/model/modelMappers"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

func GetAddCarToGarageTool() openai.Tool {
	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        string(Add2Garage),
			Description: "Adding a car to the garage by extracting the car factory, car model, year of car manufacture, gas, car VIN number.",
			Parameters: jsonschema.Definition{
				Type: jsonschema.Object,
				Properties: map[string]jsonschema.Definition{
					"car_factory": {
						Type:        jsonschema.String,
						Description: "Factory of the car. If factory not defined - determine it by car model",
					},
					"car_model": {
						Type:        jsonschema.String,
						Description: "Model of the car.",
					},
					"year_of_manufacture": {
						Type:        jsonschema.String,
						Description: "Year of car manufacture.",
					},
					"gas": {
						Type:        jsonschema.String,
						Description: "Type of fuel: benzine, diesel, etanol. If missing - should be empty string",
					},
					"vin": {
						Type:        jsonschema.String,
						Description: "Vehicle VIN. If missing - should be empty string",
					},
				},
				Required: []string{"date_register", "car_factory", "car_model", "year_of_manufacture"},
			},
		},
	}
}

func AddCard2Garage(toolCall openai.ToolCall, ctx context.Context) (string, error) {
	log.Printf("tool -> AddCard2Garage()\n")

	// 4. Declare your target structure variable
	rawArgs := model.TCarDetailsJson{}

	// 5. Unmarshal the stringified JSON payload into your Go variable
	err := json.Unmarshal([]byte(toolCall.Function.Arguments), &rawArgs)
	if err != nil {
		log.Printf("Failed to unmarshal AI tool arguments: %v", err)

		return "", aiErrors.ErrFailedUnmarshal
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
	// saveToDatabase(domainModel)

	if err != nil {
		fmt.Printf("%v\n", err)

		return "", aiErrors.ErrMapToDomainModel
	}

	db := ctx.Value("db").(*sql.DB)
	garageRepo := repository.NewGarageRepository(db)
	id, err := garageRepo.SaveCar(ctx, domainModel)

	if err != nil {
		fmt.Printf("%v\n", err)

		return "", err
	} else {
		fmt.Printf("DB saved to Garage table with ID=%d\n", id)
	}

	return "done", nil
}
