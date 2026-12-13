FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/comment-service ./cmd/comment-service

FROM alpine:3.20
COPY --from=builder /bin/comment-service /comment-service
EXPOSE 8080
CMD ["/comment-service"]
