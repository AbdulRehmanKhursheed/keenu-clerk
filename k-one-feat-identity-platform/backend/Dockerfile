FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/api cmd/api/main.go

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /bin/api .
COPY cmd/api/etc/api.yaml etc/api.yaml

EXPOSE 8080
CMD ["./api", "-f", "etc/api.yaml"]
