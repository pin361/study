package dbErrors

import "errors"

var ErrRecordAlreadyExists = errors.New("DB: Record already exists")
var ErrSaveCar = errors.New("DB: Failed to save car")
var ErrCheckCarExists = errors.New("DB: Failed to check car exists")
var ErrRetrieveLastInsertID = errors.New("DB: Failed to retrieve last insert ID")

var ErrGetCars = errors.New("DB: Failed to get cars")
var ErrReadingRow = errors.New("DB: Failed reading row iterations")
var ErrScanningRow = errors.New("DB: failed scanning row")
