# cloud-go-api: multi-stage build, small runtime image.
# Build stage compiles a static binary; runtime is plain alpine.
FROM golang:1.21-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /cloud-go-api .

FROM alpine:3.19
RUN adduser -D -u 10001 appuser
COPY --from=build /cloud-go-api /usr/local/bin/cloud-go-api
USER appuser
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/cloud-go-api"]
