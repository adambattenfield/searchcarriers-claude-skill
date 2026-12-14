# V1 API Reference

Base: `https://searchcarriers.com/api/v1`. Source: the official OpenAPI spec at `https://searchcarriers.com/docs/api.json`, with response shapes checked against the live API on 2026-12-13.

V1 is the legacy API. Prefer V3 for search and company profiles (`v3-endpoints.md`). V1 is still the only place for authority history, inspection search by violation code, inspection details, enforcement cases, export, and the documented watch endpoints.

The spec also defines a Partner Bundle API (`/partner/scrm/...`) and extension auth (`/auth/magic-link`, `/auth/exchange-token`). They are for partner integrations and are not covered here.

---

## Search

### `GET /search` (Super Search)

Free-text search plus structured filters. Filters combine with AND; values inside one array filter combine with OR.

| Parameter | Type | Notes |
|-----------|------|-------|
| `superSearchTerm` | string | Name, website, DOT#, etc. |
| `dotNumber` | integer | |
| `docketNumber` | integer | MC/MX/FF number |
| `companyTypes[]` | array | `Broker`, `Carrier`, `Freight Forwarder`, `Shipper`, `Registrant`, `Intermodal Equipment Provider`, `Cargo Tank` |
| `addressState` | string | Two-letter US state code, e.g. `TN` |
| `addressCity` | string | |
| `radiusZipcode`, `radiusMiles` | string, integer | Radius around a ZIP |
| `minPowerUnits`, `maxPowerUnits` | integer | |
| `minTrailers`, `maxTrailers` | integer | |
| `safetyScorePresent` | boolean | Has an FMCSA **safety rating** (Satisfactory/Conditional/Unsatisfactory). Not BASIC scores. Send `true`/`false`; `1` is rejected |
| `minBipdCoverage`, `maxBipdCoverage` | integer | BI&PD liability on file, whole dollars |
| `cargoInsurancePresent` | boolean | |
| `dotRegisteredSince`, `dotRegisteredBefore` | date `YYYY-MM-DD` | DOT registration date, inclusive |
| `latestAuthorityGrantedSince`, `latestAuthorityGrantedBefore` | date | Grant date of the **most recent** authority |
| `minAuthorityAge`, `maxAuthorityAge` | integer | Age of the **oldest** authority, in months (20 years = `240`) |
| `includeAuthorities[]`, `excludeAuthorities[]` | array | `Broker`, `Common`, `Contract` (case-sensitive) |
| `includeOperationTypes[]`, `excludeOperationTypes[]` | array | e.g. `Authorized for Hire`, `Private Property` (case-sensitive) |
| `includeEquipmentTypes[]` | array | Equipment slugs, e.g. `reefer`, `flatbed`, `class_8` |
| `includeCargoCarried[]` | array | Cargo codes, e.g. `genfreight`, `coldfood`, `chem` (the census `CRGO_` suffix, lowercased) |
| `laneOriginState`, `laneDestinationState` | string | US/CA 2-letter code or Mexican ISO 3166-2 code (e.g. `NLE`) |
| `laneOriginCountyGeoid`, `laneDestinationCountyGeoid` | string | Exact county, no radius |
| `laneOriginLatitude` / `Longitude` / `RadiusMiles` | number, number, integer | All three together; radius 1–500 |
| `laneDestinationLatitude` / `Longitude` / `RadiusMiles` | number, number, integer | All three together; radius 1–500 |
| `page` | integer | Default `1` |
| `perPage` | integer | Default `10`, max `100` |
| `useSuperWideSearch`, `useLegacySearch` | boolean | Legacy behaviour; avoid |

Example: for-hire carriers in Tennessee with 12+ power units, 24+ trailers, common authority and 20+ years of authority:

```
GET /search?companyTypes[]=Carrier&addressState=TN&minPowerUnits=12&minTrailers=24
    &minAuthorityAge=240&includeAuthorities[]=Common&includeOperationTypes[]=Authorized for Hire
    &perPage=100
```

**Response:** `{ "data": [Company], "links": {...}, "meta": { "total", "last_page", ... } }`.

Each `Company` row is the full FMCSA census record plus derived fields:

- **Identity:** `id`, `dot_number`, `docket_numbers` (array, e.g. `["MC 246450"]`), `legal_name`, `dba_name`, `scac`, `dun_bradstreet_no`, `website`, `status_code`
- **Dates:** `add_date` (DOT registration), `mcs150_date`, `mcs150_mileage`, `mcs150_mileage_year`
- **Type:** `carship` (array, e.g. `["Carrier","Broker"]`), `carrier_operation`, `operation_classifications` (array, e.g. `["AUTHORIZED FOR HIRE"]`), `business_org_desc`, `hm_ind`
- **Fleet:** `power_units`, `truck_units`, `fleetsize`, plus owned/term-leased/trip-leased counts by vehicle type: `owntract` `trmtract` `trptract`, `owntrail` `trmtrail` `trptrail`, `owntruck` `trmtruck` `trptruck` (and bus/van/limo/school variants)
- **Drivers:** `total_drivers`, `total_cdl`, `avg_drivers_leased_per_month`, `driver_inter_total`, `total_intrastate_drivers`, `interstate_within_100_miles`, `interstate_beyond_100_miles`, `intrastate_within_100_miles`, `intrastate_beyond_100_miles`
- **Cargo:** `cargo_carried` (array of labels, e.g. `["General Freight","Refrigerated Food"]`) and one `crgo_*` flag per cargo type
- **Safety:** `safety_rating`, `safety_rating_date`, `review_type`, `review_date`, `recordable_crash_rate`
- **Contact:** `phone`, `cell_phone`, `fax`, `email_address`, `company_officers`, `phy_*` and `carrier_mailing_*` address fields

