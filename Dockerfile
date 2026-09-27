FROM node:24-alpine AS admin-build

WORKDIR /src/web/admin

COPY web/admin/package*.json ./
RUN npm install

COPY web/admin ./
RUN npm run build

FROM golang:1.25-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/nebula-api ./cmd/api

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=build /out/nebula-api /app/nebula-api
COPY web /app/web
COPY --from=admin-build /src/web/admin/dist /app/web/admin/dist

EXPOSE 8080

ENTRYPOINT ["/app/nebula-api"]
