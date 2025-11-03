run:
	docker run --env-file .env -p 8080:8080 crud
build:
	docker build -t crud .