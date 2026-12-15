# Stage 1: build
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/helpdesk-api .

# Stage 2: runtime minimal, non-root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/helpdesk-api /helpdesk-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/helpdesk-api"]
