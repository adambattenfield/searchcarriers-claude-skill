# V3 API Reference

Base: `https://searchcarriers.com/api/v3`. Source: the official V3 OpenAPI spec (`https://searchcarriers.com/developer/v3`, behind a browser login), with key endpoints checked against the live API on 2026-12-13.

V3 is the current API for search and company profiles. It adds field-selectable company details, batch lookups of 100 companies per request, crashes, associated entities, and a qualification rules engine (rulesets you define and run per carrier).

---

## Search

### `GET /search`

Same filters as V1 `/search` (see `v1-endpoints.md`), plus `dotStatus` and city-based lanes. The allowed values are fixed and **case-sensitive**:

| Filter | Values |
|--------|--------|
| `dotStatus` | `Active`, `Inactive` (or `A`, `I`) |
| `companyTypes[]` | `Broker`, `Carrier`, `Freight Forwarder`, `Shipper`, `Registrant`, `Intermodal Equipment Provider`, `Cargo Tank` |
| `includeAuthorities[]` / `excludeAuthorities[]` | `Broker`, `Common`, `Contract` |
| `includeOperationTypes[]` / `excludeOperationTypes[]` | `Authorized for Hire`, `Exempt for Hire`, `Private Property`, `Private Passenger Business`, `Private Passenger Nonbusiness`, `Migrant`, `U.S. Mail`, `Federal Government`, `State Government`, `Local Government`, `Indian Tribe` |
| `includeCargoCarried[]` | `genfreight`, `household`, `metalsheet`, `motoveh`, `drivetow`, `logpole`, `bldgmat`, `mobilehome`, `machlrg`, `produce`, `liqgas`, `intermodal`, `passengers`, `oilfield`, `livestock`, `grainfeed`, `coalcoke`, `meat`, `garbage`, `usmail`, `chem`, `drybulk`, `coldfood`, `beverages`, `paperprod`, `utility`, `farmsupp`, `construct`, `waterwell`, `cargoothr` |
| `includeEquipmentTypes[]` | Truck class `class_1`–`class_8`; truck type `truck_tractor`, `sleeper_cab`, `day_cab`, `dump_truck`, `straight_truck`, `box_truck`, `pickup`, `bus`; trailer type `reefer`, `dry_van`, `flatbed`, `step_deck`, `lowboy`, `tanker`, `hopper`, `dump_trailer`, `car_hauler`, `livestock`, `intermodal_chassis`, `utility_trailer`, `equipment_trailer`, `logging_trailer`, `dolly`. New types may be added, so fetch `GET /equipment-types` at runtime |
| `safetyScorePresent`, `cargoInsurancePresent` | `true`, `false` |
| `minAuthorityAge` / `maxAuthorityAge` | Age of the **oldest** authority in months (20 years = `240`) |
| `laneOriginCity` / `laneDestinationCity` | Need the matching `...State`; add `...RadiusMiles` (1–500) for metro coverage |

The other filters are as in V1: `superSearchTerm`, `dotNumber`, `docketNumber`, `radiusZipcode`/`radiusMiles` (max 500), `addressState`, `addressCity`, `min`/`maxPowerUnits`, `min`/`maxTrailers`, `min`/`maxBipdCoverage`, `dotRegisteredSince`/`Before`, `latestAuthorityGrantedSince`/`Before`, `lane*` (state, county GEOID, lat/lng/radius), `page`, `perPage` (max 100).

**Response:** `{ data, links, meta }`. Rows are slimmer than V1:

```json
{ "dot_number": "8350", "legal_name": "SADLER BROS TRUCKING & LEASING CO INC", "dba_name": "", "docket_numbers": ["MC 215314"],
  "dot_status": "Active", "entity_types": ["Carrier"], "operation_type": "Interstate",
  "power_units": 93, "truck_units": "93", "trailer_units": 183, "bus_units": "0",
  "physical_address": { "street", "city", "state", "zip", "country" }, "mailing_address": { "...": "..." },
  "contact": { "email_address", "phone", "cell_phone", "fax" } }
```

For cargo, driver and owned/leased breakdowns, use V1 `/search` rows (the full census record) or V3 company details.

---

## Company details

### `GET /company/{dotNumber}`
### `GET /company/docket/{docketNumber}`

The same response, looked up by DOT or by MC/MX/FF docket. Without `fields`, only base data comes back: `dot_number`, `legal_name`, `dba_name`, `dot_status`, `dot_registered_date`, `power_units`, `truck_units`, `trailer_units`, `bus_units`, `reported_mileage`, `reported_mileage_year`, `operation_type`, `docket_numbers`, `physical`, ...

