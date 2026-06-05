FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init mock-backend && go build -o mock-backend .

FROM alpine:latest
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/mock-backend /mock-backend
CMD ["/mock-backend"]
