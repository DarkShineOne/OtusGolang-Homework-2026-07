# заменяем job сервисом для docker
FROM golang:1.23-alpine AS build

RUN GOBIN=/bin go install github.com/pressly/goose/v3/cmd/goose@v3.24.1

FROM alpine:3.20

LABEL ORGANIZATION="OTUS Online Education"
LABEL SERVICE="calendar_migrate"
LABEL MAINTAINERS="student@otus.ru"

COPY --from=build /bin/goose /bin/goose
COPY migrations/ /migrations

ENTRYPOINT ["/bin/sh", "-c", "exec /bin/goose -dir /migrations postgres \"$DATABASE_DSN\" up"]
