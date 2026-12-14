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

    def inspections(self, dot_number: int | None = None, start_date: str | None = None,
                    end_date: str | None = None, violation_types: list[str] | None = None,
                    page: int = 1, per_page: int = 25) -> dict:
        """Search inspections across all carriers.

        violation_types use "part|section", e.g. ["391.11|B2", "391.11|B2-Q"] for
        English-proficiency violations. Uses a flat paginator ("total", "next_page_url").
        Array params need "[]" in the key, because requests repeats keys without brackets.
        """
        params: dict = {"page": page, "perPage": per_page}
        if dot_number:
            params["dotNumber"] = dot_number
        if start_date:
            params["startDate"] = start_date
        if end_date:
            params["endDate"] = end_date
        if violation_types:
            params["violationTypes[]"] = violation_types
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

    def equipment_details(self, vin: str) -> dict:
        return self._get(BASE_V1, "/equipment/details", params={"vin": vin})

    def export(self, dot_numbers: list[int | str], file_format: str = "json"):
        """Export the listed companies (json, csv or tsv). Does not take search filters."""
        return self._get(BASE_V1, "/export",
                         params={"dot_numbers[]": dot_numbers, "file_format": file_format})

    def all_watches(self, page: int = 1, per_page: int = 10) -> dict:
        return self._get(BASE_V1, "/company/watch", params={"page": page, "perPage": per_page})

    def company_watch(self, dot_number: int) -> dict:
        return self._get(BASE_V1, f"/company/{dot_number}/watch", params={})

    def add_watch(self, dot_number: int, watch_types: list[str] | None = None,
                  note: str | None = None) -> dict:
        """watch_types e.g. ["all"] or ["details", "inspections"]."""
        body: dict = {"watch_types": watch_types or ["all"]}
        if note is not None:
            body["note"] = note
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

    def company_authority_status(self, dot_number: int) -> dict:
        return self._get(BASE_V2, f"/company/{dot_number}/common-authority-status", params={})

    # ---- V2: Risk & Vetting ------------------------------------------------

    def risk_factors(self, dot_number: int) -> list:
        """Returns a bare list of risk events: {type, message, effective_date, source}."""
        return self._get(BASE_V2, f"/company/{dot_number}/risk-factors", params={})

    def vetting_report(self, dot_number: int) -> dict:
        """Runs your account's vetting rules. Stores a new report on every call (HTTP 201)."""
        return self._get(BASE_V2, f"/company/{dot_number}/vetting-report", params={})

    def truck_driver_trailer_count(self, dot_number: int | None = None,
                                   docket_number: str | None = None) -> dict:
        """Self-reported truck, trailer and driver counts. The path has no DOT number;
        pass dot_number or docket_number. Returns {dot_number, name, trucks, trailers, drivers}."""
        params: dict = {}
        if dot_number:
            params["dotNumber"] = dot_number
        if docket_number:
            params["docketNumber"] = docket_number
        return self._get(BASE_V2, "/company/truck-driver-trailer-count", params=params)

    def has_elp_oos_history(self, dot_number: int) -> bool:
        """ELP-related out-of-service violation in the trailing 24 months."""
        return self._get(BASE_V2, f"/company/{dot_number}/risk-factor/has-elp-oos-history",
                         params={})["has-elp-oos-history"]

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

            if "json" in response.headers.get("Content-Type", ""):
                return response.json()
            return response.text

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

    profile = results["data"][0] if results["data"] else None
    if profile:
        dot = profile["dot_number"]

        # 2. Fleet size
        print(f"=== Fleet for DOT {dot} ===")
        fleet = client.truck_driver_trailer_count(dot_number=dot)
        print(f"  Trucks: {fleet['trucks']}  Trailers: {fleet['trailers']}  Drivers: {fleet['drivers']}")
        print(f"  ELP out-of-service history (24 mo): {client.has_elp_oos_history(dot)}")

        print()

        # 3. Authority status
        print("=== Authority Status ===")
        for a in client.company_authority_status(dot)["data"]:
            print(f"  {a['docket_number']}: {a['common_status']} since {a['common_status_since']}")

        print()

        # 4. Safety summary (24 months)
        print("=== Safety Summary ===")
        s = client.company_safety_summary(dot)["data"]
        print(f"  Inspections: {s['total_inspections']}  Driver OOS: {s['driver_oos_rate']}%  "
              f"Vehicle OOS: {s['vehicle_oos_rate']}%  Crashes: {s['total_crashes']}")

        print()

        # 5. Risk events
        print("=== Risk Factors ===")
        risk = client.risk_factors(dot)
        if not risk:
            print("  (none)")
        for f in risk:
            print(f"  - [{f['type']}] {f['message']}")

        print()

        # 6. Geographic location
        print("=== Geo Location ===")
        try:
            geo = client.company_geo_location(dot)["data"]
            print(f"  Lat/Lng: {geo.get('latitude')}, {geo.get('longitude')}")
            print(f"  Address: {geo.get('full_address')}")
        except APIError as e:
            print(f"  (not available: {e})")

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
