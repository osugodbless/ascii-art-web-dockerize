FROM golang:1.26-alpine3.23

LABEL project="ascii-art-web"

WORKDIR /app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o ascii-art-web .

CMD ["./ascii-art-web"]
