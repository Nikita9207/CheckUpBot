# Dockerfile
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /bot ./cmd/bot

# Runtime
FROM alpine:3.19

# Устанавливаем tesseract и необходимые библиотеки
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    tesseract-ocr \
    tesseract-ocr-data-rus \
    tesseract-ocr-data-eng \
    mupdf \
    mupdf-tools \
    fontconfig \
    ttf-dejavu

WORKDIR /app

COPY --from=builder /bot .
COPY data/ ./data/
COPY fonts/ ./fonts/

ENV TESSDATA_PREFIX=/usr/share/tessdata

CMD ["./bot"]