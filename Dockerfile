FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY cmd/ ./cmd/
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/api ./cmd/api


FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/api /app/api
EXPOSE 8080
CMD ["/app/api"]