# ---------- Stage 1: build Angular ----------
# Angular 17 supports Node 18/20; pin 20 LTS for reproducible builds.
FROM node:20-alpine AS build
WORKDIR /app

# Install deps first (cached layer unless package*.json changes).
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
RUN npm run build -- --configuration production

# ---------- Stage 2: serve with nginx ----------
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
# The Angular 17 "application" builder writes the site to dist/<name>/browser.
COPY --from=build /app/dist/frontend/browser /usr/share/nginx/html
EXPOSE 80
