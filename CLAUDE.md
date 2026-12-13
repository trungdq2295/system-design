# System Design Repository

Personal system-design study repo. Each top-level folder is one system, implemented for
educational purposes (Java/Spring Boot for older systems, Go for newer ones). `Note/` holds
standalone theory notes (`.txt`) that are not tied to any single system.

## Repository conventions

Every system folder MUST contain:

| File | Purpose |
|---|---|
| `requirement.txt` | Raw design notes: functional + non-functional requirements, tradeoffs, open discussion. Free-form, written while thinking through the problem. |
| `README.md` | Polished summary that follows the standard template below. |
| `system.png` | Architecture diagram, referenced from the README. |

When adding a new system, create all three, then add a link to it under **List Systems**
in the root `README.md`.

## Standard README template

Every system `README.md` follows this shape. Keep the section names and order — the
Table of contents anchors depend on them. Sections that don't apply yet get
`To be Updated` rather than being deleted.

```markdown
## Table of contents
* [General info](#general-info)
* [Technologies](#technologies)
* [System Design](#system-design)
* [Set up](#set-up)
* [API Endpoint](#api-endpoint)
* [Testing Solution](#testing-solution)

## General info
**<System Name>**

A system aims to <one-line purpose>

## Technologies
* Java 17
* Springboot 3.1.10
* <other tech, one per line>

## System Design
![System Design](system.png)

## Set up
* <how to run it, usually docker-compose>

## API Endpoint
|Endpoint|Method|Description|
|---|---|---|
|/v1/example|GET|What it does|

## Testing Solution
* Unit Test - JUnit 5
* Integration Test - JUnit 5 and TestContainers
* Load Test - JMeter
```

Notes on the template:

- The System Design image uses a **relative path** (`system.png`), so it renders on
  GitHub, in local editors, and on any branch or fork. Do not use a
  `github.com/.../blob/main/...` URL — that serves HTML, so GitHub's image proxy shows a
  broken image. If an absolute URL is ever needed, use `raw.githubusercontent.com`.
- Extra sections are allowed for systems with more depth (see `twitch-system`, which adds
  *End-to-end flow*, *Project Layout*, and *Notes / Deviations*). Add them to the Table of
  contents and keep them after the core sections; never drop a core section to make room.
- Systems that are diagram-only may use the short form: Table of contents with just
  *General info* and *System design*, plus those two sections.
- For Go systems, the Technologies list starts with `* Go 1.24` instead of the Java and
  Spring Boot lines, and Testing Solution lists the Go tools actually used (`go test`,
  Testify, etc.).

## Go systems

New systems are written in Go unless stated otherwise. Their goal is to verify a design
approach, not to be production-ready, so keep them small and lightweight.

- One Go module per service, module path `github.com/trungdq2295/<service-name>`, Go 1.24
  (matches `twitch-system`).
- Simple clean architecture inside each service:

  ```
  <service>/
    cmd/<service>/main.go    # wiring only: config, dependencies, start server
    internal/domain/         # entities and repository/publisher interfaces, no imports of adapters
    internal/usecase/        # business logic, depends on domain interfaces only
    internal/adapter/        # http handlers, postgres/redis implementations of domain interfaces
    Dockerfile
  ```

  Dependencies point inward: adapter imports usecase and domain, usecase imports domain,
  domain imports nothing internal. Do not add extra layers (DTO mappers, service
  registries, generic repositories) unless a system needs them.
- Prefer the standard library (`net/http` with Go 1.22+ routing patterns, `log/slog`)
  and few dependencies. Run everything with one `docker-compose.yml` at the system root.

## Requirement notes convention

`requirement.txt` is a thinking document, not a spec. The usual shape:

```
Design <System>
Functional Requirement
1/ ...
Non-Function Requirement
1/ ...
Open discussion
1/ ...
```

Tradeoffs are written inline with `->` for consequences and `+`/`-` for options. Keep it
raw — it records the reasoning, and the README records the outcome.

## Current gaps

- Missing `requirement.txt`: `proximity-system`, `url-shortener-system`, `youtube-system`,
  `consistent-hashing`, `locker-service`.
- Missing `README.md`: `rate-limiter`, `consistent-hashing`, `locker-service`.
- Missing `system.png`: `rate-limiter`, `consistent-hashing`, `locker-service`;
  `proximity-system` names its diagram `proximity.png`.
- `consistent-hashing` is code + notes only (`ConsistentHashing.java`, `.txt`);
  `locker-service` holds screenshots only. Both still need the standard three files.
- Diagram-only folders holding just `img.png` (should be `system.png`, plus
  `requirement.txt` and `README.md`): `dropbox`, `instagram`, `leetcode`, `ticket-master`,
  `tinder`. `facebook-live-comment` is the same, with a Go implementation in progress.
