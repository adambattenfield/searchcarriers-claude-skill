# SearchCarriers API — Quick Reference

**Base:** `https://searchcarriers.com/api`  
**Auth:** `Authorization: Bearer YOUR_TOKEN`  
**Rate limit:** 180 req/min → retry with backoff on `429`

---

## V1 Endpoints (`/api/v1`)

### Search

| Method | Path | Key Params | Notes |
|--------|------|------------|-------|
| `GET` | `/search` | `superSearchTerm`, `dotNumber`, `docketNumber`, `addressState`, `companyTypes[]`, `minPowerUnits`…`maxPowerUnits` | Main search; paginated |
| `GET` | `/search/scac` | `scac` ✓ | Lookup by SCAC code |
| `GET` | `/search/by-vin/{vin}` | `vin` in path ✓ | Companies linked to a VIN |

### Inspections

| Method | Path | Key Params | Notes |
|--------|------|------------|-------|
| `GET` | `/inspections` | `dotNumber`, `inspectionDate` | Search inspections |
| `GET` | `/inspection/details` | `inspectionId` ✓ | Single inspection detail |

### Company Details (replace `{dot}` with DOT number)

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/company/{dot}/insurances` | Insurance policies |
| `GET` | `/company/{dot}/inspections` | Inspection history (paginated) |
| `GET` | `/company/{dot}/out-of-service-orders` | OOS orders |
| `GET` | `/company/{dot}/safety-summary` | Safety score & rating |
| `GET` | `/company/{dot}/authorities` | MC/MX/FF authority records |
| `GET` | `/company/{dot}/equipment` | Equipment on file |
| `GET` | `/company/{dot}/vehicles` | ⚠️ Deprecated |

### Authority

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/authority/{docketNumber}/history` | Authority history by docket (MC/MX/FF) |

### Equipment

| Method | Path | Key Params | Notes |
|--------|------|------------|-------|
| `GET` | `/equipment/details` | `equipmentId` ✓ | Single equipment record |

### Export

| Method | Path | Key Params | Notes |
|--------|------|------------|-------|
| `GET` | `/export` | `format` (`csv`/`json`), `filters` | Bulk download |

### Company Watches

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/company/watch` | All watched companies (paginated) |
| `GET` | `/company/{dot}/watch` | Watch status for one company |
| `POST` | `/company/{dot}/watch` | Add/update watch — body: `{"notes":"…","alertEmail":true}` |

---

## V2 Endpoints (`/api/v2`)

### Company Details (replace `{dot}` with DOT number)

| Method | Path | Response Highlights |
|--------|------|---------------------|
| `GET` | `/company/{dot}/insurances` | Enhanced insurance data |
| `GET` | `/company/{dot}/service-areas` | Geographic coverage |
| `GET` | `/company/{dot}/physical-geo-location` | `latitude`, `longitude`, `address` |
| `GET` | `/company/{dot}/logo` | Company logo image/URL |
| `GET` | `/company/{dot}/truck-trailer-driver-count` | `trucks`, `trailers`, `drivers`, `powerUnits` |
| `GET` | `/company/{dot}/common-authority-status` | `status`, `active` (boolean) |

### Risk & Vetting

| Method | Path | Response Highlights |
|--------|------|---------------------|
| `GET` | `/company/{dot}/risk-factors` | `overallRiskScore`, `riskFactors[]` |
| `GET` | `/company/{dot}/vetting-report` | Full report — `vettingScore`, `recommendation` (APPROVED/CONDITIONAL/REJECTED) |

**Vetting report params:** `includeInsurance`, `includeInspections`, `includeRiskFactors`, `includeSafetyRating` (all boolean, default `true`)

---

## Pagination

```
?page=1&perPage=50    # max perPage: 100
```

Response shape:
```json
{
  "data": [...],
  "links": { "first": "…", "last": "…", "prev": null, "next": "…" },
  "meta": { "current_page": 1, "last_page": 5, "total": 247, "per_page": 50 }
}
```

---

## Error Codes

| Code | Meaning | Action |
|------|---------|--------|
| `401` | Bad token | Check token / re-generate |
| `403` | No permission | Check account tier |
| `404` | Not found | Check DOT/ID |
| `422` | Validation error | Read `errors` field |
| `429` | Rate limited | Backoff + retry |
| `5xx` | Server error | Retry with backoff |

---

## Array Params

```
?companyTypes[]=Broker&companyTypes[]=Carrier
?includeAuthorities[]=Common&includeAuthorities[]=Contract
```

---

## Minimal cURL Examples

```bash
# Super search
curl "https://searchcarriers.com/api/v1/search?superSearchTerm=ACME+Trucking&perPage=10" \
  -H "Authorization: Bearer $TOKEN"

# Lookup by DOT
curl "https://searchcarriers.com/api/v1/search?dotNumber=1911857" \
  -H "Authorization: Bearer $TOKEN"

# Full vetting report
curl "https://searchcarriers.com/api/v2/company/1911857/vetting-report" \
  -H "Authorization: Bearer $TOKEN"

# Authority status
curl "https://searchcarriers.com/api/v2/company/1911857/common-authority-status" \
  -H "Authorization: Bearer $TOKEN"

# Watch a carrier
curl -X POST "https://searchcarriers.com/api/v1/company/1911857/watch" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"notes":"Check monthly","alertEmail":true}'
```
