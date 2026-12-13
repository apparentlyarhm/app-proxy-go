# ---- Stage 1: The Builder ----
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .


# CGO ENABLED 0 - disables CGO to produce a statically linked binary suitable for minimal images
#ldfflags -w -s  # -w omits the DWARF symbol table, -s omits the symbol table and debug information
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o pxy ./cmd/pxy


# ---- Stage 2: The Final Image ----
FROM alpine:latest

RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

WORKDIR /home/appuser
COPY --from=builder /app/pxy .

EXPOSE 8080
CMD ["./pxy"]