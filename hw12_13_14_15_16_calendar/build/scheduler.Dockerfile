FROM golang:1.23-alpine AS build

ENV BIN_FILE=/opt/calendar/calendar-scheduler
ENV CODE_DIR=/go/src/

WORKDIR ${CODE_DIR}

COPY go.mod go.sum ./
RUN go mod download

COPY . ${CODE_DIR}

RUN CGO_ENABLED=0 go build -o ${BIN_FILE} ./cmd/scheduler

FROM alpine:3.20

LABEL ORGANIZATION="OTUS Online Education"
LABEL SERVICE="calendar_scheduler"
LABEL MAINTAINERS="student@otus.ru"

ENV BIN_FILE=/opt/calendar/calendar-scheduler
ENV CONFIG_FILE=/etc/calendar/scheduler_config.yaml

COPY --from=build ${BIN_FILE} ${BIN_FILE}
COPY configs/scheduler_config.yaml ${CONFIG_FILE}

ENTRYPOINT ["/opt/calendar/calendar-scheduler", "--config", "/etc/calendar/scheduler_config.yaml"]
