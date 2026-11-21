FROM golang:alpine AS builder

ENV GOTOOLCHAIN=auto

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Copiar la librería compartida y el microservicio
COPY reporting-core ./reporting-core
COPY catalog-service ./catalog-service

WORKDIR /build/catalog-service

# 1. Aplicar el replace
RUN go mod edit -replace github.com/jrsoftwaresolutions/jims/reporting-core=../reporting-core

# 2. Forzar la descarga de dependencias del módulo principal y sus reemplazos locales
RUN go get github.com/jrsoftwaresolutions/jims/reporting-core/pdf
RUN go get github.com/jrsoftwaresolutions/jims/reporting-core/excel
RUN go mod tidy

# 3. Compilar la aplicación
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o /app/service \
    ./cmd/main.go

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /app/service /service

EXPOSE 8082

ENTRYPOINT ["/service"]