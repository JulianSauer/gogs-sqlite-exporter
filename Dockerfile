FROM golang AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags="-s -w" -o gogs-sqlite-exporter .

FROM scratch

WORKDIR /app

ENV DB_PATH=/app/gogs.db

COPY --from=builder /app/gogs-sqlite-exporter /app/gogs-sqlite-exporter

EXPOSE 8080

ENTRYPOINT ["/app/gogs-sqlite-exporter"]
