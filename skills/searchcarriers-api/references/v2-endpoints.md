---

#### `GET /api/v2/company/{dotNumber}/physical-geo-location`

Lat/lng and address for the company's physical location.

**Response:**
```json
{
  "latitude": 34.052235,
  "longitude": -118.243683,
  "address": "123 Main St",
  "city": "Los Angeles",
  "state": "CA",
  "zip": "90001"
}
```

---

#### `GET /api/v2/company/{dotNumber}/logo`

Returns the company logo (image file or URL).

---

#### `GET /api/v2/company/{dotNumber}/truck-trailer-driver-count`

Current fleet and driver counts.

**Response:**
```json
{
  "trucks": 42,
  "trailers": 35,
  "drivers": 50,
  "powerUnits": 42,
  "lastUpdated": "2026-01-15T00:00:00Z"
}
```

---

#### `GET /api/v2/company/{dotNumber}/common-authority-status`

Current common authority status.

**Response:**
```json
{
  "status": "ACTIVE",
  "authorityType": "Common",
  "statusDate": "2020-03-01T00:00:00Z",
  "active": true
}
```

---

### Risk Factors (1 endpoint)

#### `GET /api/v2/company/{dotNumber}/risk-factors`

Risk factor analysis for the company.

**Response:**
```json
{
  "overallRiskScore": 72.5,
  "riskFactors": [
    {
      "factor": "Inspection Violations",
      "severity": "medium",
      "description": "3 violations in past 12 months",
      "impact": "score reduced by 5 points"
    }
  ],
  "lastAssessed": "2026-02-01T00:00:00Z"
}
```

---

### Vetting Engine (1 endpoint)

#### `GET /api/v2/company/{dotNumber}/vetting-report`

Comprehensive vetting report — the most complete single-call profile of a carrier.

**Query parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `includeInsurance` | boolean | `true` | Include insurance section |
| `includeInspections` | boolean | `true` | Include inspection history |
| `includeRiskFactors` | boolean | `true` | Include risk factor analysis |
| `includeSafetyRating` | boolean | `true` | Include safety rating |

**Response:**
```json
{
  "dotNumber": 1911857,
  "companyName": "ACME Trucking LLC",
  "vettingScore": 84.0,
  "recommendation": "APPROVED",
  "generatedAt": "2026-02-16T00:00:00Z",
  "insurance": { "...": "..." },
  "inspections": ["..."],
  "riskFactors": { "...": "..." },
  "safetyRating": { "...": "..." }
}
```

**Recommendation values:** `APPROVED`, `CONDITIONAL`, `REJECTED`

---

## Common Patterns

### Pagination

All list endpoints support `page` + `perPage` (max 100).

```
GET /api/v1/search?superSearchTerm=trucking&page=2&perPage=50
```

Iterate using `meta.last_page` or follow `links.next` until `null`.

```python
page = 1
