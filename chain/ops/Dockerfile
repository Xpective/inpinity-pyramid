# Candidate: supply independently reviewed digest-pinned images as build args.
# Build context must be a Git archive, not a local node home or working tree.
ARG GO_BUILD_IMAGE
ARG RUNTIME_IMAGE
FROM ${GO_BUILD_IMAGE} AS builder
WORKDIR /src/chain
COPY chain/ /src/chain/
ENV GOTOOLCHAIN=local CGO_ENABLED=0
RUN test "$(go env GOVERSION)" = "$(sed -n 's/^go /go/p' go.mod | head -n1)" && go mod download && go mod verify && go build -mod=readonly -trimpath -o /out/chaind ./cmd/chaind
FROM ${RUNTIME_IMAGE}
COPY --from=builder /out/chaind /usr/local/bin/chaind
USER 10001:10001
WORKDIR /node
ENTRYPOINT ["/usr/local/bin/chaind"]
CMD ["--help"]
