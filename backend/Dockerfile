# Build stage
FROM golang:alpine AS builder
WORKDIR /app
# Copy all files
COPY . .
# Downgrade mqtt to avoid go 1.24 requirement
RUN go get github.com/eclipse/paho.mqtt.golang@v1.4.3
# Download dependencies based on imports
RUN go mod tidy
# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
