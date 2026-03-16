FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o loadforge-ai ./main.go

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/loadforge-ai .
EXPOSE 8089
ENV PORT=8089
ENTRYPOINT ["./loadforge-ai"]
