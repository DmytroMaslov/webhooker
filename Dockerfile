FROM golang:alpine AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED 0

ENV GOOS linux

RUN apk update --no-cache && apk add --no-cache tzdata

WORKDIR /build

ADD go.mod .

ADD go.sum .

RUN go mod download

COPY . .

RUN go build -ldflags="-s -w" -o /app/webhooker ./cmd/main.go

FROM alpine

RUN apk update --no-cache
RUN apk update --no-cache && apk add --no-cache runit

RUN mkdir -p /etc/sv/runit/webhooker
COPY ./dockers/webhooker/runit /etc/sv/runit/webhooker
RUN chmod -R +x /etc/sv/runit/webhooker
RUN ln -s /etc/sv/runit/webhooker /etc/service/webhooker

ENV TZ America/New_York

COPY --from=builder /app/webhooker /usr/sbin/webhooker

ENTRYPOINT ["/usr/sbin/runsvdir", "-P", "/etc/service"]