These counts are self-reported on the MCS-150 and can be stale; check `mcs150_date`. For totals, call V2 `GET /company/truck-driver-trailer-count?dotNumber=...`. Use these fields for the owned / term-leased / trip-leased split.

### `GET /search/scac`

| Parameter | Notes |
|-----------|-------|
| `scac` | Required |

**Response (not paginated):** `{ "code": "JETN", "name": "...", "company": Company }`

### `GET /search/by-vin/{vin}`

All companies related to a VIN. **Response:** `{ "data": [ { "company": Company, "related_date": "..." } ] }`

---

## Inspections

### `GET /inspections` (search across all carriers)

| Parameter | Notes |
|-----------|-------|
| `dotNumber`, `companyName`, `shipperName` | Name matches are partial |
| `state` | State where the inspection happened |
| `carrierState` | State of the carrier's physical address |
| `startDate`, `endDate` | `YYYY-MM-DD` |
| `violationTypes[]` | `part_no\|part_no_section`, e.g. `393.9\|H`, `391.11\|B2` |
| `hasViolations`, `hasOos`, `hasDriverViolations`, `hasEquipmentViolations` | `true`/`false` (or `1`/`0`) |
| `inspectionLevel` | `1`–`6`, or `99` |
| `licenseState`, `licenseNumber`, `vin`, `reportNumber`, `inspectionId` | |
| `authorityTypes[]` | `MC`, `MX`, `FF` |
| `insuranceCompanyName` | Partial match |
| `orderBy` | `insp_date`, `viol_total`, `oos_total`, `dot_number`, `report_state`, `shipper_name`, `insp_carrier_name` |
| `orderDirection` | `asc` / `desc` (default `desc`) |
| `page`, `perPage` | Default `perPage` is `25` |

**Response** uses the flat paginator shape (`current_page`, `data`, `total`, `last_page`, `next_page_url`, ...), not `links`/`meta`. Each row has the inspection header fields listed under `/company/{dot}/inspections`, plus `company` and `inspection_violations`.

Example: English Language Proficiency violations (49 CFR 391.11(b)(2)) for one carrier in the last 24 months. Include **both** codes. Since mid-2025 almost all ELP violations are recorded as `11B2-Q` (Tennessee, June 2025 onward: 269 under `11B2-Q` vs 8 under `11B2`), so filtering on `391.11|B2` alone misses nearly all of them:

```
GET /inspections?dotNumber=207380&startDate=2024-12-01
    &violationTypes[]=391.11|B2&violationTypes[]=391.11|B2-Q&perPage=1
```

Read `total`: `0` means no ELP violations.

### `GET /inspection/details`

| Parameter | Notes |
|-----------|-------|
| `inspectionId` | Required |

**Response:** `{ "data": { ...inspection header..., "violations": [...], "equipment": [...], "company": {...}, "insurance_at_inspection": [...] } }`

Each violation has `part_no` (e.g. `"391"`), `part_no_section` (e.g. `"11B2"`), `violation_description`, `violation_category`, `driver_oos`, `vehicle_oos`, `offender` (`driver` / `equipment`), `citation`, `unit_id`.

---

## Company details

All take `{dotNumber}` (integer) in the path.

### `GET /company/{dotNumber}/safety-summary`

| Parameter | Notes |
|-----------|-------|
| `sinceMonths` | Look-back window in months, default `24`, max `60` |

**Response:**

```json
{ "data": {
  "dot_number": "207380",
  "total_inspections": 8, "inspections_with_violations": 4, "inspections_with_oos_violations": 1,
  "total_violations": 4, "violations_count": 6, "total_oos_violations": 1, "oos_violations_count": 2,
  "driver_inspections": 8, "driver_oos_inspections": 0, "driver_oos_rate": 0,
  "vehicle_inspections": 1, "vehicle_oos_inspections": 1, "vehicle_oos_rate": 100,
  "total_crashes": 3, "crashes_with_fatalities": 0, "crashes_with_injuries": 1, "crashes_with_tow_away": 3
} }
```

OOS rates are percentages. For BASIC/SMS data, use V3 `GET /company/{dot}?fields=basic_scores`. It returns the SMS **measures**; `percentiles` is `null` for property carriers because FMCSA doesn't publish them.

### `GET /company/{dotNumber}/inspections`

