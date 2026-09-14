package utils

import "time"

type TCarRegTime struct {
	Today       string
	CurrentYear int
}

func GetCarRegTime() TCarRegTime {
	tNow := time.Now()

	return TCarRegTime{
		Today:       tNow.Format(time.RFC3339),
		CurrentYear: tNow.Year(),
	}
}
