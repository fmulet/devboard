module github.com/fmulet/devboard/services/workspace

go 1.27.5

require (
	github.com/fmulet/devboard/contracts v0.0.0
	github.com/go-playground/validator/v10 v10.30.6
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/jackc/pgx/v5 v5.14.1
	google.golang.org/grpc v1.86.0
)

replace github.com/fmulet/devboard/contracts => ../../contracts

require (
	github.com/gabriel-vasile/mimetype v1.4.17 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