| Parameter | Notes |
|-----------|-------|
| `sinceMonths` | Default `24` |
| `page`, `perPage` | Default `perPage` is `100` |

Rows include `inspection_id`, `insp_date`, `report_state`, `insp_level_id`, `location_desc`, `shipper_name`, `viol_total`, `oos_total`, `driver_viol_total`, `driver_oos_total`, `vehicle_viol_total`, `vehicle_oos_total`, `hazmat_viol_total`, `hazmat_oos_total`, `gross_comb_veh_wt`, and the `insp_carrier_*` fields. Violation codes are only in `/inspection/details`, or filter with `/inspections?violationTypes[]=...`.

### `GET /company/{dotNumber}/authorities`

Current authority per docket (paginated, default `perPage` 10):

```json
{ "dot_number": "207380", "docket_number": "MC 246450",
  "common_authority_status": "Active", "contract_authority_status": "None", "broker_authority_status": "None",
  "sub_types": { "property": true, "passenger": false, "household_goods": false },
  "status_since_date": "2011-03-21T00:00:00.000000Z" }
```

`status_since_date` is the date of the latest status change, not the original grant. Use `/authority/{docket}/history` for the grant date.

### `GET /company/{dotNumber}/insurances`

Paginated; default `perPage` is 10. Rows have `prefix_docket_number`, `ins_type_code` (e.g. `BI&PD`), `ins_class_code`, `max_cov_amount` and `underl_lim_amount` (in thousands of dollars, e.g. `"01000"` = $1,000,000), `policy_no`, `effective_date`, `ins_form_code`, `name_company`, `is_cancelled`. V2 returns friendlier field names (see `v2-endpoints.md`).

### `GET /company/{dotNumber}/out-of-service-orders`

Paginated (default `perPage` 10). An empty `data` means there are no OOS orders.

### `GET /company/{dotNumber}/enforcement-cases`

FMCSA enforcement cases. Paginated (default `perPage` 10).

### `GET /company/{dotNumber}/contact-details`

```json
{ "data": { "dot_number": "...", "email_address": "...", "phone": "...", "cell_phone": "...", "fax": "...",
  "physical_address": { "street", "city", "state", "zip", "country", "county" },
  "mailing_address": { "...": "same shape" },
  "company_officers": ["...", "..."] } }
```

### `GET /company/{dotNumber}/equipment`

Vehicles seen in inspections (paginated, default `perPage` 100).

| Parameter | Notes |
|-----------|-------|
| `equipmentType` | `truck`, `trailer`, `other` |
| `vin`, `licensePlate`, `licenseState`, `make`, `model`, `unitNumber` | Filters |

Rows have `type`, `sub_type`, `categories[]` (`{slug, name, group}`, e.g. `class_8`), `vin`, `make`, `model`, `year`, `gvwr`, `license_state`, `license_number`, `company_vehicle_number`, `vin_errors`.

### `GET /company/{dotNumber}/vehicles` (deprecated)

Use `/equipment` instead. Rows have `type`, `vin`, `license_plate_state`, `license_plate_number`, `make`, `company_vehicle_number`.

---

## Authority

### `GET /authority/{docketNumber}/history`

Ordered history for an MC/MX/FF docket, e.g. `MC246450` (paginated, default `perPage` 100). Rows have `docket_number`, `dot_number`, `authority_description`, `authority_types` (`common`, `contract`, `broker`, `freight_forwarder`, `temporary` booleans), `authority_sub_types`, and `original_action: { description, served_date }`. The row with `description: "GRANTED"` gives the original grant date, which is what you need for authority tenure.

---

## Equipment

### `GET /equipment/details`

| Parameter | Notes |
|-----------|-------|
| `vin` | Required. (Not `equipmentId`, which returns 422) |

**Response:** `{ "data": { "id", "type", "sub_type", "vin", "make", "model", "year", "gvwr", "license_state", "license_number", "company_vehicle_number", "vin_errors", "trim", "length" } }`

---

## Export

### `GET /export`

Exports a **given list of companies**. It does not accept search filters.

| Parameter | Notes |
|-----------|-------|
| `dot_numbers[]` | DOT numbers to export |
| `file_format` | `json`, `csv`, or `tsv` |

To export a filtered set, page through `/search` to collect DOT numbers, then call `/export`.

---

## Company watches

### `POST /company/{dotNumber}/watch`

Sets the watch types for a company, for the token's user.

```json
{ "watch_types": ["all", "details", "inspections"], "watch_thresholds": [], "note": "Optional note included in watch emails" }
```

All three fields are optional and nullable. Omit `note` to keep the current note; send an empty value to clear it. `watch_thresholds` is an array, but the spec doesn't define its elements. Existing watches show a `threshold_percentage`, so it likely sets alert thresholds; check the website before relying on it.

### `GET /company/{dotNumber}/watch`

The token user's watches for one company.

### `GET /company/watch`

All of the token user's watches. **Response:** `{ "data": [ { "id", "user_id", "company_id", "watch_type", "threshold_percentage", "company": {...}, "created_at", "updated_at" } ] }`
