# SearchCarriers API — Quick Reference

**Base:** `https://searchcarriers.com/api/{v1|v2|v3}`
**Auth:** `Authorization: Bearer YOUR_TOKEN`
**Limits:** 180 req/min plus a monthly plan quota; retry `429` with backoff
**Specs:** V1 public at https://searchcarriers.com/docs/api · V2/V3 at `/developer/v2`, `/developer/v3` (login)

Prefer **V3** for search and profiles, **V2** for fleet counts, ELP checks and vetting, **V1** for authority history, violation-code inspection search and export.

---

## V3 (`/api/v3`)

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/search` | Filters as V1 plus `dotStatus`, lane cities; case-sensitive enums |
| `GET` | `/company/{dot}` | `fields=contact,logo,inspections,safety,oos_orders,oos_percents,authorities,insurance,equipment,service_areas,risk_factors,basic_scores,vetting_report` |
| `GET` | `/company/docket/{mc}` | Same, looked up by docket |
| `POST` | `/companies/batch` | `{"dot_numbers":[≤100],"fields":"..."}`; counts as **1** request |
| `GET` | `/company/{dot}/crashes` | 24 months; `has_injuries`, `has_fatalities`; `perPage` ≤ 50 |
| `GET` | `/company/{dot}/equipment` | Ordered by last inspected; `perPage` ≤ 50 |
| `POST` | `/company/{dot}/associated-entities` | Async: 202 `processing`, then poll until `completed` |
| `GET` | `/equipment-types`, `/risk-factor-types`, `/qualification-rules` | Catalogs |
| `GET`/`POST` | `/qualifications` | List / create rulesets |
| `GET`/`PUT`/`DELETE` | `/qualifications/{uuid}` | Show / overwrite / soft-delete |
| `POST`, `PUT`/`DELETE` | `/qualifications/{uuid}/rules`, `.../rules/{rule}` | Add / update / remove one rule |
| `GET` | `/company/{dot}/qualifications?uuids=a,b` | Run ≤ 20 rulesets; repeat while `is_complete` is false |

`basic_scores` returns SMS measures; `percentiles` is `null` for property carriers.

## V2 (`/api/v2`)

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/company/truck-driver-trailer-count?dotNumber=` (or `docketNumber=`) | `{dot_number, name, trucks, trailers, drivers}` |
| `GET` | `/company/{dot}/insurances` | Coverage, insurer, cancellation/renewal |
| `GET` | `/company/{dot}/common-authority-status` | `[{docket_number, common_status, common_status_since}]` |
| `GET` | `/company/{dot}/service-areas` | `data: ["TN","AL"]` |
| `GET` | `/company/{dot}/physical-geo-location` | `latitude`/`longitude` (strings), `full_address` |
| `GET` | `/company/{dot}/logo` | Image, or 404 |
| `GET` | `/company/{dot}/risk-factors` | Bare array of `{type, message, effective_date, source}` |
| `GET` | `/company/{dot}/risk-factor/has-elp-oos-history` | `{"has-elp-oos-history": bool}`; ELP OOS in the last 24 months |
| `GET` | `/company/{dot}/risk-factor/has-non-domicile-violation-history` | Non-domiciled CDL violations, last 24 months |
| `GET` | `/company/{dot}/vetting-report` | 201 fresh / 200 cached; `overall_result` pass/review/fail/processing |
| `GET` | `/company/{dot}/qualification-reports` | Runs all of your enabled rulesets |
| `GET` | `/contact-verification/verify?contact=` | Carriers matching a phone/email, plus trust checks |
| `POST` | `/equipment-image/search` | Identify a carrier from a truck photo |
| CRUD | `/company-watch`, `/webhook` | Bodies not documented in the spec |

## V1 (`/api/v1`)

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/search` | Full census record per row (cargo, owned/leased fleet, drivers) |
| `GET` | `/search/scac?scac=`, `/search/by-vin/{vin}` | |
| `GET` | `/inspections` | `dotNumber`, `carrierState`, `startDate`/`endDate`, `violationTypes[]` (`391.11\|B2`, `391.11\|B2-Q`); flat paginator |
| `GET` | `/inspection/details?inspectionId=` | Violations with part/section codes |
| `GET` | `/company/{dot}/safety-summary` | OOS rates, crashes (`sinceMonths`, default 24) |
| `GET` | `/company/{dot}/inspections`, `/authorities`, `/insurances`, `/out-of-service-orders`, `/enforcement-cases`, `/contact-details`, `/equipment` | |
| `GET` | `/authority/{docket}/history` | Grant date = `served_date` on the `GRANTED` row |
| `GET` | `/equipment/details?vin=` | |
| `GET` | `/export?dot_numbers[]=&file_format=json\|csv\|tsv` | Listed DOTs only |
| `GET`/`POST` | `/company/watch`, `/company/{dot}/watch` | Body: `{"watch_types":["all"],"note":"…"}` |

---

## Errors

| Code | Action |
|------|--------|
| `202` | Async job running; poll |
| `401` / `403` | Bad token / plan or permission |
| `404` | Unknown route or no data |
| `422` | Read `errors`; enums are case-sensitive |
| `429` / `5xx` | Back off and retry |

## cURL

```bash
# Screen: TN for-hire carriers, 12+ trucks, 24+ trailers, 20+ yrs authority
curl -G "https://searchcarriers.com/api/v3/search" -H "Authorization: Bearer $TOKEN" \
  --data-urlencode 'companyTypes[]=Carrier' --data-urlencode addressState=TN --data-urlencode dotStatus=Active \
  --data-urlencode minPowerUnits=12 --data-urlencode minTrailers=24 --data-urlencode minAuthorityAge=240 \
  --data-urlencode 'includeAuthorities[]=Common' --data-urlencode 'includeOperationTypes[]=Authorized for Hire' \
  --data-urlencode perPage=100

# Enrich up to 100 at once
curl -X POST "https://searchcarriers.com/api/v3/companies/batch" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"dot_numbers":["207380","35616"],"fields":"safety,oos_percents,basic_scores,risk_factors"}'

# Fleet counts
curl "https://searchcarriers.com/api/v2/company/truck-driver-trailer-count?dotNumber=207380" -H "Authorization: Bearer $TOKEN"

# ELP out-of-service history (24 months)
curl "https://searchcarriers.com/api/v2/company/207380/risk-factor/has-elp-oos-history" -H "Authorization: Bearer $TOKEN"
```
