## Table of contents
* [General info](#general-info)
* [Technologies](#technologies)
* [System Design](#system-design)
* [Set up](#set-up)
* [API Endpoint](#api-endpoint)
* [Testing Solution](#testing-solution)
* [Project Layout](#project-layout)
* [Notes / Deviations](#notes--deviations)

## General info
**Facebook Live Comment**

A system aims to broadcast comments on a live video to every viewer in near real time.

The goal of this implementation is to verify the broadcast design, not to be production ready:
the comment service saves a comment and publishes it to a Redis channel per video, and every
realtime instance holding viewers of that video pushes it to them over SSE.

```
client ──POST comment──▶ nginx ──▶ comment-service ──save──▶ Postgres
                                         │
                                         └──PUBLISH comments:{videoId}──▶ Redis
                                                                           │ SUBSCRIBE (only videos with local viewers)
client ◀──────SSE────── nginx ◀── realtime-1 / realtime-2 ◀────────────────┘
          (hash videoId)
```

| Service | Role | Port (host) |
|---|---|---|
| `nginx` | gateway, routes streams by consistent hash of `videoId` | 8090 |
| `comment-service` | post and list comments, publishes to Redis | via nginx |
| `realtime-1`, `realtime-2` | SSE connections, subscribe per video | 8091, 8092 |
| `postgres` | comments table | internal |
| `redis` | pub/sub | internal |

## Technologies
* Go 1.24 (`net/http`, `log/slog`)
* pgx + PostgreSQL 16
* go-redis + Redis 7 Pub/Sub
* Server-Sent Events
* nginx
* Docker / Docker Compose

## System Design
![System Design](system.png)

The diagram compares two approaches. This implementation uses **Approach 2 (pub/sub)**, with
Redis Pub/Sub and one channel per video, combined with routing viewers by `videoId`. See
`requirement.txt` for the tradeoffs.

## Set up
```bash
cd facebook-live-comment
docker compose up -d --build
./verify.sh
```

Open **http://localhost:8090** for the playground UI: each panel is a viewer connected to
`realtime-1`, `realtime-2`, or through the gateway. Post in one panel and it shows up in the
others. Disconnect a panel, post from another, then reconnect: the missed comments are replayed
(dashed outline).

Or try it by hand with two terminals:
```bash
# terminal 1: watch a video
curl -N http://localhost:8090/v1/videos/v1/comments/stream

# terminal 2: post a comment
curl -X POST http://localhost:8090/v1/videos/v1/comments \
  -H 'Content-Type: application/json' -d '{"authorId":"u1","content":"hello"}'
```

Use `http://localhost:8091` or `:8092` instead of `:8090` to connect to a specific instance.
`docker compose logs -f realtime-1 realtime-2` shows when an instance subscribes and unsubscribes.

## API Endpoint
|Endpoint|Method|Description|
|---|---|---|
|/v1/videos/{videoId}/comments|POST|Post a comment. Body: `{"authorId":"u1","content":"hi"}`|
|/v1/videos/{videoId}/comments?after={id}&limit={n}|GET|Comments after an id, oldest first (max 100)|
|/v1/videos/{videoId}/comments/stream|GET|SSE stream of new comments. Send `Last-Event-ID` header (or `?lastEventId=`) to get missed comments on reconnect|

## Testing Solution
* `verify.sh`: end-to-end checks against the running stack
  1. a comment reaches viewers on both instances
  2. a comment for another video does not reach them
  3. a viewer reconnecting with `Last-Event-ID` gets what it missed, without duplicates
  4. nginx sends viewers of the same video to the same instance
  5. an instance subscribes to `comments:{videoId}` while it has viewers and unsubscribes after the last leaves

## Project Layout
```
facebook-live-comment/
  comment-service/
    cmd/comment-service/          wiring
    internal/domain/              Comment, repository and publisher interfaces
    internal/usecase/             post (save, then publish) and list
    internal/adapter/httpapi/     REST handlers
    internal/adapter/postgres/    repository
    internal/adapter/redispubsub/ publisher
  realtime-service/
    cmd/realtime-service/         wiring
    internal/domain/              Comment, subscriber and history interfaces
    internal/usecase/hub.go       videoId -> viewers map, subscribe on first viewer, fan-out
    internal/adapter/httpapi/     SSE handler, Last-Event-ID replay
    internal/adapter/redispubsub/ one Redis pub/sub connection per instance
    internal/adapter/commentapi/  client for missed comments
  docker-compose.yml, nginx.conf, init.sql, verify.sh
```

## Notes / Deviations
* Comment ids are a Postgres `bigserial`. At scale they would be Snowflake or ULID ids.
* A slow viewer has a 64-comment buffer; when full, it misses comments instead of slowing others.
* Not implemented: Approach 1 (ZooKeeper), auth, rate limiting, sampling comments for very hot videos.
