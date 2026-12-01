# Zone data is compiled into the binary. CA certificates are for the HTTPS calendar fetch.
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/flight-tracker ./cmd/flight-tracker

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 65532 app
COPY --from=build /out/flight-tracker /usr/local/bin/flight-tracker
USER 65532
EXPOSE 8080
ENV FLIGHT_TRACKER_ADDR=:8080
ENTRYPOINT ["flight-tracker"]