Add sections with `fields` (comma-separated, max 1000 chars):

| Group | Sections |
|-------|----------|
| Core | `contact`, `logo` |
| Safety & inspections | `inspections`, `safety`, `oos_orders`, `oos_percents` |
| Authority & insurance | `authorities`, `insurance` |
| Operations | `equipment`, `service_areas` |
| Compliance (plan-dependent) | `risk_factors`, `basic_scores`, `vetting_report` |

Pick sub-fields with parentheses: `fields=inspections(insp_date,report_state),equipment(vin,make)`.

Verified section shapes:

```json
"safety": { "total_inspections": 8, "driver_inspections": 8, "vehicle_inspections": 1,
  "driver_oos_rate": 0, "vehicle_oos_rate": 100,
  "driver_oos_rate_numerator": 0, "driver_oos_rate_denominator": 8,
  "vehicle_oos_rate_numerator": 1, "vehicle_oos_rate_denominator": 1,
  "total_crashes": 3, "crashes_with_fatalities": 0, "crashes_with_injuries": 1, "crashes_with_tow_away": 3,
  "safety_rating": "satisfactory", "safety_rating_date": "1987-10-15", "...": "..." },
"oos_percents": { "driver": 0, "vehicle": 100 },
"basic_scores": {
  "measures": {
    "unsafe_driving":        { "measure": "0.12", "inspections_with_violations": 1 },
    "hours_of_service":      { "measure": "0.00", "inspections_with_violations": 0 },
    "driver_fitness":        { "measure": "0.00", "inspections_with_violations": 0 },
    "controlled_substances": { "measure": "0.00", "inspections_with_violations": 0 },
    "vehicle_maintenance":   { "measure": "5.00", "inspections_with_violations": 1 } },
  "percentiles": null, "iss_score": null },
"risk_factors": [ { "type": "mcs150_overdue", "message": "...", "effective_date": "..." } ]
```

**BASIC percentiles are `null` for property carriers.** FMCSA doesn't publish them; only the carrier can see its own. The SMS **measures** are returned and can be thresholded.

### `POST /companies/batch`

Company details for **up to 100 DOT numbers per request**. It counts as **one** request against both the rate limit and the monthly quota.

```json
{ "dot_numbers": ["207380", "35616", "USDOT 1911857"], "fields": "safety,basic_scores,oos_percents" }
```

```json
{ "data": [ { "input": "207380", "dot_number": "207380", "status": "found", "company": { "...": "same as GET /company/{dot}" } },
            { "input": "abc", "dot_number": null, "status": "invalid", "company": null } ],
  "meta": { "request_id": "...", "requested": 4, "found": 2, "not_found": 1, "invalid": 1, "max_batch_size": 100 } }
```

- **Order:** results come back in input order. `status` is `found`, `not_found` or `invalid`.
- **Bad input:** one bad DOT number never fails the batch. More than 100 numbers, or an empty list, returns 422.
- **Vetting:** vetting reports are not supported in batch.

### `GET /company/{dotNumber}/crashes`

Crashes in the trailing 24 months, newest first. Filters: `has_injuries`, `has_fatalities` (`true`/`false`); `perPage` max 50. Rows have `report`, `location`, `conditions`, `vehicle`, `fatalities`, `injuries`, `vehicles_involved`, `tow_away`, `hazardous_materials_released`, `federal_recordable`, `state_recordable`, `event_description`.

### `GET /company/{dotNumber}/equipment`

Same filters as V1 equipment (`equipmentType`, `vin`, `licensePlate`, `licenseState`, `make`, `model`, `unitNumber`, `page`, `perPage`; max 50, default 50). Rows have `vin`, `type`, `make`, `model`, `year`, `license_state`, `license_number`, `last_seen_date`, `classifications`. They are ordered by most recently inspected.

### `POST /company/{dotNumber}/associated-entities`

Companies linked to this one through shared officers, emails, email domains, phones, equipment (VIN or plate) and addresses. Available on the Compliance and Signals API plans.

- **Async:** the first call returns **HTTP 202** with `status: "processing"`. Repeat every 10–30 seconds until `status: "completed"` (HTTP 200). Results less than 7 days old return immediately.
- **Quota:** only `completed` responses count against the monthly quota. `failed` means retry after 15 minutes.
- **Response:** `{ "data": { "dot_number", "status", "completed_at", "companies": [ { ..., "association_level": "high|medium|low", "links": [ { "type", "strength": "strong|normal|weak" } ] } ] } }`

