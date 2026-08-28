# build stage
FROM node:22-alpine AS build

WORKDIR /app

ARG API_BASE_URL
ARG APP_URL
ENV API_BASE_URL=${API_BASE_URL}
ENV APP_URL=${APP_URL}

COPY package.json pnpm-lock.yaml ./

# Install pnpm
RUN npm install -g pnpm

RUN pnpm install

COPY . .
RUN pnpm run generate

# production stage
FROM nginx:stable-alpine AS production
COPY --from=build /app/.output/public /usr/share/nginx/html

# Copy the nginx configuration file
COPY ./nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 3000
CMD ["nginx", "-g", "daemon off;"]
