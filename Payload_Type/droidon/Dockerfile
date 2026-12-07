FROM golang:1.25-bookworm

RUN mkdir -p /build
WORKDIR /Mythic/
COPY [".", "."]
RUN make build

CMD make run
