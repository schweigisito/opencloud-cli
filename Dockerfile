# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /opencloud .

# Final stage — minimal image with just the binary and README
FROM scratch

COPY --from=builder /opencloud /opencloud
COPY README.md /README.md

ENTRYPOINT ["/opencloud"]
