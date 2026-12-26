# Прототип G0, крок 16: один бінарник + public/ у мінімальному образі.
# Збірка під Oracle Ampere: docker buildx build --platform linux/arm64 -t klitynka-go .

FROM --platform=$BUILDPLATFORM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.js jsconfig.json ./
COPY resources ./resources
COPY public ./public
# Збірка для браузера (public/build) і для серверного рендерингу (bootstrap/ssr).
RUN npm run build:ssr

# Серверний рендеринг сторінок (G11): окремий процес Node, до якого звертається
# застосунок (INERTIA_SSR_URL). Збірка самодостатня — node_modules не потрібні.
#   docker build --target ssr -t klitynka-go-ssr .
FROM node:24-alpine AS ssr
WORKDIR /srv
COPY --from=assets /src/bootstrap/ssr ./bootstrap/ssr
ENV NODE_ENV=production
USER node
EXPOSE 13714
CMD ["node", "bootstrap/ssr/app.js"]

# Go збирає під цільову архітектуру крос-компіляцією, без емуляції QEMU.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS app
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /src/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /srv
COPY --from=app /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=nonroot:nonroot storage ./storage
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
# Той самий образ запускає воркер (./app queue:work) і планувальник (./app schedule:work).
ENTRYPOINT ["/srv/app"]
