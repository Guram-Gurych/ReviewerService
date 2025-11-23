FROM golang:1.24-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o reviewer-service ./cmd/main.go

FROM alpine:latest AS runner

WORKDIR /app

RUN apk add --no-cache curl

COPY --from=builder /build/reviewer-service ./reviewer-service

EXPOSE 8080

CMD ["/app/reviewer-service"]