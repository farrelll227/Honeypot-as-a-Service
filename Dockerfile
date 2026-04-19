FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Build native linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /server .
COPY ./public ./public

EXPOSE 3333

CMD ["./server"]
