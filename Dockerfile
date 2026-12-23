# Etapa 1: compilar el binario Go
FROM golang:alpine AS builder

WORKDIR /src
ENV GOTOOLCHAIN=auto

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/mediaweb ./cmd/mediaweb

# Etapa 2: imagen ligera con ffmpeg y yt-dlp actualizado
FROM alpine:latest

RUN apk add --no-cache ffmpeg python3 py3-pip nodejs ca-certificates \
    && pip3 install --no-cache-dir --break-system-packages yt-dlp

COPY --from=builder /out/mediaweb /usr/local/bin/mediaweb

EXPOSE 8080
CMD ["mediaweb"]
