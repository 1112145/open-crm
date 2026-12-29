FROM node:22-bookworm-slim AS frontend
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ .
RUN npm run build

FROM golang:1.27 AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go schema.sql ./
COPY web/src/locales/vi.json web/src/locales/vi.json
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /open-crm .

FROM alpine:3.24
WORKDIR /app
COPY --from=frontend /web/dist ./web/dist
COPY --from=backend /open-crm /usr/local/bin/open-crm
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["open-crm"]
