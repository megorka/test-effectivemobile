FROM golang:1.22 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o go-app ./main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/go-app .

CMD ["./go-app"]