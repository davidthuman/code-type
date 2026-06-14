# Stage 1: Build Vue.js site
FROM node:lts-alpine AS builder

WORKDIR /app

COPY frontend/package*.json ./
RUN npm install
COPY frontend/. .
RUN npm run build


# Stage 3: Serve with Nginx
FROM nginx:stable-alpine

COPY --from=builder /app/dist /usr/share/nginx/html
COPY docker/frontend/default.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
