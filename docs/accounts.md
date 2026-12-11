# Account synchronization

Use the `User` type already accepted by `Start`.

- `SyncUser(ctx, user)` applies one user's live assignments and removes that
  user's departed assignments.
- `SyncUsers(ctx, users)` replaces the managed snapshot. An explicit empty
  slice clears it. An admitted request still runs if its caller disconnects.
- `SyncUsersChunked(ctx, chunks)` streams a live delta. It does not update
  unlisted users or restart the execution.

For in-memory chunks, use `slices.Values`. A caller that reads chunks from
another source can supply an iterator and use its context for blocking work.

```go
chunks := []xraynode.UserChunk{
    {Index: 0, Users: changedUsers, Last: true},
}
info, err := client.SyncUsersChunked(ctx, slices.Values(chunks))
```

The node applies nothing until it validates the complete chunk sequence. A
failure after a live operation begins can be partial. A lost response from
an authoritative replacement is not proof of failure. Use `BaseInfo` to
observe the execution and do not immediately replay the replacement.
