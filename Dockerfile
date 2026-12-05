FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/galaxy-taxi .

FROM alpine:3.22
RUN adduser -D -u 10001 app
USER 10001
COPY --from=build /out/galaxy-taxi /usr/local/bin/galaxy-taxi
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/galaxy-taxi"]
