FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /currency-rate ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /currency-rate /currency-rate
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/currency-rate"]
