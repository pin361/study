package modelMappers

import (
	"car-reg/model"
	"errors"
	"time"
)

func MapToDomainModel(rawArgs model.TCarVisitJson) (model.TVisitServiceModel, error) {
	t, e := time.Parse(time.RFC3339, rawArgs.VisitDate)

	if e != nil {
		return model.TVisitServiceModel{}, errors.New("Error parse 'VisitDate': " + rawArgs.VisitDate)
	}

	tasks := make([]model.TServiceTask, 1)
	tasks[0] = model.TServiceTask{
		Group: model.TServiceConst(rawArgs.TaskGroup),
		Jobs:  rawArgs.JobsList,
	}

	return model.TVisitServiceModel{
		VisitDate: t,
		Car: model.TCarModel{
			Factory: rawArgs.CarFactory,
			Model:   rawArgs.CarModel,
		},
		Tasks: tasks,
		Cost: model.TCostModel{
			Currency: model.TCurrencyConst(rawArgs.Currency),
			Value:    rawArgs.CostValue,
		},
	}, nil
}
