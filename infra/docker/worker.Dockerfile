FROM golang:1.22-alpine AS build
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/worker ./apps/worker

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY migrations /app/migrations
COPY --from=build /out/worker /usr/local/bin/worker
ENV EDGEPOINT_MIGRATIONS_DIR=/app/migrations
CMD ["worker"]
