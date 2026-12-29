FROM golang:1.27.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/stockflow-api ./cmd/api

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
COPY --from=build /out/stockflow-api /usr/local/bin/stockflow-api
USER nobody
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/stockflow-api"]
