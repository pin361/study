package aiErrors

import "errors"

var ErrFailedUnmarshal = errors.New("AI: Failed to unmarshal AI tool arguments")
var ErrMapToDomainModel = errors.New("AI: Failed map to domain model")
