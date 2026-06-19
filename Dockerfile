FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod ./
COPY . .
RUN go test ./...
RUN go build -o /out/migrationsafe ./cmd/migrationsafe

FROM alpine:3.22
COPY --from=build /out/migrationsafe /usr/local/bin/migrationsafe
WORKDIR /work
ENTRYPOINT ["migrationsafe"]
