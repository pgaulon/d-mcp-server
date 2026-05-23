FROM golang:1.26-alpine AS builder
RUN mkdir /user && \
    echo 'nobody:x:65534:65534:nobody:/:/sbin/nologin' > /user/passwd && \
    echo 'nobody:x:65534:' > /user/group
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o d-mcp-server .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /user/group /etc/group
COPY --from=builder /user/passwd /etc/passwd
COPY --from=builder /app/d-mcp-server /d-mcp-server
USER nobody:nobody
EXPOSE 8080
ENTRYPOINT ["/d-mcp-server"]