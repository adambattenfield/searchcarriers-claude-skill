// SearchCarriers API — Go example (net/http, standard library only)
//
// Usage:
//
//	export SEARCHCARRIERS_API_TOKEN="your_token_here"
//	go run go.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const (
	BaseV1     = "https://searchcarriers.com/api/v1"
	BaseV2     = "https://searchcarriers.com/api/v2"
	MaxRetries = 3
)

// ---------------------------------------------------------------------------
// Errors
// ---------------------------------------------------------------------------

// APIError is returned for non-2xx responses.
type APIError struct {
	StatusCode int
	Body       map[string]interface{}
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("SearchCarriers API error %d", e.StatusCode)
	if m, ok := e.Body["message"].(string); ok {
		msg += ": " + m
	}
	return msg
}

// ---------------------------------------------------------------------------
// Response shapes (partial — extend as needed)
// ---------------------------------------------------------------------------

type PaginatedResponse struct {
	Data  []map[string]interface{} `json:"data"`
	Links struct {
		First string  `json:"first"`
		Last  string  `json:"last"`
		Prev  *string `json:"prev"`
		Next  *string `json:"next"`
	} `json:"links"`
	Meta struct {
		CurrentPage int `json:"current_page"`
		From        int `json:"from"`
		LastPage    int `json:"last_page"`
		PerPage     int `json:"per_page"`
		To          int `json:"to"`
		Total       int `json:"total"`
	} `json:"meta"`
}

// GET /v2/company/{dot}/physical-geo-location returns {"data": GeoLocation}.
// Coordinates come back as strings.
type GeoLocation struct {
	Latitude     string `json:"latitude"`
	Longitude    string `json:"longitude"`
	StreetNumber string `json:"street_number"`
	StreetName   string `json:"street_name"`
	City         string `json:"city"`
	State        string `json:"state"`
	Zipcode      string `json:"zipcode"`
	FullAddress  string `json:"full_address"`
}

// GET /v2/company/{dot}/common-authority-status returns {"data": []AuthorityStatus}, one per docket.
type AuthorityStatus struct {
	DocketNumber      string `json:"docket_number"`
	CommonStatus      string `json:"common_status"`
	CommonStatusSince string `json:"common_status_since"`
}

// GET /v1/company/{dot}/safety-summary returns {"data": SafetySummary} (24-month window by default).
type SafetySummary struct {
	DotNumber          string  `json:"dot_number"`
	TotalInspections   int     `json:"total_inspections"`
	DriverInspections  int     `json:"driver_inspections"`
	VehicleInspections int     `json:"vehicle_inspections"`
	DriverOOSRate      float64 `json:"driver_oos_rate"`
	VehicleOOSRate     float64 `json:"vehicle_oos_rate"`
	TotalCrashes       int     `json:"total_crashes"`
	CrashesFatal       int     `json:"crashes_with_fatalities"`
	CrashesInjury      int     `json:"crashes_with_injuries"`
	CrashesTowAway     int     `json:"crashes_with_tow_away"`
}

// GET /v2/company/{dot}/risk-factors returns a bare JSON array of these.
type RiskFactor struct {
	Type          string `json:"type"`
	Message       string `json:"message"`
	EffectiveDate string `json:"effective_date"`
	Source        string `json:"source"`
}

// GET /v2/company/{dot}/vetting-report returns {"data": VettingReport} with HTTP 201.
type VettingReport struct {
	ReportID      int    `json:"report_id"`
	DotNumber     string `json:"dot_number"`
	OverallResult string `json:"overall_result"` // "pass" or "fail"
	Evaluations   []struct {
		ID     int    `json:"id"`
		Rule   string `json:"rule"`
		Result string `json:"result"`
	} `json:"evaluations"`
	CreatedAt string `json:"created_at"`
}

// GET /v2/company/truck-driver-trailer-count returns self-reported counts (not wrapped in "data").
type FleetCount struct {
	DotNumber int    `json:"dot_number"`
	Name      string `json:"name"`
	Trucks    int    `json:"trucks"`
	Trailers  int    `json:"trailers"`
	Drivers   int    `json:"drivers"`
}

// ---------------------------------------------------------------------------
// Client
// ---------------------------------------------------------------------------

type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	if token == "" {
		token = os.Getenv("SEARCHCARRIERS_API_TOKEN")
	}
	if token == "" {
		panic("SEARCHCARRIERS_API_TOKEN is not set")
	}
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ---- V1: Search -----------------------------------------------------------

