package model

import "time"

type TCarModel struct {
	Factory string
	Model   string
}

type TServiceTask struct {
	Group TServiceConst
	Jobs  []string
}

type TCostModel struct {
	Value    int
	Currency TCurrencyConst
}

type TVisitServiceModel struct {
	VisitDate time.Time
	Car       TCarModel
	Tasks     []TServiceTask
	Cost      TCostModel
}
