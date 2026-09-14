package model

type TCarDetailsJson struct {
	CarFactory        string `json:"car_factory"`
	CarModel          string `json:"car_model"`
	Gas               string `json:"gas"`
	YearOfManufacture string `json:"year_of_manufacture"`
	VIN               string `json:"vin"`
}

type TCarVisitJson struct {
	VisitDate  string   `json:"visit_date"`
	CarFactory string   `json:"car_factory"`
	CarModel   string   `json:"car_model"`
	TaskGroup  string   `json:"task_group"`
	JobsList   []string `json:"jobs_list"`
	CostValue  int      `json:"cost_value"`
	Currency   string   `json:"currency"`
}
