# API Testing

## Find the contract
Read the OpenAPI or GraphQL schema if there is one, then the routes, validators, and handlers. If the spec and the code disagree, report it.

## Choose the tool
1. The project's own API tests (Supertest, Pest, pytest, RSpec, and so on).
2. An existing Postman, Bruno, or `.http` collection.
3. `curl`, for quick checks:

```bash
curl -sS --max-time 15 -w '\nHTTP %{http_code} in %{time_total}s\n' \
  -H "Authorization: Bearer $QA_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"qa-item"}' "$BASE_URL/items"
```

Keep tokens in environment variables, not in the report.

## Cases per endpoint
Choose the ones that fit. Expected codes follow the project's own convention.

| Area | Check |
| :--- | :--- |
| Success | Status, body shape, and types. Read the resource back to prove the write was stored |
| Validation | Missing, empty, `null`, wrong type, too long, negative, zero, unknown field, malformed JSON. Expect `4xx`, never `500` |
| Text | Unicode, emoji, quotes, leading and trailing spaces |
| Authentication | No token, invalid token, expired token: `401` |
| Authorization | Wrong role: `403`. **User A reading, changing, and deleting user B's resource**: must be refused |
| Privileged fields | Send `role`, `is_admin`, `price`, `user_id` in the body. They must have no effect |
| Not found | Unknown ID, malformed ID, already deleted |
| Lists | Empty result, first and last page, page beyond the end, huge `limit`, sort, filters combined |
| Duplicates | Same request twice, and twice at the same moment. Check for double records |
| State | Actions in the wrong order, such as paying a cancelled order |
| Errors | Consistent format, with no stack trace, SQL, or file path |
| Response data | No password hash, token, or other users' private fields |
| Time and money | Time zone, day boundary, rounding, currency |
| Webhooks | Invalid signature, replayed event |

GraphQL returns `200` for most errors, so check the `errors` field.

Measure response time only as an observation. A few local requests are not a load test. Run a load test only when asked, and never against a shared environment.
