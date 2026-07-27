# Currency Rate API

A production-minded Go HTTP API for converting ISO 4217 currencies with the latest rate available from [Frankfurter](https://frankfurter.dev/). It uses a live provider request for every conversion—there is deliberately no application rate cache—then returns the provider's effective rate date.

Frankfurter is free, requires no API key, aggregates central-bank data, and covers 201 currencies. These are reference exchange rates, generally refreshed on business days; they are not real-time executable bank or card rates.

## Architecture

```mermaid
flowchart LR
  Client --> HTTP[HTTP transport]
  HTTP --> App[Conversion service]
  App --> Provider[Rate provider port]
  Provider --> Primary[Frankfurter primary]
  Primary -. transient failure .-> Fallback[Optional compatible fallback]
```

## Run

```sh
go run ./cmd/api
curl 'http://localhost:8080/v1/convert?amount=100.25&from=USD&to=EUR'
curl 'http://localhost:8080/v1/convert?amount=100.25&from=USD&to=EUR&date=2025-12-31'
curl 'http://localhost:8080/v1/convert/batch?amount=100.25&from=USD&to=EUR,GBP,JPY'
curl 'http://localhost:8080/v1/currencies'
```

`HTTP_ADDR` defaults to `:8080`. `RATES_PROVIDER_URL` may be set for a self-hosted Frankfurter instance or integration tests.

Copy `.env.example` to configure the service. `RATES_FALLBACK_PROVIDER_URL` optionally supplies a compatible backup endpoint.

### Docker

```sh
docker compose up --build
curl 'http://localhost:8080/readyz'
```

## API

`GET /v1/convert?amount={decimal}&from={ISO4217}&to={ISO4217}`

Amounts and rates are represented as JSON strings, avoiding binary floating-point rounding. A successful response includes the exact `rate_date` supplied by the rate provider and the time this API retrieved it.

Append `&date=YYYY-MM-DD` to request a historical conversion. Rates on weekends and public holidays resolve to the provider's latest available rate on or before that date.

`GET /v1/convert/batch?amount={decimal}&from={ISO4217}&to={ISO4217,...}` converts to one to 50 comma-separated target currencies concurrently. Each target has its own result or error, so an unsupported pair does not discard successful conversions.

`GET /v1/currencies` lists all currently supported currencies from the provider.

`GET /healthz` is a liveness check.

`GET /readyz` is a readiness check. `GET /metrics` exposes dependency-free Prometheus text metrics. Every response includes an `X-Request-ID` header.

`GET /openapi.yaml` serves the OpenAPI 3.1 contract for client generation and interactive documentation.

## Reliability boundaries

The outbound client has an eight-second deadline, bounded response reads, context propagation, and retries for transient network and 5xx failures. Invalid or unsupported currency pairs return `422`; malformed input returns `400`; upstream outages return `502`.

## Development

```sh
go test -race ./...
go vet ./...
```

GitHub Actions runs these checks on pushes and pull requests.
