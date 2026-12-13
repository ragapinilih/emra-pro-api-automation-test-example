# Emra Pro: AI-assisted API testing demo

A small Twitter-like backend that shows how AI can turn a contract and
requirements into reviewed, repeatable API tests.

`post-service` is real. `user-service` exists only as a contract, and Microcks
answers in its place, so nobody has to run or wait for it.

```
services/
├── post-service/
│   ├── docs/                # openapi.yaml and requirements.md
│   ├── cmd/, internal/      # Go code
│   ├── migrations/
│   ├── test/                # written by the skills
│   ├── Dockerfile
│   └── docker-compose.yml   # service + database + mocked user-service
└── user-service/docs/       # the contract, with the mock's example data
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
