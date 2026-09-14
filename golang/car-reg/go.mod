module car-reg

go 1.26.4

replace envreader => ./envreader

require github.com/go-telegram/bot v1.23.0

require (
	github.com/mattn/go-sqlite3 v1.14.52 // indirect
	github.com/sashabaranov/go-openai v1.42.0 // indirect
	github.com/tidwall/gjson v1.19.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/tidwall/sjson v1.2.5 // indirect
)

require github.com/openai/openai-go/v3 v3.50.0
