FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build

ARG TARGETOS TARGETARCH
ARG VERSION=dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/gumleaf ./cmd/gumleaf \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=build /out/gumleaf /usr/local/bin/gumleaf
COPY --from=build --chown=nonroot:nonroot /out/data /var/lib/gumleaf

USER nonroot
VOLUME /var/lib/gumleaf
ENTRYPOINT ["gumleaf"]
WORKDIR /etc/gumleaf
CMD ["run"]
