include .env
export
CURRENT_PATH = $(shell pwd)
ENV_DOCKER=.env-container

build-local:
	go build -o ./tmp/bin/app ./cmd/main.go

build-docker:
	docker-compose build

run: build-local
	./tmp/bin/app

clean:
	rm -f -r ./tmp
	rm -f -r ./VOLUMES
	docker compose rm -f
	docker image prune -f

up:
	docker compose --env-file ${ENV_DOCKER} up -d

up-build:
	docker compose --env-file ${ENV_DOCKER} up -d --build


up-db:
	docker compose --env-file ${ENV_DOCKER} up -d postgresdb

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

# Reusable command for creating migrations
define CREATE_MIGRATION
    docker run --rm \
        -v $(CURRENT_PATH)/migrations/$(1):/migrations \
     	migrate/migrate \
        create -ext sql \
        -dir /migrations \
        -seq $(2)
endef

define PERFORM_MIGRATION
	docker run --rm \
		-v $(CURRENT_PATH)/migrations/$(1):/migrations \
		--network host \
		migrate/migrate \
		-path=/migrations \
		-database postgres://$(PG_USER):$(PG_PASS)@$(PG_HOST):$(PG_PORT)/$(PG_DB_NAME)?sslmode=disable \
		$(2) $(3)
endef

migrate-create-postgresdb:
	@read -p "Enter the sequence name: " SEQ; \
	$(call CREATE_MIGRATION,postgresdb, $$SEQ)

migrate-up-postgresdb:
	$(call PERFORM_MIGRATION,postgresdb,up)

migrate-down-postgresdb:
	@read -p "Number of migrations you want to rollback (default: 1): " NUM; NUM=$${NUM:-1}; \
	$(call PERFORM_MIGRATION,postgresdb,down,$${NUM})

migrate-force-postgresdb:
	@read -p "Enter the version to force: " VERSION; \
	$(call PERFORM_MIGRATION,postgresdb,force,$${VERSION})
