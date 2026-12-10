# Build context is the repository root:
#   docker build -f build/package/Dockerfile .

# Stage 1: build the frontend
FROM node:22-alpine AS frontend
WORKDIR /src/app/frontend
COPY app/frontend/package.json app/frontend/package-lock.json ./
RUN npm ci
# The frontend may import files from app/shared, so keep the same folder layout as the repository.
COPY app/shared /src/app/shared
COPY app/frontend ./
RUN npm run build

# Stage 2: build the Go server as a static binary
FROM golang:1.27-alpine AS backend
WORKDIR /src/app/backend
COPY app/backend/go.mod app/backend/go.sum ./
RUN go mod download
COPY app/backend ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server

# Stage 3: small runtime image
FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
	&& adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=backend /out/server /app/server
COPY --from=frontend /src/app/frontend/dist /app/web
ENV APP_ENV=production \
	WEB_DIR=/app/web
USER app
# The server reads PORT itself (Heroku sets it); 8080 is only the local default.
EXPOSE 8080
CMD ["/app/server"]
