# Coverage: post-service

Written by the api-test-design script. Do not edit.

| Rule | Statement | Test cases |
|---|---|---|
| PST-R01 | Post text has 1 to 280 characters, counted after leading and trailing whitespace is removed. An emoji such as 😀 counts as one character. Text that is too long or contains the NUL character is refused with 400. | TC-PST-001, TC-PST-002, TC-PST-003, TC-PST-004, TC-PST-005, TC-PST-006, TC-PST-007 |
| PST-R02 | Text that is only whitespace is refused with 400. | TC-PST-008 |
| PST-R03 | Only an active user can create a post. A suspended user is refused with 403, and a user that user-service does not know is refused with 401. | TC-PST-009, TC-PST-010 |
| PST-R04 | Only the author can delete a post. Anyone else is refused with 403. | TC-PST-019, TC-PST-020 |
| PST-R05 | A user can like a post once. Liking again, or removing a like that is not there, succeeds with 204 and leaves likeCount unchanged. | TC-PST-023, TC-PST-024, TC-PST-025, TC-PST-029 |
| PST-R06 | The timeline shows the user's own posts and those of the users they follow, newest first, and no other posts. | TC-PST-032, TC-PST-033 |
| PST-R07 | The timeline is paginated with a cursor. limit is 1 to 50 and defaults to 20; any other limit is refused with 400. Pages never overlap, even if a new post arrives between requests. | TC-PST-034, TC-PST-035, TC-PST-036, TC-PST-037, TC-PST-038, TC-PST-039, TC-PST-040 |
| PST-R08 | If user-service is unavailable, creating a post or reading the timeline returns 503, and no post is stored. | TC-PST-011, TC-PST-043 |
| PST-R09 | A request without an X-User-Id header is refused with 401. The moderation callback is the exception. | TC-PST-012, TC-PST-018, TC-PST-022, TC-PST-027, TC-PST-031, TC-PST-044, TC-PST-061 |
| PST-R10 | Reading, deleting, liking, unliking and reporting a post do not check that the user exists, so an unknown user is accepted. | TC-PST-045, TC-PST-046, TC-PST-062 |
| PST-R11 | A malformed post ID returns 404, like the ID of a post that does not exist. | TC-PST-047, TC-PST-048, TC-PST-049, TC-PST-050, TC-PST-060 |
| PST-R12 | A malformed cursor is refused with 400. | TC-PST-051 |
| PST-R13 | Suspension only stops a user from creating posts. They can still read the timeline, like, unlike and delete their own posts. | TC-PST-052, TC-PST-053, TC-PST-054 |
| PST-R14 | Users can like their own posts. | TC-PST-055 |
| PST-R15 | The post text is checked before the user, so a suspended or unknown user who sends invalid text gets 400. | TC-PST-056, TC-PST-057 |
| PST-R16 | Any user can report a post. Reporting returns 202 with a report ID, and the post stays visible until the result arrives. | TC-PST-058 |
| PST-R17 | If moderation-service is unavailable, reporting a post returns 503. | TC-PST-063 |
| PST-R18 | The moderation callback must carry a valid X-Signature header: sha256= and the HMAC-SHA256 of the raw body in hex, with the shared secret. It is checked before anything else, and a missing or wrong signature is refused with 401. | TC-PST-064, TC-PST-065, TC-PST-066, TC-PST-067, TC-PST-068, TC-PST-069 |
| PST-R19 | The result rejected hides the post: reading it returns 404 and it leaves the timeline. The result approved changes nothing for readers. | TC-PST-064, TC-PST-065 |
| PST-R20 | A repeat of the same callback returns 204 and changes nothing. | TC-PST-070 |
| PST-R21 | The first result for a report is final. A different result for the same report is refused with 409. | TC-PST-071, TC-PST-072 |
| PST-R22 | A callback for a report that does not exist is refused with 404. | TC-PST-073 |
| PST-C01 | A request body without text is refused with 400. | TC-PST-013 |
| PST-C02 | A request body with a field other than text is refused with 400. | TC-PST-014 |
| PST-C03 | A text value that is not a string is refused with 400. | TC-PST-015 |
| PST-C04 | Creating a post returns 201 with the post: id, authorId, text, likeCount and createdAt. | TC-PST-001 |
| PST-C05 | An existing post can be read, and returns 200 with the post. | TC-PST-016 |
| PST-C06 | An author who deletes their own post gets 204, and the post no longer exists. | TC-PST-019 |
| PST-C07 | Reading, deleting, liking, unliking or reporting a post that does not exist returns 404. | TC-PST-017, TC-PST-021, TC-PST-026, TC-PST-030, TC-PST-059 |
| PST-C08 | After a user removes their like, the post is no longer liked by them. | TC-PST-028 |
| PST-C09 | nextCursor is absent on the last page of the timeline. | TC-PST-041 |
| PST-C10 | Reading the timeline as a user that user-service does not know returns 401. | TC-PST-042 |
| PST-C11 | A callback without reportId or result is refused with 400. | TC-PST-074 |
| PST-C12 | A callback with a field other than reportId and result is refused with 400. | TC-PST-075 |
| PST-C13 | A callback with a result other than approved or rejected is refused with 400. | TC-PST-076 |
