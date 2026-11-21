FROM golang:alpine AS builder

ENV GOTOOLCHAIN=auto

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

COPY reporting-core ./reporting-core
COPY identity-service ./identity-service

WORKDIR /build/identity-service

RUN go mod edit -replace github.com/jrsoftwaresolutions/jims/reporting-core=../reporting-core
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o /app/service \
    ./cmd/main.go

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/service /service

EXPOSE 8081

ENTRYPOINT ["/service"]