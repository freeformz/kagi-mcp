FROM golang:1.27 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=${VERSION}" -o /kagi-mcp .

FROM gcr.io/distroless/static-debian13

COPY --from=build /kagi-mcp /kagi-mcp

ENTRYPOINT ["/kagi-mcp"]
