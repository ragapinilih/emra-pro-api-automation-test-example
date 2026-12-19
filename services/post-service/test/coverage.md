# Coverage: post-service

Written by the api-test-design script. Do not edit.

| Rule | Statement | Test cases |
|---|---|---|
| PST-R01 | Post text must have 1 to 280 characters after leading and trailing whitespace is removed; an emoji such as 😀 counts as one character; text containing the NUL character is refused. A breach is refused with 400. | TC-PST-001, TC-PST-002, TC-PST-003, TC-PST-004, TC-PST-005, TC-PST-006, TC-PST-007, TC-PST-008 |
| PST-R02 | Post text that is only whitespace is refused with 400. | TC-PST-009, TC-PST-010 |
| PST-R03 | Creating a post as an active user succeeds; as a suspended user it is refused with 403; as a user unknown to user-service it is refused with 401. | TC-PST-011, TC-PST-012, TC-PST-013 |
| PST-R04 | Deleting a post as anyone other than its author is refused with 403. | TC-PST-014, TC-PST-015 |
| PST-R05 | Liking is idempotent: liking a post already liked by the user, or removing a like that is not there, succeeds (204) and changes nothing. | TC-PST-016, TC-PST-017, TC-PST-018, TC-PST-019 |
| PST-R06 | The timeline contains the user's own posts and the posts of the users they follow, and no others, ordered newest first. | TC-PST-020, TC-PST-021, TC-PST-022 |
| PST-R07 | The timeline is paginated with a cursor; limit accepts 1 to 50 and defaults to 20, other values are refused with 400; consecutive pages never share a post, even when a new post is created between the requests. | TC-PST-023, TC-PST-024, TC-PST-025, TC-PST-026, TC-PST-027, TC-PST-028, TC-PST-029 |
| PST-R08 | When user-service is unavailable, createPost and getTimeline return 503, and createPost stores no post. Unavailable means any answer other than 200 or 404: a 5xx, no answer within 2 seconds, a refused connection, or a body that does not match the user-service contract. | TC-PST-030, TC-PST-031 |
| PST-R09 | Every operation except the moderation callback refuses a request without an X-User-Id header with 401; the callback does not require X-User-Id. | TC-PST-032, TC-PST-033, TC-PST-034, TC-PST-035, TC-PST-036, TC-PST-037, TC-PST-038, TC-PST-039 |
| PST-R10 | Any user can report a post and gets 202 with a report ID; the post stays visible (readable and on timelines) until a moderation result arrives. | TC-PST-040, TC-PST-041, TC-PST-042 |
| PST-R11 | When moderation-service is unavailable, reporting a post returns 503. | TC-PST-043 |
| PST-R12 | A moderation callback without a valid X-Signature is refused with 401, and the signature is checked before anything else (so an unsigned malformed or unknown-report callback still gets 401). | TC-PST-044, TC-PST-045, TC-PST-046, TC-PST-047, TC-PST-048, TC-PST-049 |
| PST-R13 | After a rejected result the post is treated as not existing (404) and leaves the timeline; after an approved result nothing changes for readers. | TC-PST-039, TC-PST-050, TC-PST-051, TC-PST-052, TC-PST-053, TC-PST-054 |
| PST-R14 | Repeating an identical callback succeeds (204) and changes nothing. | TC-PST-055, TC-PST-056 |
| PST-R15 | The first result for a report is final; a callback with a different result for the same report is refused with 409 and does not change the outcome. | TC-PST-057, TC-PST-058 |
| PST-R16 | A correctly signed callback for a report that does not exist is refused with 404. | TC-PST-059 |
| PST-C01 | Creating a post without the text field is refused with 400. | TC-PST-060 |
| PST-C02 | Creating a post with a field other than text is refused with 400. | TC-PST-061 |
| PST-C03 | A successful createPost returns 201 with a Post holding exactly id (uuid), authorId, text, likeCount (>= 0) and createdAt (date-time). | TC-PST-011, TC-PST-062 |
| PST-C04 | Getting a post that does not exist returns 404. | TC-PST-063 |
| PST-C05 | Deleting a post that does not exist returns 404. | TC-PST-064 |
| PST-C06 | Liking a post that does not exist returns 404. | TC-PST-065 |
| PST-C07 | Removing a like from a post that does not exist returns 404. | TC-PST-066 |
| PST-C08 | Reporting a post that does not exist returns 404. | TC-PST-067 |
| PST-C09 | A successful report returns 202 with a body holding exactly reportId (uuid). | TC-PST-040 |
| PST-C10 | A signed callback missing reportId or result is refused with 400. | TC-PST-068, TC-PST-069 |
| PST-C11 | A signed callback whose result is not approved or rejected is refused with 400. | TC-PST-070 |
| PST-C12 | A signed callback with a field other than reportId and result is refused with 400. | TC-PST-071 |
| PST-C13 | The last page of the timeline has no nextCursor; earlier pages have one. | TC-PST-072 |
| PST-C14 | Every error response has a JSON body holding exactly code and message, with code taken from the documented enum. | TC-PST-001, TC-PST-012, TC-PST-015, TC-PST-023, TC-PST-030, TC-PST-033, TC-PST-035, TC-PST-036, TC-PST-037, TC-PST-043, TC-PST-044, TC-PST-057, TC-PST-063, TC-PST-064, TC-PST-068 |
