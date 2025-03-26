build:
		@go build -o bin/expense

run: build
		@DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_NAME=expense_tracker ./bin/expense 

test: 
		@go test -v ./..