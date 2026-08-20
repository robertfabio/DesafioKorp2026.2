# syntax=docker/dockerfile:1.7
FROM node:24.19.0-alpine AS dependencies
WORKDIR /app
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci

FROM dependencies AS source
COPY apps/web ./

FROM source AS test
RUN npm test -- --watch=false --isolate=false

FROM source AS build
RUN npm run build

FROM caddy:2.10.2-alpine
COPY infra/caddy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist/web/browser /srv
EXPOSE 8080
