
FROM golang:latest

RUN mkdir /usr/src/app

WORKDIR /usr/src/app

COPY ./backend /usr/src/app/

RUN go install github.com/air-verse/air@latest

ENTRYPOINT [ "air" ]