// Search performs the super search. Pass query parameters as url.Values.
// Key params: superSearchTerm, dotNumber, docketNumber, addressState,
// minPowerUnits, maxPowerUnits, page, perPage, companyTypes[] (repeated), etc.
func (c *Client) Search(params url.Values) (*PaginatedResponse, error) {
	body, err := c.get(BaseV1, "/search", params)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) SearchBySCAC(scac string, page, perPage int) (*PaginatedResponse, error) {
	params := url.Values{"scac": {scac}, "page": {itoa(page)}, "perPage": {itoa(perPage)}}
	body, err := c.get(BaseV1, "/search/scac", params)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) SearchByVIN(vin string) (map[string]interface{}, error) {
	body, err := c.get(BaseV1, "/search/by-vin/"+url.PathEscape(vin), nil)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	return result, json.Unmarshal(body, &result)
}

// ---- V1: Inspections ------------------------------------------------------

// Inspections searches inspections across all carriers. violationTypes use "part|section",
// e.g. []string{"391.11|B2", "391.11|B2-Q"} for English-proficiency violations.
// The response uses a flat paginator ("total", "next_page_url"), so it is returned as a map.
func (c *Client) Inspections(dotNumber int, startDate, endDate string, violationTypes []string, page, perPage int) (map[string]interface{}, error) {
	params := url.Values{"page": {itoa(page)}, "perPage": {itoa(perPage)}}
	if dotNumber > 0 {
		params.Set("dotNumber", itoa(dotNumber))
	}
	if startDate != "" {
		params.Set("startDate", startDate)
	}
	if endDate != "" {
		params.Set("endDate", endDate)
	}
	for _, v := range violationTypes {
		params.Add("violationTypes[]", v)
	}
	return c.getMap(BaseV1, "/inspections", params)
}

func (c *Client) InspectionDetails(inspectionID string) (map[string]interface{}, error) {
	return c.getMap(BaseV1, "/inspection/details", url.Values{"inspectionId": {inspectionID}})
}

// ---- V1: Company details --------------------------------------------------

func (c *Client) CompanyInsurancesV1(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/insurances", dotNumber), nil)
}

func (c *Client) CompanyInspections(dotNumber, page, perPage int) (*PaginatedResponse, error) {
	params := url.Values{"page": {itoa(page)}, "perPage": {itoa(perPage)}}
	body, err := c.get(BaseV1, fmt.Sprintf("/company/%d/inspections", dotNumber), params)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) CompanyOutOfServiceOrders(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/out-of-service-orders", dotNumber), nil)
}

func (c *Client) CompanySafetySummary(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/safety-summary", dotNumber), nil)
}

func (c *Client) CompanyAuthorities(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/authorities", dotNumber), nil)
}

func (c *Client) CompanyEquipment(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/equipment", dotNumber), nil)
}

// ---- V1: Authority, Equipment, Export, Watches ----------------------------

func (c *Client) AuthorityHistory(docketNumber string) (map[string]interface{}, error) {
	return c.getMap(BaseV1, "/authority/"+url.PathEscape(docketNumber)+"/history", nil)
}

func (c *Client) EquipmentDetails(vin string) (map[string]interface{}, error) {
	return c.getMap(BaseV1, "/equipment/details", url.Values{"vin": {vin}})
}

// Export returns the listed companies as raw json, csv or tsv bytes. It does not take search filters.
func (c *Client) Export(dotNumbers []int, fileFormat string) ([]byte, error) {
	params := url.Values{"file_format": {fileFormat}}
	for _, d := range dotNumbers {
		params.Add("dot_numbers[]", itoa(d))
	}
	return c.get(BaseV1, "/export", params)
}

func (c *Client) AllWatches(page, perPage int) (*PaginatedResponse, error) {
	params := url.Values{"page": {itoa(page)}, "perPage": {itoa(perPage)}}
	body, err := c.get(BaseV1, "/company/watch", params)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) CompanyWatch(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV1, fmt.Sprintf("/company/%d/watch", dotNumber), nil)
}

// AddWatch sets watch types for a company, e.g. []string{"all"} or []string{"details", "inspections"}.
func (c *Client) AddWatch(dotNumber int, watchTypes []string, note string) (map[string]interface{}, error) {
	reqBody := map[string]interface{}{"watch_types": watchTypes}
	if note != "" {
		reqBody["note"] = note
	}
	return c.postMap(BaseV1, fmt.Sprintf("/company/%d/watch", dotNumber), reqBody)
}

