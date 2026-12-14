---
name: searchcarriers-api
description: >
  Integrate with the SearchCarriers API (V1, V2, V3) for U.S. DOT carrier data: search and
  screening, company profiles, safety and BASIC measures, inspections, insurance, authority
  history, risk factors, vetting reports and qualification rulesets.
  Use when building freight/logistics tools, carrier vetting or screening workflows,
  or DOT compliance checks. Trigger with "search carriers", "DOT lookup", "carrier vetting",
  "FMCSA data", or "freight broker check".
allowed-tools: Read, WebFetch, Bash(curl:*)
version: 1.1.0
author: Adam Battenfield
license: MIT
argument-hint: "[dot-number or carrier-name]"
---

# SearchCarriers API

## Overview

SearchCarriers provides programmatic access to U.S. DOT motor carrier data sourced from FMCSA.
Use it to search, screen, profile, and vet trucking companies, freight brokers, and other
regulated entities.

**Which version to use:**
- **V3 (current):** search, company profiles with `fields` sections (safety, OOS %, BASIC measures, risk factors, insurance, authorities, ...), batch lookup of 100 DOTs per request, crashes, associated entities, and the qualification rules engine
- **V2:** truck/trailer/driver counts, ELP and non-domiciled CDL history checks, vetting report, contact verification, truck-photo lookup, watches and webhooks
- **V1 (legacy):** authority history (original grant dates), inspection search by violation code, inspection details, enforcement cases, export, and watch lists

## Prerequisites

- SearchCarriers API token (Bearer auth), stored in `SEARCHCARRIERS_API_TOKEN`
- Some V3 sections and engines depend on the plan (Compliance / Signals)

## Instructions

1. Read the reference for the task:
   - V3 endpoints, filter values, rule catalog: `{baseDir}/skills/searchcarriers-api/references/v3-endpoints.md`
   - V2 endpoints: `{baseDir}/skills/searchcarriers-api/references/v2-endpoints.md`
   - V1 endpoints, including the full census field list: `{baseDir}/skills/searchcarriers-api/references/v1-endpoints.md`
   - Auth, rate limits, quota, errors: `{baseDir}/skills/searchcarriers-api/references/authentication-and-rate-limits.md`
   - Screening, lookup and rules-engine recipes: `{baseDir}/skills/searchcarriers-api/references/common-patterns.md`
2. For screening, filter with `GET /api/v3/search`, enrich with `POST /api/v3/companies/batch` (one request per 100 companies), then run per-company checks only on finalists.
3. Filter values are case-sensitive (e.g. `Authorized for Hire`, `Common`, `Broker`).
4. Send the Bearer token and respect 180 requests/min plus the plan's monthly quota.
5. Paginate with `page` + `perPage` (max 100).

## Base URLs

- V1: `https://searchcarriers.com/api/v1` (public spec: https://searchcarriers.com/docs/api)
- V2: `https://searchcarriers.com/api/v2` (spec: https://searchcarriers.com/developer/v2, login required)
- V3: `https://searchcarriers.com/api/v3` (spec: https://searchcarriers.com/developer/v3, login required)

## Error Handling

| Code | Meaning | Action |
|------|---------|--------|
| `202` | Async job started (V3 associated entities) | Poll every 10–30s |
| `401/403` | Auth failure, or plan doesn't include the feature | Check token and plan |
| `404` | Unknown route or no data | Check the path against the references |
| `422` | Validation error | Read `errors`; check filter spelling and case |
| `429` | Rate limit | Back off (1s, 2s, 4s, 8s), honour `Retry-After` |
| `5xx` | Server error | Retry with backoff, max 3 attempts |

## Quick Carrier Vetting Checklist

1. Profile: `GET /api/v3/company/{dot}?fields=authorities,insurance,safety,oos_percents,basic_scores,risk_factors`
2. Fleet: `GET /api/v2/company/truck-driver-trailer-count?dotNumber={dot}` → `trucks`, `trailers`, `drivers`
3. Authority tenure: `GET /api/v1/authority/{docket}/history` → `served_date` on the `GRANTED` row
4. Safety: `safety.driver_oos_rate` / `vehicle_oos_rate` vs national averages; `basic_scores.measures`
5. English proficiency: `GET /api/v2/company/{dot}/risk-factor/has-elp-oos-history` → `false`
6. Related entities: `POST /api/v3/company/{dot}/associated-entities` (async)
7. Saved rules: `GET /api/v3/company/{dot}/qualifications?uuids=...` → `pass`

## Not available

BASIC **percentiles** for property carriers (`basic_scores.percentiles` is `null`; FMCSA doesn't publish them; the measures are available), financials, customer mix.

## Examples

Complete clients in Python, JavaScript, Go, Ruby and PHP: `{baseDir}/examples/` (they cover V1/V2; V3 isn't in the examples yet)

## Resources

- Quick reference: `{baseDir}/quick-reference.md`
