# V2 API Reference

Base: `https://searchcarriers.com/api/v2`. Source: the official V2 OpenAPI spec (`https://searchcarriers.com/developer/v2`, behind a browser login), with responses checked against the live API on 2026-12-13.

For company search and full company profiles, prefer V3 (`v3-endpoints.md`). V2 is still the place for ELP / non-domiciled CDL checks, the vetting report, contact verification, truck-photo lookup, and V2 watches and webhooks.

Paths with `{dotNumber}` take an integer DOT number.

---

## Company details

### `GET /company/truck-driver-trailer-count`

Self-reported truck, trailer and driver counts from the latest MCS-150. Note the path: **no DOT number in the path**, and the order is truck-*driver*-*trailer*.

| Parameter | Notes |
|-----------|-------|
| `dotNumber` | Either this... |
| `docketNumber` | ...or this (MC/MX/FF number, digits only, e.g. `246450`) |

```json
{ "dot_number": 207380, "name": "JACKIE EVANS TRUCKING INC", "trucks": 30, "trailers": 107, "drivers": 14 }
```

The response is not wrapped in `data`.

### `GET /company/{dotNumber}/insurances`

Paginated (`page`, `perPage` max 100, default 10; `data` / `links` / `meta`). Rows have `prefix_docket_number`, `ins_type_code` (e.g. `BI&PD`), `ins_class_code` (e.g. `Primary`), `coverage_from`, `coverage_to` (thousands of dollars, e.g. `"01000"` = $1,000,000), `policy_number`, `effective_date`, `form_code`, `insurance_company`, `renewing_effective_date`, `cancellation_effective_date`. Live responses also carry `is_cancelled`, `is_cancellation_pending` and `is_renewing`.

### `GET /company/{dotNumber}/common-authority-status`

```json
{ "data": [ { "docket_number": "MC246450", "common_status": "Active", "common_status_since": "2011-03-21T00:00:00+00:00" } ] }
```

There is one row per docket. `common_status_since` is the latest status change, not the original grant date (use V1 `/authority/{docket}/history` for that).

### `GET /company/{dotNumber}/service-areas`

Paginated list of state codes: `{ "data": ["TN", "AL"], ... }`

### `GET /company/{dotNumber}/physical-geo-location`

```json
{ "data": { "latitude": "35.14607417", "longitude": "-84.82869869", "street_number": "3899", "street_name": "WATERLEVEL",
  "city": "CLEVELAND", "state": "TN", "zipcode": "37323", "zip": "...", "full_address": "3899 WATERLEVEL CLEVELAND, TN 37323" } }
```

Coordinates are strings. Live responses wrap the object in `data`; the spec shows it unwrapped.

### `GET /company/{dotNumber}/logo`

Returns the logo image, or `404 {"message": "Logo not available"}`.

---

## Risk factors

### `GET /company/{dotNumber}/risk-factors`

A **bare array** of risk events. There is no overall score.

```json
[ { "type": "mcs150_overdue", "message": "MCS-150 was due Oct 2026", "effective_date": "2026-10-01T00:00:00.000000Z", "source": "system" } ]
```

An empty array means no events. `GET /api/v3/risk-factor-types` lists every possible `type`.

### `GET /company/{dotNumber}/risk-factor/has-elp-oos-history`

Whether the company had an **out-of-service** English Language Proficiency violation (49 CFR 391.11(b)(2)) in the trailing 24 months.

```json
{ "has-elp-oos-history": false }
```

This only counts OOS ELP violations. To find every ELP violation, including non-OOS ones, use V1 `/inspections?dotNumber=...&violationTypes[]=391.11|B2&violationTypes[]=391.11|B2-Q`.

### `GET /company/{dotNumber}/risk-factor/has-non-domicile-violation-history`

Whether the company had Non-Domiciled CDL violations (49 CFR Part 383) in the trailing 24 months.

```json
{ "has-non-domicile-violation-history": false }
```

---

## Vetting & qualifications

### `GET /company/{dotNumber}/vetting-report`

Runs the vetting rules configured on your account. A fresh or recomputed report returns **HTTP 201**; a cached report returns 200.

```json
{ "data": {
  "report_id": 321381, "dot_number": "207380", "overall_result": "fail",
  "evaluations": [
    { "id": 4891420, "rule": "interstate authority active", "result": "pass", "if_true_result": "pass", "metadata": [] },
    { "id": 4891421, "rule": "vehicle oos percentage higher than national average", "result": "fail", "if_true_result": "fail", "metadata": [] }
  ],
  "created_at": "2026-12-14T02:03:03.000000Z" } }
```

- **Results:** `pass`, `review`, `fail` or `processing`. Overall precedence is fail > review > processing > pass.
- **Pending results:** rules waiting on async evidence (e.g. company associations) report `processing`. Request again after about 15 seconds.
- **Locked engine:** returns `403` when your team has locked and turned off the vetting engine.

### `GET /company/{dotNumber}/qualification-reports`

Evaluates all of your **enabled** personal and team qualification rulesets (see V3 qualifications). Requires API rules-engine access.

```json
{ "data": { "dot_number": "207380", "qualifications": [], "summary": { "met": 0, "review": 0, "failed": 0, "total": 0 } } }
```

An empty list means no rulesets are enabled. `processing` never counts as met; request again until results settle. To run specific rulesets synchronously, use V3 `/company/{dot}/qualifications?uuids=...`.

---

## Identity tools

### `GET /contact-verification/verify`

Find carriers that match a phone number or email, with trust signals.

| Parameter | Notes |
|-----------|-------|
| `contact` | Required. Phone or email |
| `domain_health` | Default `true`. Email domain checks: MX, DMARC, domain age, homograph, etc. |
| `phone_intelligence` | Default `true`. Phone checks |

**Response:** `result_type`, `is_domain_match`, `companies[]`, `searched_value`, `searched_type`, `domain_health { domain, checks, has_failures, failure_warnings }`, `phone_intelligence { ... }`.

For email, the API tries an exact match first, then falls back to the business domain.

### `POST /equipment-image/search`

Upload a truck photo; the API reads the DOT/MC numbers and name painted on the truck and matches the carrier. The body takes `image` (file) or `image_base64`, plus optional `gps_latitude` and `gps_longitude`. The response includes `dot_number`, `mc_number`, `company_name`, `ai_confidence`, `is_truck` and the matched `company`.

---

## Watches & webhooks (V2)

The spec lists these routes but does not document their request or response bodies. Verify against the live API before relying on them. The V1 watch endpoints (`v1-endpoints.md`) are documented.

| Method | Path | Purpose |
|--------|------|---------|
| `GET` / `POST` | `/company-watch` | List / create watches |
| `GET` / `PUT` / `DELETE` | `/company-watch/{company_watch}` | Show / update / delete a watch |
| `GET` / `POST` | `/webhook` | List / create webhooks (create returns `id`, `name`, `url`, `user_id`, `created_at`) |
| `GET` / `PUT` / `DELETE` | `/webhook/{webhook}` | Show / update / delete a webhook |

The spec also lists `/company-watch/create`, `/company-watch/{id}/edit`, `/webhook/create` and `/webhook/{id}/edit`. Those are web-form routes; ignore them in API clients.
