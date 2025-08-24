### Webhooker
---
Webhooker receives events from payment system and streams them to clients

### How to run
repo contains `Makefile` to simplify local testing:
- `make up-env` - start environment (postgresdb in docker file)
- `make run` - run server
- `down-env` - stop environment
- `make clean` - remove tmp files

### How to test
File `scripts/webhookerdb_init/init.sql` contains predefined orders.

### OpenTelemetry
Logs:
- use info, debug, error logs

Metrics:
- sent event about api call
- sent event about error

Trace:
- how long "POST /webhooks/payments/orders"
- how long db request in this POST