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

ENV TZ America/New_York

WORKDIR /app

COPY --from=builder /app/webhooker /app/webhooker

CMD /app/webhooker