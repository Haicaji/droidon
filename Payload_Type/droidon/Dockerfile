FROM golang:1.25-bookworm

# garble backs the `garble` build parameter. Pinned: v0.18+ needs Go 1.27, this image is Go 1.25.
RUN go install mvdan.cc/garble@v0.15.0 && garble version

RUN mkdir -p /build
WORKDIR /Mythic/
COPY [".", "."]
RUN make build

CMD make run
