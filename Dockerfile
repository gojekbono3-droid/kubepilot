FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o kubepilot cmd/main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/kubepilot .
COPY templates/ templates/
COPY static/ static/
EXPOSE 5300
CMD ["./kubepilot"]
