FROM alpine:3.9
RUN apk update && apk add --no-cache ca-certificates
RUN mkdir /app
COPY . /app
WORKDIR /app
EXPOSE 7070
ENTRYPOINT [ "/app/cmd/book-keeper-node/book-keeper-node", "-prod" ]
