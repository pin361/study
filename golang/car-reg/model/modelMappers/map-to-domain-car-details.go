package modelMappers

import (
	"car-reg/model"
	"car-reg/model/domain"
	"errors"
	"strconv"
	"time"
)

func MapToDomainCardDetails(rawArgs model.TCarDetailsJson) (domain.TGarageCar, error) {
	yearOfManufacture, e := strconv.Atoi(rawArgs.YearOfManufacture)

	if e != nil {
		return domain.TGarageCar{}, errors.New("Error parse 'YearOfManufacture': " + rawArgs.YearOfManufacture)
	}

	dateRegister := time.Now().Format(time.RFC3339)

	return domain.TGarageCar{
		DateRegister:      dateRegister,
		CarFactory:        rawArgs.CarFactory,
		CarModel:          rawArgs.CarModel,
		Gas:               domain.TGasConst(rawArgs.Gas),
		YearOfManufacture: yearOfManufacture,
	}, nil
}
