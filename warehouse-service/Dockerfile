FROM golang:alpine AS builder

ENV GOTOOLCHAIN=auto

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Copiar la librería compartida y el microservicio
COPY reporting-core ./reporting-core
COPY warehouse-service ./warehouse-service

WORKDIR /build/warehouse-service

RUN go mod edit -replace github.com/jrsoftwaresolutions/jims/reporting-core=../reporting-core

RUN go get github.com/jrsoftwaresolutions/jims/reporting-core/pdf
RUN go get github.com/jrsoftwaresolutions/jims/reporting-core/excel
RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o /app/service \
    ./cmd/main.go

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/service /service

EXPOSE 8084

ENTRYPOINT ["/service"]