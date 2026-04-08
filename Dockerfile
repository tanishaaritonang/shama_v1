FROM golang:1.25-alpine AS build-stage

WORKDIR /app

COPY . .

RUN go mod download && CGO_ENABLED=0 GOOS=linux go build -tags="sonic avx" -v -o /main ./cmd/api/main.go

# Install migrate CLI
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

FROM alpine:latest AS build-release-stage

WORKDIR /

COPY --from=build-stage /main /main
COPY --from=build-stage /go/bin/migrate /usr/local/bin/migrate
COPY --from=build-stage /app/db/migrations /db/migrations

EXPOSE 8000

# Create entrypoint script to generate .env from env vars, run migration, then start app
RUN echo '#!/bin/sh' > /entrypoint.sh && \
    echo 'echo "Generating .env from environment variables..."' >> /entrypoint.sh && \
    echo 'cat > /.env << EOF' >> /entrypoint.sh && \
    echo 'APP_ENVIRONMENT="${APP_ENVIRONMENT}"' >> /entrypoint.sh && \
    echo 'APP_BCRYPT_COST="${APP_BCRYPT_COST}"' >> /entrypoint.sh && \
    echo 'HTTP_SERVER_HOST="${HTTP_SERVER_HOST}"' >> /entrypoint.sh && \
    echo 'HTTP_SERVER_PORT="${HTTP_SERVER_PORT}"' >> /entrypoint.sh && \
    echo 'HTTP_SERVER_GRACE_PERIOD="${HTTP_SERVER_GRACE_PERIOD}"' >> /entrypoint.sh && \
    echo 'HTTP_SERVER_REQUEST_TIMEOUT_PERIOD="${HTTP_SERVER_REQUEST_TIMEOUT_PERIOD}"' >> /entrypoint.sh && \
    echo 'DB_USER="${DB_USER}"' >> /entrypoint.sh && \
    echo 'DB_PASSWORD="${DB_PASSWORD}"' >> /entrypoint.sh && \
    echo 'DB_HOST="${DB_HOST}"' >> /entrypoint.sh && \
    echo 'DB_PORT="${DB_PORT}"' >> /entrypoint.sh && \
    echo 'DB_NAME="${DB_NAME}"' >> /entrypoint.sh && \
    echo 'DB_SSL_MODE="${DB_SSL_MODE}"' >> /entrypoint.sh && \
    echo 'DB_MAX_IDLE_CONN="${DB_MAX_IDLE_CONN}"' >> /entrypoint.sh && \
    echo 'DB_MAX_OPEN_CONN="${DB_MAX_OPEN_CONN}"' >> /entrypoint.sh && \
    echo 'DB_CONN_MAX_LIFETIME="${DB_CONN_MAX_LIFETIME}"' >> /entrypoint.sh && \
    echo 'JWT_ISSUER="${JWT_ISSUER}"' >> /entrypoint.sh && \
    echo 'JWT_SECRET_KEY="${JWT_SECRET_KEY}"' >> /entrypoint.sh && \
    echo 'JWT_ALLOWED_ALGS="${JWT_ALLOWED_ALGS}"' >> /entrypoint.sh && \
    echo 'JWT_TOKEN_DURATION="${JWT_TOKEN_DURATION}"' >> /entrypoint.sh && \
    echo 'LOGGER_LEVEL="${LOGGER_LEVEL}"' >> /entrypoint.sh && \
    echo 'EOF' >> /entrypoint.sh && \
    echo 'echo "Running database migrations..."' >> /entrypoint.sh && \
    echo 'migrate -path /db/migrations -database "postgresql://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSL_MODE}" up' >> /entrypoint.sh && \
    echo 'echo "Starting application..."' >> /entrypoint.sh && \
    echo 'exec /main serve-all' >> /entrypoint.sh && \
    chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
