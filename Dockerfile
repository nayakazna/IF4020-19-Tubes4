# Images for local testing. The client holds secret keys, so run it only on the
# user's own device.

FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN VITE_MOCK=false npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/server ./cmd/client

FROM alpine:3.22 AS runtime
RUN adduser -D -u 10001 shop
WORKDIR /app
# Named volumes copy the ownership of the directory they are first mounted on.
RUN mkdir -p var/server var/client && chown -R shop var
COPY configs/ configs/
COPY data/ data/
USER shop

FROM runtime AS server
COPY --from=build /out/server /usr/local/bin/server
EXPOSE 8080
ENTRYPOINT ["server", "-addr", "0.0.0.0:8080"]

FROM runtime AS client
COPY --from=build /out/client /usr/local/bin/client
COPY --from=web /src/web/dist web/dist/
EXPOSE 8081
ENTRYPOINT ["client", "-addr", "0.0.0.0:8081"]
