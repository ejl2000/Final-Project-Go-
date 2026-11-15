FROM golang:1.27-bookworm AS development

# Keep Go, Node, Delve, and migrations inside Linux on every host OS.
COPY --from=node:24-bookworm-slim /usr/local/ /usr/local/

WORKDIR /app

RUN go install github.com/go-delve/delve/cmd/dlv@v1.27.2 \
    && go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 9000 2345

# Application build/start commands live in docker-compose.yml.
# One-off development commands live in Makefile.
