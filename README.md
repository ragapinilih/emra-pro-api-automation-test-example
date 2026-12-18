# Emra Pro: AI-assisted API testing demo

A small Twitter-like backend that shows how AI can turn a contract and
requirements into reviewed, repeatable API tests.

`post-service` is real. `user-service` and `moderation-service` exist only as
contracts, and Microcks answers in their place, so nobody has to run or wait for
them.

```
services/
├── post-service/
│   ├── docs/                # openapi.yaml and requirements.md
│   ├── cmd/, internal/      # Go code
│   ├── migrations/
│   ├── test/                # written by the skills
│   ├── Dockerfile
│   └── docker-compose.yml   # service + database + mocked services
├── user-service/docs/       # contract only, with the mock's example data
└── moderation-service/docs/ # contract only, includes the callback it sends
.claude/skills/              # the test generation pipeline
.github/workflows/pr.yml
```

## Run it

Needs Docker, Go 1.26, Make and [uv](https://docs.astral.sh/uv/).

```
make up      # service on :8081, Microcks UI on :8585
make logs
make down    # stops everything and deletes the demo data
```

Run `make down` before `make up` whenever you switch branches. Migrations run only
when the database is created, so an old one may not fit the new code.

```
curl -i localhost:8081/posts -H 'X-User-Id: usr-alice' -d '{"text":"Hello"}'
curl -i localhost:8081/posts -H 'X-User-Id: usr-suspended' -d '{"text":"Hello"}'
curl -i localhost:8081/timeline -H 'X-User-Id: usr-alice'
```

Users the mock knows:

| User | Behaviour |
|---|---|
| `usr-alice` | active, follows `usr-bob` |
| `usr-bob`, `usr-theo` | active, follow nobody |
| `usr-tina` | active, follows `usr-theo` |
| `usr-suspended` | suspended |
| `usr-missing` | user-service answers 404 |
| `usr-broken` | user-service answers 500 |

Any other ID is unknown to the mock, which answers 400. `post-service` then
returns 503.

## The callback

Reporting a post starts a check that finishes later:

1. `POST /posts/{id}/report` asks `moderation-service` for a check and returns a
   `reportId`.
2. `moderation-service` later calls `POST /callbacks/moderation` with the result,
   signed with a shared secret.
3. `rejected` hides the post. `approved` leaves it visible.

The mock accepts the check but sends no callback. The tests send it themselves,
so they never wait for it and can also send wrong, repeated and conflicting ones.
By hand, with a `reportId` from step 1:

```
BODY='{"reportId":"<reportId>","result":"rejected"}'
SIG=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac demo-secret | sed 's/.* //')
curl -i localhost:8081/callbacks/moderation -H "X-Signature: sha256=$SIG" -d "$BODY"
```

## Generate the tests

In Claude Code, run one stage at a time:

| Step | Command | Result in `services/post-service/test/` |
|---|---|---|
| 1 | `/api-test-basis services/post-service` | `test-basis.yaml` |
| 2 | `/api-test-design services/post-service` | `test-cases.yaml`, `coverage.md` |
| Review | A person sets `review.status: approved` and `review.by` | |
| 3 | `/api-test-automate services/post-service` | `api/*_test.go` |
| 4 | `/api-test-report services/post-service` | `report.html` |

Each stage ends with a script that checks the result. After step 3, no AI is
needed: `make validate` and `make api-test` do the same work locally and in CI.
On GitHub, a comment on the PR shows the result and links to the HTML report.

To show a test catching a bug, change `MaxTextLength` in
`services/post-service/internal/posts/posts.go` to 300, then run `make up` and
`make api-test`.
