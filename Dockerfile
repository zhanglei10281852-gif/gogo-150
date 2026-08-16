# Build stage: pinned Go toolchain, no network needed beyond the base image.
FROM golang:1.22 AS build
WORKDIR /src

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shelfmark ./cmd/shelfmark

# Runtime stage: nothing but the static binary.
FROM scratch
COPY --from=build /out/shelfmark /shelfmark
USER 65532:65532
ENTRYPOINT ["/shelfmark"]
CMD ["shelves"]
