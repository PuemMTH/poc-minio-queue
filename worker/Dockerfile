FROM golang:1.22-alpine AS builder
RUN apk add --no-cache poppler-utils
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o worker .

FROM alpine:latest
RUN apk add --no-cache poppler-utils ca-certificates
COPY --from=builder /app/worker /worker
CMD ["/worker"]
