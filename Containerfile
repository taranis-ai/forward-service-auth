FROM golang:1.26.1-bookworm AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/forward-service-auth .

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/forward-service-auth /forward-service-auth

EXPOSE 8080

ENTRYPOINT ["/forward-service-auth"]
