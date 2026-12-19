# post-service requirements

Rules the OpenAPI contract cannot fully express. Each rule has a stable ID, and
every API test names the rule it covers.

| ID | Rule | Result when broken |
|---|---|---|
| PST-R01 | Post text has 1 to 280 characters. Leading and trailing whitespace is removed first. An emoji such as 😀 counts as one character. The NUL character is not allowed. | 400 |
| PST-R02 | Text that is only whitespace is rejected. | 400 |
| PST-R03 | Only an active user can create a post. A suspended user is refused. An unknown user is not authenticated. | 403 / 401 |
| PST-R04 | Only the author can delete a post. | 403 |
| PST-R05 | A user can like a post once. Liking again, or removing a like that is not there, succeeds and changes nothing. | n/a |
| PST-R06 | The timeline shows the user's own posts and those of the users they follow, newest first. | n/a |
| PST-R07 | The timeline is paginated with a cursor. `limit` is 1 to 50, default 20. Pages never overlap, even if a new post arrives between requests. | 400 |
| PST-R08 | If user-service is unavailable, creating a post or reading the timeline returns 503. No post is stored. Unavailable means any answer other than 200 or 404: a 5xx, no answer within 2 seconds, a refused connection, or a body that does not match the contract. | 503 |
| PST-R09 | Every request needs an `X-User-Id` header, except the moderation callback, which is signed instead. | 401 |
| PST-R10 | Any user can report a post. post-service asks moderation-service to check it and returns a report ID. The post stays visible until the result arrives. | n/a |
| PST-R11 | If moderation-service is unavailable, reporting a post returns 503. | 503 |
| PST-R12 | moderation-service sends the result later, as a callback. The callback must carry a valid signature, which is checked before anything else. | 401 |
| PST-R13 | The result `rejected` hides the post: it is treated like a post that does not exist, and it leaves the timeline. The result `approved` changes nothing for readers. | n/a |
| PST-R14 | moderation-service may send the same callback more than once. A repeat succeeds and changes nothing. | n/a |
| PST-R15 | The first result for a report is final. A different result for the same report is refused. | 409 |
| PST-R16 | A callback for a report that does not exist is refused. | 404 |

## Scope notes

- `X-User-Id` stands in for real authentication, to keep the demo small. In
  production, a gateway would set it after checking a token.
- The signature is in the `X-Signature` header: `sha256=` followed by the
  HMAC-SHA256 of the raw request body in hex, using a secret that both services
  share. In the test environment the secret is `demo-secret`.
- Liking, unliking, reading, deleting and reporting a post do not call
  user-service.
