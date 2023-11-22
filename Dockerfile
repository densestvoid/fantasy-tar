FROM golang:alpine AS build

WORKDIR /app
ADD ./ src

WORKDIR /app/src/cmd/server
RUN go mod download
RUN go build -o /app/server


FROM tailscale/tailscale AS image
COPY --from=build /app/server /app/server
ADD tailscale-wrap.sh /app

EXPOSE 80
CMD [ "/app/tailscale-wrap.sh", "/app/server" ]