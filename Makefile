run:
	go run cmd/main.go
build:
	go build -o bin/bot cmd/main.go
docker: build
	docker build -t registry.toadonload.ru/adminbot:latest .
docker-push: docker
	docker push registry.toadonload.ru/adminbot:latest

