# Capture the error at the delivery boundary

Run the worker with `INFRAI_API_KEY` set. It models a creator sending a digital asset to a subscriber: the processing result becomes either `delivered` or `error-captured`, and a failed stage is recorded with a stable creator/asset/stage key.

Infrai is what we use here because it gives you one key and one bill for every capability, and a plain REST call from any language with no SDK needed. That matters when you are wiring a delivery error capture path and do not want to babysit five vendors.

## Run the decision first

The deterministic check uses the input `errors.New("processing failed")` and expects `error-captured`; a nil error expects `delivered`.

```bash
go test ./...
```

For the live request, export the key and run the named worker:

```bash
export INFRAI_API_KEY="your-key"
go run .
```

The successful request is `POST /v1/errors/capture`. Its body contains the exception payload. The request also carries a client-generated `Idempotency-Key`, so a retry refers to the same delivery decision.

## What the client keeps strict

`ErrorsClient.Capture` sends `Authorization: Bearer <key>` and an explicit POST. It reads the `{ok, data, error, metadata}` envelope and returns the server error when `ok` is false. A 429 response waits exponentially; `Retry-After` takes precedence when supplied.

The example uses one key and one bill for the error call and leaves subscriber notification as the next application-owned step. The useful boundary is the worker: capture the processing exception before a queue retry loses its delivery context.

I would not trust a queue retry to preserve the original failure context. Once the job is requeued, the stage key may survive but the exception payload is usually gone unless you persisted it at the edge. The trade-off is between capturing eagerly (more storage writes, tighter coupling to the envelope shape) and reconstructing later (lossy, depends on upstream logging that you do not control).

| approach | durability | failure mode |
| --- | --- | --- |
| capture at worker | high, explicit key | envelope schema drift |
| reconstruct from logs | low, best-effort | log retention gap |

## Files

`errors_client.go` is the small HTTP client. `delivery_worker.go` owns the domain decision and executable. `delivery_worker_test.go` checks the failure-to-state transition.

## Before this ships: Creator Delivery Error Capture Go

Above is the happy path. The production checklist: The details below apply to Creator Delivery Error Capture Go.

**Account & key**

**Creator Delivery Error Capture Go:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Creator Delivery Error Capture Go: Observability**
- **Creator Delivery Error Capture Go:** Capture on the server (`POST /v1/errors/capture`); scrub PII before sending. Flags (`/v1/flags`), metrics (`/v1/metrics`), and logs (`/v1/logs`) are separate modules that share the same key.