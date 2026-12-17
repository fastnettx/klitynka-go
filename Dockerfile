# Прототип G0, крок 16: один бінарник + public/ у мінімальному образі.
# Збірка під Oracle Ampere: docker buildx build --platform linux/arm64 -t klitynka-go .

FROM --platform=$BUILDPLATFORM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.js jsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# Go збирає під цільову архітектуру крос-компіляцією, без емуляції QEMU.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS app
ARG TARGETOS TARGETARCH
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
