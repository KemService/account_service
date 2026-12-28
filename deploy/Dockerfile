# syntax=docker/dockerfile:1

FROM node:24.24.0-alpine AS web
WORKDIR /src
COPY web/admin/package.json web/admin/package-lock.json ./
RUN npm ci
COPY web/admin/ ./
RUN npm run build

FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/account ./cmd/account

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/account /app/account
COPY --from=web /src/dist /app/admin-ui
ENV ADMIN_WEB_DIR=/app/admin-ui
USER nonroot:nonroot
EXPOSE 8090 8091 8092
ENTRYPOINT ["/app/account"]
