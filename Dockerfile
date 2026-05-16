FROM golang:1.22

WORKDIR /app

COPY . .

RUN go build -o server .

EXPOSE 7070

CMD ["./server"]    