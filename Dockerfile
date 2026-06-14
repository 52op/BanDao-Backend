FROM golang:1.21-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o bandao-backend ./cmd/bandao

FROM alpine:3.19
RUN apk add --no-cache libreoffice
COPY --from=builder /build/bandao-backend /app/bandao-backend
COPY --from=builder /build/config.toml /app/config.toml
WORKDIR /app
VOLUME ["/data"]
EXPOSE 8080
CMD ["./bandao-backend"]
