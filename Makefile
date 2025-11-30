server:
	nodemon --watch . --ext go --signal SIGTERM --exec  'APP_ENV=dev go run main.go'