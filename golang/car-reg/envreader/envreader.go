package envreader

import (
	"errors"
	"os"
	"strconv"
)

const EnvBotToken = "TELEGRAM_BOT_TOKEN"
const EnvBotUserId = "TELEGRAM_BOT_USER_ID"

type TCarRegEnv struct {
	Token  string
	Userid int64
}

func (carRegEnv *TCarRegEnv) ReadEnv() error {
	token, errToken := readToken()

	if errToken != nil {
		return errToken
	}

	userId, errUserId := readUserId()

	if errUserId != nil {
		return errToken
	}

	carRegEnv.Token = token
	carRegEnv.Userid = userId

	return nil
}

func readToken() (string, error) {
	token, errToken := readEnv(EnvBotToken)
	if errToken != nil {
		return "", errToken
	}

	return token, nil
}

func readUserId() (int64, error) {
	userIdStr, errUserid := readEnv(EnvBotUserId)
	if errUserid != nil {
		return -1, errUserid
	}

	var intUserId, errIntUserId = strconv.ParseInt(userIdStr, 10, 64)
	if errIntUserId != nil {
		return -1, errIntUserId
	}

	return intUserId, nil
}

func readEnv(envName string) (string, error) {
	result := os.Getenv(envName)

	if result == "" {
		return "", errors.New("Ошибка: Переменная окружения " + envName + " не задана")
	}

	return result, nil
}
