# Imagen mínima: binario estático sobre distroless, sin shell ni usuario root.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cvssh . && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /cvssh /cvssh
# /data es del usuario nonroot para que pueda crear ahí la clave de host.
COPY --from=build --chown=65532:65532 /data /data
# Dentro del contenedor escucha en el 2222 (sin privilegios); se publica
# fuera en el 22: docker run -p 22:2222 -v cvssh:/data …
ENV CVSSH_HOST=0.0.0.0 \
    CVSSH_PUERTO=2222 \
    CVSSH_CLAVE=/data/hostkey_ed25519
VOLUME ["/data"]
EXPOSE 2222
ENTRYPOINT ["/cvssh"]
