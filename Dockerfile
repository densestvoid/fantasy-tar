FROM golang

WORKDIR /app
ADD ./ src

WORKDIR /app/src/cmd/server
RUN go mod download
RUN go build -o /app/server

EXPOSE 80
CMD [ "/app/server" ]