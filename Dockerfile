# Photohub – Go-Server mit eingebetteter Svelte-Oberfläche, Laufzeit mit libvips und exiftool.
# Nur linux/amd64. Keine GPU nötig.

# 1. Oberfläche bauen und testen.
FROM node:22 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm test && npm run build

# 2. Server bauen (statisch, ohne CGO).
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN mkdir /out \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/photohub ./cmd/photohub

# 3. Laufzeit-Grundlage: libvips (Vorschaubilder, HEIC→JPEG) mit dem libde265-Plugin für
# HEIC, exiftool (EXIF/GPS).
FROM debian:trixie-slim AS runtime-base
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      libvips-tools libheif-plugin-libde265 libimage-exiftool-perl ca-certificates tzdata \
 && rm -rf /var/lib/apt/lists/*
ENV PH_DATA_DIR=/data \
    PH_MEDIA_ROOT=/media \
    PH_PORT=8080

# Go-Tests gegen dieselben Werkzeuge wie im Image. Die Tests erzeugen ihre Testbilder selbst
# (vips, exiftool; HEIC über ffmpeg mit libx265), deshalb hier zusätzlich ffmpeg – nur in dieser
# Stufe, nicht im Endimage. Ein Build mit roten Tests wird kein Image.
FROM runtime-base AS test
RUN apt-get update \
 && apt-get install -y --no-install-recommends ffmpeg \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH \
    CGO_ENABLED=0 GOFLAGS=-buildvcs=false GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomod
WORKDIR /src
COPY --from=build /src ./
RUN go test ./... && touch /tests-passed

# 4. Endgültiges Image (letzte Stufe = Vorgabeziel).
FROM runtime-base
RUN useradd --system --uid 10001 --no-create-home photohub \
 && mkdir -p /data /media \
 && chown photohub /data
# Erzwingt, dass die Tests-Stufe durchlaufen wurde (BuildKit baut sonst nur, was gebraucht wird).
COPY --from=test /tests-passed /tmp/tests-passed
COPY --from=build /out/photohub /usr/local/bin/photohub
USER photohub
EXPOSE 8080
VOLUME ["/data"]
# Der Server prüft sich selbst (Unterbefehl 'healthcheck', liest PH_PORT).
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD ["/usr/local/bin/photohub","healthcheck"]
ENTRYPOINT ["/usr/local/bin/photohub"]
