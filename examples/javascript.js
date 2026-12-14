#!/usr/bin/env node
/**
 * SearchCarriers API — JavaScript / Node.js example
 * Uses the built-in `fetch` API (Node 18+). No external dependencies.
 *
 * Usage:
 *   export SEARCHCARRIERS_API_TOKEN="your_token_here"
 *   node javascript.js
 */

"use strict";

// ---------------------------------------------------------------------------
// Client
// ---------------------------------------------------------------------------

const BASE_V1 = "https://searchcarriers.com/api/v1";
const BASE_V2 = "https://searchcarriers.com/api/v2";
const MAX_RETRIES = 3;

class APIError extends Error {
  constructor(status, body) {
    super(`SearchCarriers API error ${status}: ${body?.message ?? status}`);
    this.status = status;
    this.body = body;
  }
}

class SearchCarriersClient {
  /**
   * @param {string} [token] - API token (defaults to SEARCHCARRIERS_API_TOKEN env var)
   * @param {object} [options]
   * @param {number}  [options.timeoutMs=30000]
   * @param {number}  [options.cacheTtlMs=300000]  - 0 to disable
   */
  constructor(token, options = {}) {
    this.token = token ?? process.env.SEARCHCARRIERS_API_TOKEN;
    if (!this.token) throw new Error("SEARCHCARRIERS_API_TOKEN is not set");
    this.timeoutMs = options.timeoutMs ?? 30_000;
    this.cacheTtlMs = options.cacheTtlMs ?? 300_000;
    this._cache = new Map();
  }

  // ---- V1: Search ---------------------------------------------------------

  /** Super search — main entry point.
   *  @param {object} params - superSearchTerm, dotNumber, docketNumber,
   *    addressState, minPowerUnits, maxPowerUnits, companyTypes[], page, perPage… */
  async search(params = {}) {
    return this._get(BASE_V1, "/search", params);
  }

  async searchByScac(scac, { page = 1, perPage = 10 } = {}) {
    return this._get(BASE_V1, "/search/scac", { scac, page, perPage });
  }

  async searchByVin(vin) {
    return this._get(BASE_V1, `/search/by-vin/${encodeURIComponent(vin)}`, {});
  }

  // ---- V1: Inspections ----------------------------------------------------

  // Search inspections across all carriers. violationTypes use "part|section",
  // e.g. ["391.11|B2", "391.11|B2-Q"] for English-proficiency violations.
  // Uses a flat paginator ("total", "next_page_url").
  async inspections({ dotNumber, startDate, endDate, violationTypes, page = 1, perPage = 25 } = {}) {
    const params = { page, perPage };
    if (dotNumber) params.dotNumber = dotNumber;
    if (startDate) params.startDate = startDate;
    if (endDate) params.endDate = endDate;
    if (violationTypes) params.violationTypes = violationTypes;
    return this._get(BASE_V1, "/inspections", params);
  }

  async inspectionDetails(inspectionId) {
    return this._get(BASE_V1, "/inspection/details", { inspectionId });
  }

  // ---- V1: Company details ------------------------------------------------

