FROM node:22-alpine AS builder

WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ .
RUN npm run build -- --configuration production

# ── Runtime con Nginx ─────────────────────────────────────────────────────────
FROM nginx:alpine

COPY --from=builder /app/dist/*/browser/ /usr/share/nginx/html/
# Si tu angular.json tiene outputPath sin /browser, usa:
# COPY --from=builder /app/dist/*/ /usr/share/nginx/html/

COPY docker/nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80