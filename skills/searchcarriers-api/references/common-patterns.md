# Common Patterns

## Pagination

Most list endpoints return `{ data, links, meta }`. Follow `links.next` until it is `null`, or loop to `meta.last_page`. `perPage` max is 100 (50 for V3 crashes and V3 equipment).

```python
page = 1
while True:
    data = get("/api/v3/search", params={"addressState": "TN", "page": page, "perPage": 100}).json()
    process(data["data"])
    if data["links"]["next"] is None:
        break
    page += 1
```

`GET /v1/inspections` uses a **flat** paginator instead (`current_page`, `data`, `total`, `last_page`, `next_page_url`).

## Array parameters

Repeat the key with brackets. Values are case-sensitive; V3 lists the exact allowed values (`v3-endpoints.md`).

```
?companyTypes[]=Broker&companyTypes[]=Carrier
?includeOperationTypes[]=Authorized for Hire
```

## Lookup by DOT or MC number

- **Profile and sections:** `GET /api/v3/company/{dot}?fields=contact,authorities,insurance,safety,oos_percents,risk_factors` (or `/api/v3/company/docket/{mc}`)
- **Self-reported fleet:** `GET /api/v2/company/truck-driver-trailer-count?dotNumber={dot}` returns `trucks`, `trailers`, `drivers`
- **Original authority grant date:** `GET /api/v1/authority/{docket}/history`, the `GRANTED` row

## Screening a market (search, batch-enrich, then check finalists)

1. **Screen server-side.** One call per 100 results:
   ```
   GET /api/v3/search?companyTypes[]=Carrier&addressState=OH&dotStatus=Active
       &minPowerUnits=12&minTrailers=24&minAuthorityAge=240
       &includeAuthorities[]=Common&includeOperationTypes[]=Authorized for Hire&perPage=100
   ```
2. **Batch-enrich.** One request per 100 companies:
   ```
   POST /api/v3/companies/batch
   {"dot_numbers": [...], "fields": "safety,oos_percents,basic_scores,risk_factors"}
   ```
3. **Check finalists:**
   - ELP out-of-service in the last 24 months: `GET /api/v2/company/{dot}/risk-factor/has-elp-oos-history`
   - Any ELP violation, OOS or not: `GET /api/v1/inspections?dotNumber={dot}&violationTypes[]=391.11|B2&violationTypes[]=391.11|B2-Q&perPage=1`, then read `total` (most are coded `11B2-Q`)
   - Related companies, e.g. a sister brokerage: `POST /api/v3/company/{dot}/associated-entities` (async; poll)
   - Your saved rules: `GET /api/v3/company/{dot}/qualifications?uuids=...`

## Rules engine (qualifications)

Put repeatable pass/fail criteria in a V3 qualification ruleset instead of client code. Pick rule keys from `GET /api/v3/qualification-rules`. Create the ruleset once, then run it per carrier:

```http
POST /api/v3/qualifications
{"name": "Buy box: safety", "scope": "personal", "is_enabled": true,
 "rules": [
   {"rule": "driver_oos_higher_than_average", "outcome_when_met": "fail"},
   {"rule": "vehicle_oos_higher_than_average", "outcome_when_met": "fail"},
   {"rule": "not_authorized_for_hire", "outcome_when_met": "fail"},
   {"rule": "sms_measure_vehicle_maintenance", "outcome_when_met": "review", "settings": {"threshold": 5}}
 ]}
```

Then `GET /api/v3/company/{dot}/qualifications?uuids=<uuid>`, and repeat while `is_complete` is false. (The `settings` object shape follows the spec's description but hasn't been verified live.)

## Watch a carrier (V1)

```http
POST /api/v1/company/1911857/watch
{"watch_types": ["all"], "note": "Preferred vendor"}
```

## What the API does not provide

- **BASIC percentiles for property carriers:** `basic_scores.percentiles` is `null` because FMCSA doesn't publish them. The SMS **measures** are available.
- **Financials, customer mix, or lane volumes.**
