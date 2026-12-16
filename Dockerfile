FROM golang:1.20-alpine as builder
WORKDIR /app
COPY . .
RUN go build -o demo main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/demo .
EXPOSE 8080
ENTRYPOINT ["./demo"]