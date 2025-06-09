run:
	go run cmd/main.go
build:
	go build -o bin/bot cmd/main.go
docker: build
	docker build -t registry.toadonload.ru/indexbot:latest .
docker-push: docker
	docker push registry.toadonload.ru/indexbot:latest

patch-postgres:
	docker build -t registry.toadonload.ru/postgre:17 rum/
patch-postgres-push: patch-postgres
	docker push registry.toadonload.ru/postgre:17
