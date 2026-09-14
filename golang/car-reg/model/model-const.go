package model

/// Service type const

type TServiceConst string

type serviceTypeConstraints interface {
	isServiceConstType()
}

func (TServiceConst) isServiceConstType() {}

const (
	Service TServiceConst = "service"
	Gas     TServiceConst = "gas"
)

/// Currency const

type TCurrencyConst string

type currencyConstConstraints interface {
	isCurrencyConst()
}

func (TCurrencyConst) isCurrencyConst() {}

const (
	Rub TCurrencyConst = "RUB"
	Usd TCurrencyConst = "USD"
)
