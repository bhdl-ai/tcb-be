


swagger:
	@swag init -d . -g cmd/api/api.go   --parseDependency --parseInternal
	@swag fmt

build:
	@go build -o build/tcb main.go

run-api:
	./build/tcb api