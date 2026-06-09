# syntax=docker/dockerfile:1
# Stage 1: build a static binary
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /search-consumer .

# Stage 2: minimal runtime
FROM gcr.io/distroless/static-debian12 AS runtime
COPY --from=build /search-consumer /search-consumer
EXPOSE 3000
ENTRYPOINT ["/search-consumer"]
