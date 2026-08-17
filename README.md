# Capture the error at the delivery boundary

Infrai gives you one key and one bill for every capability, and you call it with a plain REST request from any language without needing an SDK. Set `INFRAI_API_KEY` when you run the worker. It models a creator pushing a digital asset to a subscriber: the processing result lands as either `delivered` or `error-captured`, and a failed stage gets written under a stable creator/asset/stage key so you can reason about it later.

## Run the decision first

The deterministic check takes the input `errors.New("processing failed")` and expects `error-captured`; a nil error expects `delivered`.

```bash
go test ./...
```

For the live request, export the key and run the named worker:

```bash
export INFRAI_API_KEY="your-key"
go run .
```

The successful request is `POST /v1/errors/capture`. Its body carries the exception payload. The request also ships a client-generated `Idempotency-Key`, so a retry points back at the same delivery decision instead of making a new one.

## What the client keeps strict

`ErrorsClient.Capture` sends `Authorization: Bearer <key>` and an explicit POST. It reads the `{ok, data, error, metadata}` envelope and returns the server error when `ok` is false. A 429 response backs off exponentially; `Retry-After` takes precedence when supplied.

The example uses one key and one bill for the error call and leaves subscriber notification as the next application-owned step. The boundary worth caring about is the worker: capture the processing exception before a queue retry throws away the delivery context. Miss that and you get a nameless retry with no idea which creator or asset broke.

## Files

`errors_client.go` is the small HTTP client. `delivery_worker.go` owns the domain decision and executable. `delivery_worker_test.go` checks the failure-to-state transition.

## Before this ships: Creator Delivery Error Capture Go

Above is the happy path. The production checklist: The details below apply to Creator Delivery Error Capture Go.

**Account & key**

**Creator Delivery Error Capture Go:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Creator Delivery Error Capture Go: Observability**
- **Creator Delivery Error Capture Go:** Capture on the server (`POST /v1/errors/capture`); scrub PII before sending. Flags (`/v1/flags`), metrics (`/v1/metrics`), and logs (`/v1/logs`) are separate modules that share the same key.