FROM node:26-alpine AS frontend-builder

WORKDIR /app

COPY frontend/package.json ./

RUN npm install -g "$(node -p "require('./package.json').packageManager")"

COPY frontend/pnpm-lock.yaml ./

RUN pnpm install --frozen-lockfile

COPY frontend/ ./

RUN pnpm check
RUN pnpm test
RUN pnpm build

FROM golang:1.25-alpine AS backend-builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./

RUN go mod download

COPY backend/ ./

ENV CGO_ENABLED=0

RUN go vet ./...
RUN go test ./...

RUN go build -trimpath -o /app/api ./cmd/api

FROM scratch AS runtime

WORKDIR /app
ENV STATIC_DIR=/app/public

COPY --from=backend-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=backend-builder /app/api ./api
COPY --from=frontend-builder /app/build ./public

USER 10001:10001

EXPOSE 8080

ENTRYPOINT ["/app/api"]
