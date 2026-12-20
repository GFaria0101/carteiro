# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dispatcher ./cmd/dispatcher

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="carteiro-dispatcher" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/GFaria0101/carteiro"
COPY --from=build /out/dispatcher /dispatcher
ENV APP_VERSION=${VERSION}
EXPOSE 9102
HEALTHCHECK --interval=10s --timeout=4s --start-period=20s --retries=6 CMD ["/dispatcher", "healthcheck"]
# UID numérico do usuário nonroot da distroless: o Kubernetes verifica runAsNonRoot por ele
USER 65532:65532
ENTRYPOINT ["/dispatcher"]
