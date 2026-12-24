FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS server
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cemantix ./cmd/server

FROM scratch
COPY --from=server /cemantix /cemantix
COPY --from=web /web/dist /web
ENV PORT=5556 STATIC_DIR=/web
USER 65534
EXPOSE 5556
ENTRYPOINT ["/cemantix"]