// ---- V2: Enhanced company details ----------------------------------------

func (c *Client) CompanyInsurances(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV2, fmt.Sprintf("/company/%d/insurances", dotNumber), nil)
}

func (c *Client) CompanyServiceAreas(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV2, fmt.Sprintf("/company/%d/service-areas", dotNumber), nil)
}

func (c *Client) CompanyGeoLocation(dotNumber int) (*GeoLocation, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/physical-geo-location", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data GeoLocation `json:"data"`
	}
	return &result.Data, json.Unmarshal(body, &result)
}

func (c *Client) CompanyLogo(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV2, fmt.Sprintf("/company/%d/logo", dotNumber), nil)
}

// TruckDriverTrailerCount looks up self-reported counts by DOT number (or pass 0 and a docket number).
// Note the path has no DOT number in it.
func (c *Client) TruckDriverTrailerCount(dotNumber int, docketNumber string) (*FleetCount, error) {
	params := url.Values{}
	if dotNumber > 0 {
		params.Set("dotNumber", itoa(dotNumber))
	}
	if docketNumber != "" {
		params.Set("docketNumber", docketNumber)
	}
	body, err := c.get(BaseV2, "/company/truck-driver-trailer-count", params)
	if err != nil {
		return nil, err
	}
	var result FleetCount
	return &result, json.Unmarshal(body, &result)
}

// HasELPOOSHistory reports an ELP-related out-of-service violation in the trailing 24 months.
func (c *Client) HasELPOOSHistory(dotNumber int) (bool, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/risk-factor/has-elp-oos-history", dotNumber), nil)
	if err != nil {
		return false, err
	}
	var result map[string]bool
	return result["has-elp-oos-history"], json.Unmarshal(body, &result)
}

func (c *Client) CompanyAuthorityStatus(dotNumber int) ([]AuthorityStatus, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/common-authority-status", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []AuthorityStatus `json:"data"`
	}
	return result.Data, json.Unmarshal(body, &result)
}

func (c *Client) CompanySafetySummaryTyped(dotNumber int) (*SafetySummary, error) {
	body, err := c.get(BaseV1, fmt.Sprintf("/company/%d/safety-summary", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data SafetySummary `json:"data"`
	}
	return &result.Data, json.Unmarshal(body, &result)
}

// ---- V2: Risk & Vetting --------------------------------------------------

func (c *Client) RiskFactors(dotNumber int) ([]RiskFactor, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/risk-factors", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result []RiskFactor
	return result, json.Unmarshal(body, &result)
}

// VettingReport runs your account's vetting rules. It stores a new report on every call (HTTP 201).
func (c *Client) VettingReport(dotNumber int) (*VettingReport, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/vetting-report", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data VettingReport `json:"data"`
	}
	return &result.Data, json.Unmarshal(body, &result)
}

// PaginateAll iterates all pages for a search query.
// It calls the callback fn for each page's data slice; return a non-nil error to stop.
func (c *Client) PaginateAll(params url.Values, fn func([]map[string]interface{}) error) error {
	page := 1
	for {
		if params == nil {
			params = url.Values{}
		}
		params.Set("page", itoa(page))
		result, err := c.Search(params)
		if err != nil {
			return err
		}
		if err := fn(result.Data); err != nil {
			return err
		}
		if result.Links.Next == nil {
			break
		}
		page++
	}
	return nil
}

// ---- Internal helpers -----------------------------------------------------

func (c *Client) getMap(base, path string, params url.Values) (map[string]interface{}, error) {
	body, err := c.get(base, path, params)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	return result, json.Unmarshal(body, &result)
}

func (c *Client) postMap(base, path string, reqBody map[string]interface{}) (map[string]interface{}, error) {
	body, err := c.post(base, path, reqBody)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	return result, json.Unmarshal(body, &result)
}

func (c *Client) get(base, path string, params url.Values) ([]byte, error) {
	rawURL := base + path
	if len(params) > 0 {
		rawURL += "?" + params.Encode()
	}
	return c.do("GET", rawURL, nil)
}

func (c *Client) post(base, path string, reqBody map[string]interface{}) ([]byte, error) {
	encoded, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	return c.do("POST", base+path, bytes.NewReader(encoded))
}

