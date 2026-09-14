package domain

type TGarageCar struct {
	UserID            int
	DateRegister      string
	CarFactory        string
	CarModel          string
	YearOfManufacture int
	Gas               TGasConst
	VIN               string
}
