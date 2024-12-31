build-local:
	go build -o ./tmp/bin/app ./cmd/main.go

build-docker:
#	docker build -t webhooker .
	docker-compose build

run: build-local
	./tmp/bin/app

clean:
	rm -f -r ./tmp
	rm -f -r ./VOLUMES
	docker compose rm -f
	docker image prune -f

up:
	docker compose --env-file .env-container up -d --build

up-db:
	docker compose --env-file .env-container up -d postgresdb

down:
	docker compose down --remove-orphans

test:
	go test -v -cover ./...

generateMock:
	go generate -v -run="mockgen" ./...

perf-test:
	go run ./testing/performance/webhooker.go

profile:
	go tool ./tmp/bin/app http://127.0.0.1:8080/debug/pprof/profile