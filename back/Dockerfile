FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/medcals ./cmd/main.go

FROM alpine:3.21

RUN apk add --no-cache tzdata ca-certificates ttf-dejavu
WORKDIR /app

COPY --from=builder /app/medcals ./medcals
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
CMD ["./medcals"]
