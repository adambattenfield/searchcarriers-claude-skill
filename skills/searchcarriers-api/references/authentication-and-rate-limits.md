- Generate comprehensive vetting reports with risk factor scoring
- Monitor companies via watch lists with email alerting
- Export carrier data in bulk

**API versions:** V1 (18 endpoints) + V2 (8 endpoints) = 26 total

---

## Authentication

All requests require a Bearer token in the `Authorization` header.

```
Authorization: Bearer YOUR_API_TOKEN
```

### Environment setup

Store your token in an environment variable — never hardcode it or commit it to source control.

```bash
export SEARCHCARRIERS_API_TOKEN="eyJ0eXAiOiJKV1QiLCJhbGciOiJSUzI1NiJ9..."
```

### Example cURL

```bash
curl -X GET "https://searchcarriers.com/api/v2/company/1911857/vetting-report" \
  -H "Authorization: Bearer $SEARCHCARRIERS_API_TOKEN" \
  -H "Accept: application/json"
```

### Authentication errors

| Situation | Response |
|-----------|----------|
| Missing header | `401 {"message": "Unauthorized"}` |
| Invalid / expired token | `401 {"message": "Unauthorized"}` |
| Valid token, no permission | `403 {"message": "Forbidden"}` |

**Common fixes:**
- Confirm format is `Bearer <space> YOUR_TOKEN`
- Rotate the token in your account settings if expired
- Use separate tokens per environment (dev / staging / prod)

---

## Base URLs

```
V1: https://searchcarriers.com/api/v1
V2: https://searchcarriers.com/api/v2
```

Use V2 when available — it has enhanced endpoints. Fall back to V1 for search, inspections, watch lists, and export.

---

## Rate Limiting

| Limit | Value |
|-------|-------|
| Requests per minute | **180** |

### Rate limit headers (on every response)

