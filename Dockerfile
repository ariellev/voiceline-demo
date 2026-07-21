FROM golang:1.25-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o voiceline-demo ./cmd/voiceline-demo

FROM alpine:3.18
RUN apk add --no-cache ca-certificates ffmpeg
WORKDIR /app
COPY --from=builder /build/voiceline-demo .
EXPOSE 9090
CMD ["./voiceline-demo"]
