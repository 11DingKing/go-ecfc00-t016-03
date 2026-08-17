# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26 AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /pecms ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /pecms /pecms
EXPOSE 49480
USER nonroot:nonroot
ENTRYPOINT ["/pecms"]
