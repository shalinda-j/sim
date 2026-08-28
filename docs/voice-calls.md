# Voice Call Gateway — Disabled

> **Production status:** Voice calling is not a production feature in this release.

The production build is SMS-only:

- the Go API does not register `/v1/calls` routes, listeners, or call-schema migrations;
- generated Swagger documentation does not advertise call endpoints;
- the Android app ignores FCM payloads containing `KEY_CALL_ID` and contains no call-placement implementation or `CALL_PHONE` permission;
- the web dashboard has no calls page, store, navigation item, or generated `/calls` route.

Requests to `/v1/calls` therefore return HTTP `404`.

## Why it is disabled

A safe cellular-call command protocol must handle process death, FCM redelivery, durable terminal-event delivery, concurrent commands, and exact SIM-to-owner authorization. An in-memory or local-only idempotency guard cannot guarantee that a physical call is placed at most once across those failures.

## Requirements before re-enabling

Voice calls must not be re-enabled until all of the following are implemented and independently reviewed:

1. A server-side durable command/outbox protocol with explicit command acknowledgement and terminal state.
2. An Android durable command inbox/outbox using Room and WorkManager, including process-restart recovery.
3. Owner-to-SIM authorization enforced by both API and Android boundaries.
4. Replay-safe behavior for duplicate, delayed, busy, and interrupted commands.
5. No remote global hangup capability.
6. Coarse states only; no unprovable answered state or talk-duration claim.
7. Physical dual-SIM Android testing with FCM redelivery, app termination, network loss, and device restart scenarios.
8. A separate security review and explicit production approval.

Dormant API implementation files may remain as development reference, but their routes, listeners, schema migration, and Swagger annotations are compile-time disabled in the production container.
