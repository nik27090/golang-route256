FROM golang:1.23.4-alpine as builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server/main.go

FROM scratch
COPY --from=builder /server /bin/server
COPY configs/values_local.yaml /config/values.yaml

ENV CONFIG_FILE=/config/values.yaml

ENTRYPOINT ["/bin/server"]