build-local:
	go build -o ./tmp/bin/app ./cmd/main.go

build-docker:
	docker build -t webhooker .

run: build
	./tmp/bin/app

clean:
	rm -f -r ./tmp
	rm -f -r ./VOLUMES

up-env:
	docker compose --env-file .env up -d

down-env:
	docker compose down

test:
	go test -v -cover ./...

generateMock:
	go generate -v -run="mockgen" ./...

perf-test:
	go run ./testing/performance/webhooker.go