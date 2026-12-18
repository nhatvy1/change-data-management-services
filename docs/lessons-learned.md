# Lessons Learned & Known Limitations

## Lessons

- **Deduplication belongs in one shared pipeline.** Keeping identity, hash and transaction logic out of the three
  adapters made cross-channel behavior consistent and easy to test.
- **Database constraints are the final referee.** An advisory lock makes version comparisons predictable, but the
  unique `(product_id, version)` constraint is what guarantees the invariant even if future code changes.
- **Hash canonicalization matters across formats.** Excel loses subtleties like timestamp precision and numeric
  formatting; normalizing to UTC seconds and fixed 2-decimal price strings made hashes identical across channels.
- **A cursor needs an overlap policy.** Inclusive watermarks intentionally re-fetch the boundary row; dedup turns
  that into harmless duplicates instead of lost updates.
- **Demo observability is part of the product.** Showing `accepted / duplicate / stale / conflict / rejected`
  per attempt and per Excel row makes exactly-once behavior visible in interviews, not just in logs.
- **Failure injection should be one click.** Emulator fault modes let the demo show retry/backoff and recovery
  without editing code or stopping containers.

## Limitations / next steps

1. No spike-load benchmark or percentile report yet; concurrency is demonstrated with 10 UI webhooks and a
   24-goroutine integration test.
2. No automated process crash or database-outage test; graceful behavior relies on per-record transactions and
   the documented error paths.
3. Runtime polling config and emulator data are in memory and reset on restart.
4. Polling processes each fetched product sequentially; batching/worker pool would be the next optimization.
5. Excel parsing/import holds the uploaded file in memory and processes rows sequentially (limits: 10 MiB/10k rows).
6. Webhook authentication, signing, and payload versioning are undefined in the original spec and not implemented.
7. Full Docker image build could not be completed in the sandbox because BuildKit's registry metadata proxy timed
   out; Dockerfiles and `compose.yaml` are provided and config-validated, and local Go/Node builds pass.