func (c *Client) do(method, rawURL string, body io.Reader) ([]byte, error) {
	for attempt := 0; attempt <= MaxRetries; attempt++ {
		req, err := http.NewRequest(method, rawURL, body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		// Warn on low rate limit
		if remaining := resp.Header.Get("X-RateLimit-Remaining"); remaining != "" {
			if n, _ := strconv.Atoi(remaining); n < 20 {
				fmt.Fprintf(os.Stderr, "[rate limit] Only %s requests remaining\n", remaining)
			}
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			wait := math.Pow(2, float64(attempt))
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if s, err := strconv.ParseFloat(ra, 64); err == nil {
					wait = s
				}
			}
			fmt.Fprintf(os.Stderr, "[rate limit] Retry in %.0fs (attempt %d/%d)\n", wait, attempt+1, MaxRetries)
			time.Sleep(time.Duration(wait) * time.Second)
			// Re-create the body reader for retries (if POST)
			if body != nil {
				if seeker, ok := body.(io.Seeker); ok {
					seeker.Seek(0, io.SeekStart)
				}
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			var errBody map[string]interface{}
			json.Unmarshal(respBody, &errBody)
			return nil, &APIError{StatusCode: resp.StatusCode, Body: errBody}
		}

		return respBody, nil
	}
	return nil, &APIError{StatusCode: 429, Body: map[string]interface{}{"message": "max retries exceeded"}}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func main() {
	client := NewClient("")

	// 1. Super search
	fmt.Println("=== Super Search ===")
	results, err := client.Search(url.Values{
		"superSearchTerm": {"interstate trucking"},
		"perPage":         {"5"},
	})
	must(err)
	fmt.Printf("Total results: %d\n", results.Meta.Total)
	for _, c := range results.Data {
		fmt.Printf("  %s | DOT %v | %v\n", c["legal_name"], c["dot_number"], c["phy_state"])
	}

	if len(results.Data) == 0 {
		return
	}

	dotStr := fmt.Sprintf("%v", results.Data[0]["dot_number"])
	dotNumber, _ := strconv.Atoi(dotStr)

	fmt.Println()

	// 2. Fleet size
	fmt.Printf("=== Fleet for DOT %d ===\n", dotNumber)
	fleet, err := client.TruckDriverTrailerCount(dotNumber, "")
	must(err)
	fmt.Printf("  Trucks: %d  Trailers: %d  Drivers: %d\n", fleet.Trucks, fleet.Trailers, fleet.Drivers)
	elp, err := client.HasELPOOSHistory(dotNumber)
	must(err)
	fmt.Printf("  ELP out-of-service history (24 mo): %v\n", elp)

	fmt.Println()

	// 3. Authority status
	fmt.Println("=== Authority Status ===")
	auths, err := client.CompanyAuthorityStatus(dotNumber)
	must(err)
	for _, a := range auths {
		fmt.Printf("  %s: %s since %s\n", a.DocketNumber, a.CommonStatus, a.CommonStatusSince)
	}

	fmt.Println()

	// 4. Safety summary (24 months)
	fmt.Println("=== Safety Summary ===")
	s, err := client.CompanySafetySummaryTyped(dotNumber)
	must(err)
	fmt.Printf("  Inspections: %d  Driver OOS: %.1f%%  Vehicle OOS: %.1f%%  Crashes: %d\n",
		s.TotalInspections, s.DriverOOSRate, s.VehicleOOSRate, s.TotalCrashes)

	fmt.Println()

	// 5. Risk events
	fmt.Println("=== Risk Factors ===")
	risk, err := client.RiskFactors(dotNumber)
	must(err)
	if len(risk) == 0 {
		fmt.Println("  (none)")
	}
	for _, f := range risk {
		fmt.Printf("  - [%s] %s\n", f.Type, f.Message)
	}

	fmt.Println()

	// 6. Geographic location
	fmt.Println("=== Geo Location ===")
	geo, err := client.CompanyGeoLocation(dotNumber)
	must(err)
	fmt.Printf("  Lat/Lng: %s, %s\n", geo.Latitude, geo.Longitude)
	fmt.Printf("  Address: %s\n", geo.FullAddress)

	fmt.Println()

	// 7. Paginate (limit to 3 pages for demo)
	fmt.Println("=== Paginating Results ===")
	total := 0
	page := 0
	client.PaginateAll(url.Values{"superSearchTerm": {"trucking"}, "perPage": {"50"}},
		func(data []map[string]interface{}) error {
			page++
			total += len(data)
			fmt.Printf("  Page %d: %d records (%d total)\n", page, len(data), total)
			if page >= 3 {
				fmt.Println("  (stopping at page 3 for demo)")
				return fmt.Errorf("stop") // non-nil stops pagination
			}
			return nil
		})
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
