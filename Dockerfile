FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /todoexample .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /todoexample /todoexample
EXPOSE 8080
CMD ["/todoexample"]
