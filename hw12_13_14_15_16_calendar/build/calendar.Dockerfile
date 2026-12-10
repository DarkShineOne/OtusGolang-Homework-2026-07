FROM golang:1.23-alpine AS build

ENV BIN_FILE=/opt/calendar/calendar-app
ENV CODE_DIR=/go/src/

WORKDIR ${CODE_DIR}

COPY go.mod go.sum ./
RUN go mod download

COPY . ${CODE_DIR}

ARG LDFLAGS
RUN CGO_ENABLED=0 go build \
        -ldflags "$LDFLAGS" \
        -o ${BIN_FILE} \
        ./cmd/calendar

FROM alpine:3.20

LABEL ORGANIZATION="OTUS Online Education"
LABEL SERVICE="calendar"
LABEL MAINTAINERS="student@otus.ru"

ENV BIN_FILE=/opt/calendar/calendar-app
ENV CONFIG_FILE=/etc/calendar/config.yaml

COPY --from=build ${BIN_FILE} ${BIN_FILE}
COPY configs/config.yaml ${CONFIG_FILE}

ENTRYPOINT ["/opt/calendar/calendar-app", "--config", "/etc/calendar/config.yaml"]
