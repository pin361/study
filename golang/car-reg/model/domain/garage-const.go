package domain

type TGasConst string

type gasTypeConstraints interface {
	isGasConstType()
}

func (TGasConst) isGasConstType() {}

const (
	Banzine TGasConst = "benzine"
	Diesel  TGasConst = "diesel"
	Ethanol TGasConst = "ethanol"
	Electro TGasConst = "electro"
	Hybrid  TGasConst = "hybrid"
)
