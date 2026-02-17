#!/usr/bin/env python3
"""
SearchCarriers API — Python example
Requires: requests  (pip install requests)

Usage:
    export SEARCHCARRIERS_API_TOKEN="your_token_here"
    python python.py
"""

import os
import time
import requests

# ---------------------------------------------------------------------------
# Client
# ---------------------------------------------------------------------------

BASE_V1 = "https://searchcarriers.com/api/v1"
BASE_V2 = "https://searchcarriers.com/api/v2"

MAX_RETRIES = 3


class APIError(Exception):
    def __init__(self, status: int, body: dict):
        self.status = status
        self.body = body
        msg = body.get("message", f"HTTP {status}") if isinstance(body, dict) else str(body)
        super().__init__(f"SearchCarriers API error {status}: {msg}")


class SearchCarriersClient:
    def __init__(self, token: str | None = None):
        self.token = token or os.environ["SEARCHCARRIERS_API_TOKEN"]
        self.session = requests.Session()
        self.session.headers.update({
            "Authorization": f"Bearer {self.token}",
            "Accept": "application/json",
            "Content-Type": "application/json",
        })

    # ---- V1: Search --------------------------------------------------------

    def search(self, **params) -> dict:
        """Super search. Use superSearchTerm, dotNumber, docketNumber,
        addressState, minPowerUnits, maxPowerUnits, page, perPage, etc."""
        return self._get(BASE_V1, "/search", params=params)

    def search_by_scac(self, scac: str, page: int = 1, per_page: int = 10) -> dict:
        return self._get(BASE_V1, "/search/scac", params={"scac": scac, "page": page, "perPage": per_page})

    def search_by_vin(self, vin: str) -> dict:
        return self._get(BASE_V1, f"/search/by-vin/{vin}", params={})

    # ---- V1: Inspections ---------------------------------------------------

    def inspections(self, dot_number: int | None = None, inspection_date: str | None = None,
                    page: int = 1, per_page: int = 10) -> dict:
        params: dict = {"page": page, "perPage": per_page}
        if dot_number:
            params["dotNumber"] = dot_number
        if inspection_date:
            params["inspectionDate"] = inspection_date
        return self._get(BASE_V1, "/inspections", params=params)

    def inspection_details(self, inspection_id: str) -> dict:
        return self._get(BASE_V1, "/inspection/details", params={"inspectionId": inspection_id})

    # ---- V1: Company details -----------------------------------------------

    def company_insurances_v1(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/insurances", params={})

    def company_inspections(self, dot_number: int, page: int = 1, per_page: int = 10) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/inspections",
                         params={"page": page, "perPage": per_page})

    def company_out_of_service_orders(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/out-of-service-orders", params={})

    def company_safety_summary(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/safety-summary", params={})

    def company_authorities(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/authorities", params={})

    def company_equipment(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/equipment", params={})

    # ---- V1: Authority, Equipment, Export, Watches -------------------------

    def authority_history(self, docket_number: str) -> dict:
        return self._get(BASE_V1, f"/authority/{docket_number}/history", params={})

    def equipment_details(self, equipment_id: str) -> dict:
        return self._get(BASE_V1, "/equipment/details", params={"equipmentId": equipment_id})

    def export(self, format: str = "json", **filters) -> dict:
        return self._get(BASE_V1, "/export", params={"format": format, **filters})

    def all_watches(self, page: int = 1, per_page: int = 10) -> dict:
        return self._get(BASE_V1, "/company/watch", params={"page": page, "perPage": per_page})

    def company_watch(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/watch", params={})

    def add_watch(self, dot_number: int, notes: str | None = None, alert_email: bool = True) -> dict:
        body: dict = {"alertEmail": alert_email}
        if notes:
            body["notes"] = notes
        return self._post(BASE_V1, f"/company/{dot_number}/watch", json=body)

    # ---- V2: Enhanced company details --------------------------------------

    def company_insurances(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/insurances", params={})

    def company_service_areas(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/service-areas", params={})

    def company_geo_location(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/physical-geo-location", params={})

    def company_logo(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/logo", params={})

    def company_fleet_count(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/truck-trailer-driver-count", params={})

    def company_authority_status(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/common-authority-status", params={})

    # ---- V2: Risk & Vetting ------------------------------------------------

    def risk_factors(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/risk-factors", params={})

    def vetting_report(self, dot_number: int, include_insurance: bool = True,
                       include_inspections: bool = True, include_risk_factors: bool = True,
                       include_safety_rating: bool = True) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/vetting-report", params={
            "includeInsurance":    include_insurance,
            "includeInspections":  include_inspections,
            "includeRiskFactors":  include_risk_factors,
            "includeSafetyRating": include_safety_rating,
        })

    # ---- Internal helpers --------------------------------------------------

    def _get(self, base: str, path: str, params: dict) -> dict:
        url = f"{base}{path}"
        return self._request("GET", url, params=params)

    def _post(self, base: str, path: str, json: dict) -> dict:
        url = f"{base}{path}"
        return self._request("POST", url, json=json)

    def _request(self, method: str, url: str, **kwargs) -> dict:
        for attempt in range(MAX_RETRIES + 1):
            response = self.session.request(method, url, timeout=30, **kwargs)

            # Warn on approaching rate limit
            remaining = response.headers.get("X-RateLimit-Remaining")
            if remaining and int(remaining) < 20:
                print(f"[warn] Rate limit low: {remaining} requests remaining")

            if response.status_code == 429:
                wait = int(response.headers.get("Retry-After", 2 ** attempt))
                print(f"[rate limit] Retrying in {wait}s (attempt {attempt + 1}/{MAX_RETRIES})")
                time.sleep(wait)
                continue

            if not response.ok:
                try:
                    body = response.json()
                except Exception:
                    body = {"message": response.text}
                raise APIError(response.status_code, body)

            return response.json()

        raise APIError(429, {"message": "Max retries exceeded"})

    def paginate_all(self, **search_params):
        """Generator: yield every page of results for a search query."""
        page = 1
        while True:
            result = self.search(page=page, **search_params)
            yield result["data"]
            if result["links"].get("next") is None:
                break
            page += 1


# ---------------------------------------------------------------------------
# Demo
# ---------------------------------------------------------------------------

def main():
    client = SearchCarriersClient()

    # 1. Super search
    print("=== Super Search ===")
    results = client.search(superSearchTerm="interstate trucking", perPage=5)
    print(f"Total results: {results['meta']['total']}")
    for c in results["data"]:
        print(f"  {c['legal_name']} | DOT {c['dot_number']} | {c['phy_state']}")

    print()

    # 2. Vetting report for the first result
    dot = results["data"][0]["dot_number"] if results["data"] else None
    if dot:
        print(f"=== Vetting Report for DOT {dot} ===")
        report = client.vetting_report(dot)
        print(f"  Score:          {report.get('vettingScore')}")
        print(f"  Recommendation: {report.get('recommendation')}")

        print()

        # 3. Authority status
        print("=== Authority Status ===")
        auth = client.company_authority_status(dot)
        print(f"  Active: {auth.get('active')}")
        print(f"  Status: {auth.get('status')}")

        print()

        # 4. Fleet count
        print("=== Fleet Count ===")
        fleet = client.company_fleet_count(dot)
        print(f"  Trucks:   {fleet.get('trucks')}")
        print(f"  Trailers: {fleet.get('trailers')}")
        print(f"  Drivers:  {fleet.get('drivers')}")

        print()

        # 5. Risk factors
        print("=== Risk Factors ===")
        risk = client.risk_factors(dot)
        print(f"  Overall score: {risk.get('overallRiskScore')}")
        for f in risk.get("riskFactors", []):
            print(f"  - [{f['severity']}] {f['factor']}: {f['description']}")

        print()

        # 6. Geographic location
        print("=== Geo Location ===")
        geo = client.company_geo_location(dot)
        print(f"  Lat/Lng: {geo.get('latitude')}, {geo.get('longitude')}")
        print(f"  Address: {geo.get('address')}, {geo.get('city')}, {geo.get('state')}")

    # 7. Paginate with generator (limit to 3 pages for demo)
    print()
    print("=== Paginating Results ===")
    count = 0
    for page_num, page_data in enumerate(client.paginate_all(superSearchTerm="trucking", perPage=50), 1):
        count += len(page_data)
        print(f"  Page {page_num}: {len(page_data)} records ({count} total fetched)")
        if page_num >= 3:
            print("  (stopping at page 3 for demo)")
            break


if __name__ == "__main__":
    main()
