FROM alpine:3.22 AS builder

WORKDIR /app

RUN apk add --no-cache go build-base sqlite-dev ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /shorty ./cmd

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates sqlite-libs

COPY --from=builder /shorty /usr/local/bin/shorty
COPY interface ./interface

ENV DB_PATH=/data/shorty.db
EXPOSE 8080

CMD ["shorty"]
