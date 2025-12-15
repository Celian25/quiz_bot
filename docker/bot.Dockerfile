FROM golang:1.25.5-alpine

COPY . /app
WORKDIR /app

RUN go mod download && go mod verify

RUN go build -o bot ./cmd/quiz_bot

CMD ["./bot"]
