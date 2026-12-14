FROM golang:1.27.4 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.20
RUN adduser -D appuser
USER appuser
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]