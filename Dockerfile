FROM golang:1.25

WORKDIR /app

COPY . .

RUN go build -o groupie-tracker .

EXPOSE 8080

CMD ["./groupie-tracker"]
