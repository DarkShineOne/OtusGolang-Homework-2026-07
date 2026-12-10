# на ран-тайме ничего не скачиваем, код выхода пробрасывается наружу.
FROM golang:1.23-alpine AS build

ENV CODE_DIR=/go/src/

WORKDIR ${CODE_DIR}
COPY go.mod go.sum ./
RUN go mod download

COPY . ${CODE_DIR}

RUN CGO_ENABLED=0 go test -c -o /integration.test ./tests/integration

FROM alpine:3.20

LABEL ORGANIZATION="OTUS Online Education"
LABEL SERVICE="calendar_integration_tests"
LABEL MAINTAINERS="student@otus.ru"

COPY --from=build /integration.test /integration.test

ENTRYPOINT ["/integration.test", "-test.v", "-test.timeout", "180s"]
