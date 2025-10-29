FROM golang:1.25.3-alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

RUN go install github.com/air-verse/air@latest

COPY . .

EXPOSE 6000

CMD ["air", "-c", ".air.toml"]



