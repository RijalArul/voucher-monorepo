# --- build stage ---
FROM node:22-alpine AS build

WORKDIR /app

# Cache deps first.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# VITE_API_URL=/api: nginx proxies /api to the backend, so no host/port
# is baked into the bundle and no CORS is needed.
ENV VITE_API_URL=/api
RUN npm run build

# --- runtime stage ---
FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
