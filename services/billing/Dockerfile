# syntax=docker/dockerfile:1.7
FROM golang:1.26.5-alpine AS dependencies
WORKDIR /src
COPY services/billing/go.mod services/billing/go.sum ./services/billing/
WORKDIR /src/services/billing
RUN go mod download

FROM dependencies AS build
COPY services/billing ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/billing-api ./cmd/api

FROM dependencies AS test
COPY services/billing ./
RUN go test ./...
RUN go vet ./...

FROM golang:1.26.5-alpine AS migration-build
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.24.1

FROM alpine:3.22 AS migrate
RUN addgroup -S app && adduser -S app -G app
COPY --from=migration-build /go/bin/goose /usr/local/bin/goose
COPY services/billing/migrations /migrations
USER app
ENTRYPOINT ["goose", "-dir", "/migrations", "postgres"]

FROM alpine:3.22 AS api
RUN addgroup -S app && adduser -S app -G app && apk add --no-cache ca-certificates
COPY --from=build /out/billing-api /usr/local/bin/billing-api
USER app
EXPOSE 8082
ENTRYPOINT ["billing-api"]
