FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY . .
RUN if [ -d /src/customer_web ]; then cd /src/customer_web; fi && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /alafgadget-web .

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser
COPY --from=builder /alafgadget-web /alafgadget-web

USER appuser
EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/alafgadget-web", "-healthcheck"]

ENTRYPOINT ["/alafgadget-web"]
