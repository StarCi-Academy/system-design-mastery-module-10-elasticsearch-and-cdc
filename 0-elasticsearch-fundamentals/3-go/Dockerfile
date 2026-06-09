# ───── Stage 1: build ─────
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -o /search-api .

# ───── Stage 2: runtime ─────
FROM alpine:3.20
WORKDIR /app
COPY --from=build /search-api /search-api
EXPOSE 3000
CMD ["/search-api"]
