package tools

import (
	"car-reg/model"
	"car-reg/model/modelMappers"
	"car-reg/shared/utils"
	"encoding/json"
	"fmt"
	"log"

	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

func GetCarVisitTool() openai.Tool {
	t := utils.GetCarRegTime()

	return openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name: string(RegisterVisit),
			Description: `
				1. Find car in the garage by extracting car model, car factory (if present), VIN code (if present).
				2. Show found car to the user and ask accept found car.
				3. Registers service visit of the found car by extracting the visit date, task group and jobs list,
				cost value and currency.`,
			Parameters: jsonschema.Definition{
				Type: jsonschema.Object,
				Properties: map[string]jsonschema.Definition{
					"visit_date": {
						Type:        jsonschema.String,
						Description: fmt.Sprintf("Date of the visit in RFC3339 format. Today is %s. Calculate relative days (like 'today' or 'yesterday') using year %d.", t.Today, t.CurrentYear),
					},
					"car_factory": {
						Type:        jsonschema.String,
						Description: "Factory of the car. If factory not defined - determine it by car model",
					},
					"car_model": {
						Type:        jsonschema.String,
						Description: "Model of the car.",
					},
					"vin": {
						Type:        jsonschema.String,
						Description: "VIN code of the car. If not defined - set to empty string.",
					},
					"task_group": {
						Type:        jsonschema.String,
						Description: "Group of the task. Can be 'service' if task is a service job or 'gas' if task is refueling.",
					},
					"jobs_list": {
						Type:        jsonschema.Array,
						Description: "List of jobs in a current group. If user set several jobs. Create separate string element in array for each job.",
					},
					"cost_value": {
						Type:        jsonschema.Number,
						Description: "Total numerical cost of the service. If not defined - set to -1",
					},
					"currency": {
						Type:        jsonschema.String,
						Description: "Currency of user or local user currency if not defined",
					},
				},
				Required: []string{"visit_date", "car_factory", "car_model", "vin", "task_group", "jobs_list"},
			},
		},
	}
}

func RegisterCarvisit(toolCall openai.ToolCall) string {
	log.Printf("tool -> RegisterCarvisit()\n")
	log.Printf("Arguments %v\n", toolCall.Function.Arguments)

	// 4. Declare your target structure variable
	rawArgs := model.TCarVisitJson{}

	// 5. Unmarshal the stringified JSON payload into your Go variable
	err := json.Unmarshal([]byte(toolCall.Function.Arguments), &rawArgs)
	if err != nil {
		log.Printf("Failed to unmarshal AI tool arguments: %v", err)

		return "error"
	}

	// 6. Data is now parsed and safe to use
	fmt.Println("--- Successfully Extracted Arguments ---")
	fmt.Printf("Date: %s\n", rawArgs.VisitDate)
	fmt.Printf("Vehicle: %s %s\n", rawArgs.CarFactory, rawArgs.CarModel)
	fmt.Printf("Task Group: %s\n", rawArgs.TaskGroup)
	fmt.Printf("Jobs Done: %s\n", rawArgs.JobsList)
	fmt.Printf("Cost: %d %s\n", rawArgs.CostValue, rawArgs.Currency)

	// 7. Pass this intermediate object into your mapper function
	domainModel, e := modelMappers.MapToDomainModel(rawArgs)
	// saveToDatabase(domainModel)

	if e == nil {
		fmt.Printf("\n\ndomainModel%v\n\n", domainModel)
	} else {
		fmt.Printf("%v\n", e)
	}

	return "done"
}
