# syntax=docker/dockerfile:1

# Stage 1: build a static Go binary
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY *.go ./
# Resolve dependencies and produce go.sum, then build a static binary.
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /autocomplete .

# Stage 2: minimal runtime
FROM gcr.io/distroless/static-debian12 AS runtime
COPY --from=build /autocomplete /autocomplete
EXPOSE 3000
ENTRYPOINT ["/autocomplete"]
