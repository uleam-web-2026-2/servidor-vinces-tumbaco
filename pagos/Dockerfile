FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go build -o /pagos-bin .

FROM alpine:3.21
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /pagos-bin /app/pagos-bin
USER appuser
ENV PUERTO=8081
EXPOSE 8081
CMD ["/app/pagos-bin"]
