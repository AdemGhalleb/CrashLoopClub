
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

ARG APP=api

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /app/app ./cmd/${APP}


FROM alpine:3.22

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/app /app/app

EXPOSE 8080

CMD ["/app/app"]