---

## Catalogs

| Endpoint | Returns |
|----------|---------|
| `GET /equipment-types` (`group` optional: `truck_class`, `truck_type`, `trailer_type`) | `[{ slug, name, group }]`, the valid `includeEquipmentTypes[]` slugs |
| `GET /risk-factor-types` | `[{ type, label, description, source }]`, every risk-factor `type` |
| `GET /qualification-rules` | `[{ key, label, risk_label, pass_label, description, category, outcomes, settings_schema, is_async }]`, the 39 rule types you can put in a ruleset |

Rule categories and keys, as of 2026-12-13:

- **Authority & Status:** `interstate_authority_active`, `interstate_authority_pending_revocation`, `broker_authority_active`, `no_active_broker_authority`, `dot_inactive`, `not_authorized_for_hire`, `not_authorized_to_transport_freight`, `oos`
- **Authority Age:** `authority_active_under_days` (setting `withinDays`), `authority_granted_last_90_days`, `authority_granted_90_to_365_days`, `dot_granted_last_90_days`, `dot_granted_90_to_365_days`, `authority_granted_no_inspections`
- **Coverage & Equipment:** `cargo_type_match` (`types`), `equipment_type_match` (`types`), `insurance_company_match` (`companies`)
- **Identity & Fraud:** `strong_company_associations_exceed` (async, `threshold`), `multiple_address_matches`, `multiple_email_matches`, `multiple_phone_matches`, `multiple_fax_matches` (`threshold`), `contact_info_changes_recent` (`withinDays`)
- **SMS Measures:** `sms_measure_unsafe_driving`, `sms_measure_hos`, `sms_measure_driver_fitness`, `sms_measure_controlled_substances`, `sms_measure_vehicle_maintenance` (`threshold`, default 50)
- **SMS Percentiles:** the same five BASICs as `sms_percentile_*` (`threshold` 0–100, default 75). These can't evaluate when percentiles are `null` (property carriers).
- **Safety & Compliance:** `driver_oos_higher_than_average`, `vehicle_oos_higher_than_average`, `crash_per_truck_ratio_high`, `safety_rating_conditional`, `safety_rating_unsatisfactory`, `number_of_trucks_less_than_one`

Each rule has `outcomes` `["review","fail"]`. You choose which applies when the rule is met (`outcome_when_met`).

---

## Qualifications (rulesets)

Rulesets are saved, named lists of rules, owned personally (`scope: "personal"`) or by your team (`scope: "team"`, which needs admin/manager rights or a team API key).

| Method | Path | Notes |
|--------|------|-------|
| `GET` | `/qualifications` (`scope` optional) | Your personal and current-team rulesets |
| `POST` | `/qualifications` | Body: `{ name*, description, icon, is_enabled, rules*: [ { rule*, outcome_when_met*, settings } ], scope* }`. Array order sets rule order. `settings` holds the rule's setting keys from `settings_schema` (e.g. `{"withinDays": 90}`); omit it for no settings or defaults. The spec types `settings` as an array but its text says `{}` is accepted, so check the exact shape against the live API before writing rulesets. Limits: 25 personal and 50 team rulesets, 50 rules per ruleset, each rule type once |
| `GET` | `/qualifications/{uuid}` | One ruleset, with `rules`, `version`, `permissions` |
| `PUT` | `/qualifications/{uuid}` | **Overwrites** `name`, `description`, `icon`, `rules` (omitted fields reset); `is_enabled` is kept if omitted |
| `DELETE` | `/qualifications/{uuid}` | Soft delete; past reports remain |
| `POST` | `/qualifications/{uuid}/rules` | Append one rule: `{ rule, settings, outcome_when_met }` |
| `PUT` | `/qualifications/{uuid}/rules/{rule}` | Update one rule's `settings` / `outcome_when_met` |
| `DELETE` | `/qualifications/{uuid}/rules/{rule}` | Remove one rule |

### `GET /company/{dotNumber}/qualifications?uuids=<uuid>,<uuid>`

Runs up to 20 rulesets against a carrier, synchronously.

```json
{ "data": { "dot_number": "...", "is_complete": true, "has_processing_rules": false, "retry_after_seconds": null,
  "qualifications": { "<uuid>": { "result": "pass|review|fail|processing", "is_final": true, "...": "rule-by-rule results" } } } }
```

If `is_complete` is false, wait `retry_after_seconds` (also sent as the `Retry-After` header) and call again. Every call counts toward rate limits and usage.
