FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50
COPY --from=migrate/migrate:v4.20.1@sha256:76cc2074cb6642631f34a898ced71e6aeaa6b1a4d78c4daa743275a22e0c5be7 /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=node:22.23.4-bookworm-slim@sha256:5ec23b7c622b00547753bc6ffd78085dd868a68aeb41c8e0a1418f033e13d96d /usr/local/ /usr/local/
WORKDIR /src
COPY integration_tests/browser/package*.json integration_tests/browser/
RUN cd integration_tests/browser && npm ci --ignore-scripts --no-audit --no-fund
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Cache compilation in the image; each execution still runs uncached tests.
RUN go test ./integration_tests -run '^$'
ENTRYPOINT ["bash", "/src/integration_tests/runner.sh"]
