


swagger:
	@go tool swag init -d . -g cmd/api/api.go   --parseDependency --parseInternal
	@go tool swag fmt

build-all:
	@go build -o build/tcb main.go

run-api:
	./build/tcb api