# Coverage: post-service

Written by the api-test-design script. Do not edit.

| Rule | Statement | Test cases |
|---|---|---|
| PST-R01 | Post text must have 1 to 280 characters after leading and trailing whitespace is removed; otherwise 400. An emoji such as 😀 counts as one character. Text containing the NUL character is refused with 400. The post is stored and returned with the trimmed text. | TC-PST-002, TC-PST-003, TC-PST-004, TC-PST-005, TC-PST-006, TC-PST-007, TC-PST-008, TC-PST-009, TC-PST-010 |
| PST-R02 | Text that is only whitespace is refused with 400. | TC-PST-011 |
| PST-R03 | Only an active user can create a post. A suspended user is refused with 403. A user unknown to user-service is refused with 401. | TC-PST-001, TC-PST-014, TC-PST-015 |
| PST-R04 | A user who is not the author of a post cannot delete it and gets 403. | TC-PST-030, TC-PST-031 |
| PST-R05 | Liking a post the user already likes returns 204 and does not change the like count. Removing a like that is not there returns 204 and changes nothing. | TC-PST-033, TC-PST-034, TC-PST-035, TC-PST-036, TC-PST-037 |
| PST-R06 | The timeline contains the user's own posts and the posts of the users they follow, and no others, ordered newest first. | TC-PST-038, TC-PST-039 |
| PST-R07 | The timeline is paginated with a cursor. limit must be 1 to 50, otherwise 400; without limit a page holds at most 20 posts. Consecutive pages never share a post, even if a new post is created between the requests. | TC-PST-040, TC-PST-041, TC-PST-042, TC-PST-043, TC-PST-044, TC-PST-046, TC-PST-047 |
| PST-R08 | If user-service is unavailable, creating a post returns 503 and stores no post, and reading the timeline returns 503. | TC-PST-016, TC-PST-048 |
| PST-R09 | A request without an X-User-Id header is refused with 401, on every operation except the moderation callback. | TC-PST-017, TC-PST-018, TC-PST-019, TC-PST-020, TC-PST-021, TC-PST-022, TC-PST-023 |
| PST-R16 | Any user can report a post and gets 202 with a report ID. The post stays visible (readable and on timelines) until a moderation result arrives. | TC-PST-049, TC-PST-050, TC-PST-051 |
| PST-R17 | If moderation-service is unavailable, reporting a post returns 503. | TC-PST-052 |
| PST-R18 | A moderation callback without a valid X-Signature (sha256= followed by the hex HMAC-SHA256 of the raw body with the shared secret) is refused with 401. The signature is checked before anything else, so an unsigned or wrongly signed request gets 401 even if its body is invalid or names an unknown report. | TC-PST-053, TC-PST-054, TC-PST-055, TC-PST-056, TC-PST-057, TC-PST-058, TC-PST-059 |
| PST-R19 | After the result rejected, the post is treated as not existing (404 on getPost, likePost, unlikePost, deletePost and reportPost) and it is no longer on any timeline. After the result approved, the post reads exactly as before. | TC-PST-064, TC-PST-065, TC-PST-066, TC-PST-067, TC-PST-068, TC-PST-069, TC-PST-070, TC-PST-071 |
| PST-R20 | Sending the same callback again returns 204 and changes nothing. | TC-PST-072, TC-PST-073 |
| PST-R21 | Once a report has a result, a callback with a different result for the same report is refused with 409 and the first result stays in effect. | TC-PST-074, TC-PST-075 |
| PST-R22 | A correctly signed callback for a report ID that does not exist is refused with 404. | TC-PST-076 |
| PST-C01 | Creating a post without the text field is refused with 400. | TC-PST-012 |
| PST-C02 | Creating a post with a field other than text is refused with 400. | TC-PST-013 |
| PST-C03 | A postId that names no post returns 404. | TC-PST-025, TC-PST-026, TC-PST-027, TC-PST-028, TC-PST-029, TC-PST-032 |
| PST-C04 | A created or returned post has exactly id (a UUID), authorId, text (1 to 280 characters), likeCount (an integer of at least 0) and createdAt (a date-time), and no other field. | TC-PST-001, TC-PST-024, TC-PST-038 |
| PST-C05 | A timeline page has items and, optionally, nextCursor, and no other field. | TC-PST-038 |
| PST-C06 | The last page of the timeline has no nextCursor. | TC-PST-047 |
| PST-C07 | A limit that is not an integer is refused with 400. | TC-PST-045 |
| PST-C08 | The report response has exactly reportId, a UUID, and no other field. | TC-PST-049 |
| PST-C09 | A signed callback without reportId or without result is refused with 400. | TC-PST-060, TC-PST-061 |
| PST-C10 | A signed callback whose result is neither approved nor rejected is refused with 400. | TC-PST-062 |
| PST-C11 | A signed callback with a field other than reportId and result is refused with 400. | TC-PST-063 |
| PST-C12 | Every error response (400, 401, 403, 404, 409, 503) has a body with exactly code, from the documented list, and message. | TC-PST-004, TC-PST-014, TC-PST-015, TC-PST-016, TC-PST-017, TC-PST-025, TC-PST-031, TC-PST-043, TC-PST-048, TC-PST-052, TC-PST-054, TC-PST-060, TC-PST-074, TC-PST-076 |
