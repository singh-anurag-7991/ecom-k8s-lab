# Stage 1: Build Go binary
FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Stage 2: Tiny runtime image (~15 MB)
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/server .
CMD ["./server"]