  async companyInsurancesV1(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/insurances`, {});
  }

  async companyInspections(dotNumber, { page = 1, perPage = 10 } = {}) {
    return this._get(BASE_V1, `/company/${dotNumber}/inspections`, { page, perPage });
  }

  async companyOutOfServiceOrders(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/out-of-service-orders`, {});
  }

  async companySafetySummary(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/safety-summary`, {});
  }

  async companyAuthorities(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/authorities`, {});
  }

  async companyEquipment(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/equipment`, {});
  }

  // ---- V1: Authority, Equipment, Export, Watches --------------------------

  async authorityHistory(docketNumber) {
    return this._get(BASE_V1, `/authority/${encodeURIComponent(docketNumber)}/history`, {});
  }

  async equipmentDetails(vin) {
    return this._get(BASE_V1, "/equipment/details", { vin });
  }

  // Exports the listed companies (json, csv or tsv). Does not take search filters.
  async export(dotNumbers, { fileFormat = "json" } = {}) {
    return this._get(BASE_V1, "/export", { dot_numbers: [].concat(dotNumbers), file_format: fileFormat });
  }

  async allWatches({ page = 1, perPage = 10 } = {}) {
    return this._get(BASE_V1, "/company/watch", { page, perPage });
  }

  async companyWatch(dotNumber) {
    return this._get(BASE_V1, `/company/${dotNumber}/watch`, {});
  }

  // watchTypes e.g. ["all"] or ["details", "inspections"]
  async addWatch(dotNumber, { watchTypes = ["all"], note } = {}) {
    const body = { watch_types: watchTypes };
    if (note != null) body.note = note;
    return this._post(BASE_V1, `/company/${dotNumber}/watch`, body);
  }

  // ---- V2: Enhanced company details ---------------------------------------

  async companyInsurances(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/insurances`, {});
  }

  async companyServiceAreas(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/service-areas`, {});
  }

  async companyGeoLocation(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/physical-geo-location`, {});
  }

  async companyLogo(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/logo`, {});
  }

  async companyAuthorityStatus(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/common-authority-status`, {});
  }

  // ---- V2: Risk & Vetting -------------------------------------------------

  // Returns a bare array of risk events: { type, message, effective_date, source }
  async riskFactors(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/risk-factors`, {});
  }

  // Runs your account's vetting rules. Stores a new report on every call (HTTP 201).
  async vettingReport(dotNumber) {
    return this._get(BASE_V2, `/company/${dotNumber}/vetting-report`, {});
  }

  // Self-reported truck, trailer and driver counts. The path has no DOT number;
  // pass dotNumber or docketNumber. Returns { dot_number, name, trucks, trailers, drivers }.
  async truckDriverTrailerCount({ dotNumber, docketNumber } = {}) {
    const params = {};
    if (dotNumber) params.dotNumber = dotNumber;
    if (docketNumber) params.docketNumber = docketNumber;
    return this._get(BASE_V2, "/company/truck-driver-trailer-count", params);
  }

  // ELP-related out-of-service violation in the trailing 24 months.
  async hasElpOosHistory(dotNumber) {
    const r = await this._get(BASE_V2, `/company/${dotNumber}/risk-factor/has-elp-oos-history`, {});
    return r["has-elp-oos-history"];
  }

  // ---- Pagination helper --------------------------------------------------

  /** Async generator: yields every page of results for a search query. */
  async *paginateAll(params = {}) {
    let page = 1;
    while (true) {
      const result = await this.search({ ...params, page });
      yield result.data;
      if (!result.links.next) break;
      page++;
    }
  }

  // ---- Internal helpers ---------------------------------------------------

  _buildQuery(params) {
    const parts = [];
    for (const [key, value] of Object.entries(params)) {
      if (Array.isArray(value)) {
        for (const v of value) parts.push(`${encodeURIComponent(key + "[]")}=${encodeURIComponent(v)}`);
      } else if (value != null) {
        parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(value)}`);
      }
    }
    return parts.length ? "?" + parts.join("&") : "";
  }

  async _get(base, path, params) {
    const url = `${base}${path}${this._buildQuery(params)}`;

    // Simple in-memory cache
    if (this.cacheTtlMs > 0) {
      const cached = this._cache.get(url);
      if (cached && Date.now() - cached.ts < this.cacheTtlMs) return cached.data;
    }

    const data = await this._request("GET", url);
    if (this.cacheTtlMs > 0) this._cache.set(url, { data, ts: Date.now() });
    return data;
  }

  async _post(base, path, body) {
    const url = `${base}${path}`;
    return this._request("POST", url, body);
  }

  async _request(method, url, body = null) {
    for (let attempt = 0; attempt <= MAX_RETRIES; attempt++) {
      const controller = new AbortController();
      const timer = setTimeout(() => controller.abort(), this.timeoutMs);

      let response;
      try {
        response = await fetch(url, {
          method,
          signal: controller.signal,
          headers: {
            Authorization: `Bearer ${this.token}`,
            Accept: "application/json",
            "Content-Type": "application/json",
          },
          ...(body != null ? { body: JSON.stringify(body) } : {}),
        });
      } finally {
        clearTimeout(timer);
      }

      // Warn on low rate limit
      const remaining = response.headers.get("X-RateLimit-Remaining");
      if (remaining != null && Number(remaining) < 20) {
        console.warn(`[rate limit] Only ${remaining} requests remaining`);
      }

      if (response.status === 429) {
        const wait = Number(response.headers.get("Retry-After") ?? 2 ** attempt);
        console.warn(`[rate limit] Retry in ${wait}s (attempt ${attempt + 1}/${MAX_RETRIES})`);
        await sleep(wait * 1000);
        continue;
      }

      if (!response.ok) {
        const errBody = await response.json().catch(() => ({ message: response.statusText }));
        throw new APIError(response.status, errBody);
      }

      const type = response.headers.get("Content-Type") ?? "";
      return type.includes("json") ? response.json() : response.text();
    }

    throw new APIError(429, { message: "Max retries exceeded" });
  }
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

