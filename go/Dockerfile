FROM golang:1.20-alpine as builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o openai-gemini .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/openai-gemini .

EXPOSE 8080

CMD ["./openai-gemini"]
