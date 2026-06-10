FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.22
RUN addgroup -g 10001 app && adduser -D -H -u 10001 -G app app
COPY --from=build /out/api /api
USER 10001:10001
EXPOSE 8000
ENTRYPOINT ["/api"]