async function main() {
  const client = new SearchCarriersClient();

  // 1. Super search
  console.log("=== Super Search ===");
  const results = await client.search({ superSearchTerm: "interstate trucking", perPage: 5 });
  console.log(`Total results: ${results.meta.total}`);
  for (const c of results.data) {
    console.log(`  ${c.legal_name} | DOT ${c.dot_number} | ${c.phy_state}`);
  }

  const profile = results.data[0];
  if (!profile) return;
  const dot = profile.dot_number;

  console.log();

  // 2. Fleet size
  console.log(`=== Fleet for DOT ${dot} ===`);
  const fleet = await client.truckDriverTrailerCount({ dotNumber: dot });
  console.log(`  Trucks: ${fleet.trucks}  Trailers: ${fleet.trailers}  Drivers: ${fleet.drivers}`);
  console.log(`  ELP out-of-service history (24 mo): ${await client.hasElpOosHistory(dot)}`);

  console.log();

  // 3. Authority status
  console.log("=== Authority Status ===");
  for (const a of (await client.companyAuthorityStatus(dot)).data) {
    console.log(`  ${a.docket_number}: ${a.common_status} since ${a.common_status_since}`);
  }

  console.log();

  // 4. Safety summary (24 months)
  console.log("=== Safety Summary ===");
  const s = (await client.companySafetySummary(dot)).data;
  console.log(`  Inspections: ${s.total_inspections}  Driver OOS: ${s.driver_oos_rate}%  Vehicle OOS: ${s.vehicle_oos_rate}%  Crashes: ${s.total_crashes}`);

  console.log();

  // 5. Risk events
  console.log("=== Risk Factors ===");
  const risk = await client.riskFactors(dot);
  if (risk.length === 0) console.log("  (none)");
  for (const f of risk) console.log(`  - [${f.type}] ${f.message}`);

  console.log();

  // 6. Watch a carrier. This changes your account, so it only runs when DEMO_ADD_WATCH=1
  if (process.env.DEMO_ADD_WATCH === "1") {
    console.log("=== Watch a Carrier ===");
    const watch = await client.addWatch(dot, { watchTypes: ["all"], note: "Monitoring for changes" });
    console.log("  Watch added:", JSON.stringify(watch, null, 2));
  }

  console.log();

  // 7. Paginate with async generator (limit to 3 pages for demo)
  console.log("=== Paginating Results ===");
  let count = 0;
  let pageNum = 0;
  for await (const page of client.paginateAll({ superSearchTerm: "trucking", perPage: 50 })) {
    pageNum++;
    count += page.length;
    console.log(`  Page ${pageNum}: ${page.length} records (${count} total)`);
    if (pageNum >= 3) {
      console.log("  (stopping at page 3 for demo)");
      break;
    }
  }
}

main().catch((err) => {
  console.error("Error:", err.message);
  if (err.body?.errors) {
    for (const [field, messages] of Object.entries(err.body.errors)) {
      console.error(`  ${field}: ${messages.join(", ")}`);
    }
  }
  process.exit(1);
});
