# Authentication, Rate Limits & Errors

## Authentication

Every request needs a Bearer token in the `Authorization` header.

```
Authorization: Bearer YOUR_API_TOKEN
Accept: application/json
```

Keep the token in an environment variable. Never hardcode it or commit it.

```bash
export SEARCHCARRIERS_API_TOKEN="..."
```

```bash
curl -G "https://searchcarriers.com/api/v3/company/207380" \
  -H "Authorization: Bearer $SEARCHCARRIERS_API_TOKEN" \
  -H "Accept: application/json" \
  --data-urlencode "fields=safety,oos_percents"
```

| Situation | Response |
|-----------|----------|
| Missing or invalid token | `401 {"message": "Unauthorized"}` |
| Valid token, no permission (e.g. plan doesn't include a section or engine) | `403 {"message": "Forbidden"}` |

### Refresh tokens

`POST /api/token/refresh` with `{ "refresh_token": "..." }` returns a new access token and a new refresh token. Refresh tokens are single-use and rotate on every successful call. This only applies if your integration was issued a refresh token; long-lived API keys don't need it.

## Base URLs and specs

| Version | Base | Spec |
|---------|------|------|
| V1 | `https://searchcarriers.com/api/v1` | Public: `https://searchcarriers.com/docs/api` (JSON: `/docs/api.json`) |
| V2 | `https://searchcarriers.com/api/v2` | `https://searchcarriers.com/developer/v2` (browser login) |
| V3 | `https://searchcarriers.com/api/v3` | `https://searchcarriers.com/developer/v3` (browser login) |

The V2/V3 OpenAPI files return `401` to an API token. Download them while logged in to the website.

## Rate limits and quota

- **Per-minute limit:** **180 requests per minute.**
- **Monthly quota:** plans also have a **monthly request quota**.
  - A V3 `/companies/batch` call counts as **one** request however many DOT numbers it holds (max 100).
  - V3 associated-entities calls count only when `status` is `completed`.

Every response carries:

```
X-RateLimit-Limit: 180
X-RateLimit-Remaining: 142
X-RateLimit-Reset: 1640001234
```

A `429` returns `{ "message": "Too many attempts. Please try again later." }`. Honour `Retry-After` if present, otherwise back off exponentially (1s, 2s, 4s, 8s).

To stay under the limits:
1. Screen with `/v3/search` filters (100 results per call).
2. Enrich the shortlist with `/v3/companies/batch` (100 companies per call).
3. Call per-company endpoints (ELP check, qualifications, associated entities) only for finalists.
4. Warn when `X-RateLimit-Remaining` drops below 20.

## Status codes

| Code | Meaning | Retry? |
|------|---------|--------|
| `200` | Success (cached vetting reports return 200) | |
| `201` | A fresh or recomputed V2 vetting report | |
| `202` | Async job started (V3 associated entities); poll again | Yes, every 10–30s |
| `401` | Missing or invalid token | No |
| `403` | Plan or permission doesn't allow it, or your team turned off the vetting engine | No |
| `404` | Unknown route, or no data (e.g. `{"message": "Logo not available"}`) | No |
| `422` | Validation error; read `errors` | No, fix the request |
| `429` | Rate limited | Yes, with backoff |
| `5xx` | Server error | Yes, with backoff, max 3 |

A `422` body looks like:

```json
{ "message": "The selected includeOperationTypes.0 is invalid.",
  "errors": { "includeOperationTypes.0": ["The selected includeOperationTypes.0 is invalid."] } }
```

Filter values are **case-sensitive**. `Authorized for Hire` works; `Authorized For Hire` returns 422.
