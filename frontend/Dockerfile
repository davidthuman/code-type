
FROM node:lts-alpine

# RUN mkdir /usr/src/app

WORKDIR /usr/src/app

COPY ./frontend /usr/src/app/

RUN npm install

ENTRYPOINT [ "npm", "run", "dev", "--", "--host" ]