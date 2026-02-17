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

type GeoLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	Zip       string  `json:"zip"`
}

type FleetCount struct {
	Trucks      int    `json:"trucks"`
	Trailers    int    `json:"trailers"`
	Drivers     int    `json:"drivers"`
	PowerUnits  int    `json:"powerUnits"`
	LastUpdated string `json:"lastUpdated"`
}

type AuthorityStatus struct {
	Status        string `json:"status"`
	AuthorityType string `json:"authorityType"`
	StatusDate    string `json:"statusDate"`
	Active        bool   `json:"active"`
}

type RiskFactor struct {
	Factor      string `json:"factor"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
}

type RiskFactorsResponse struct {
	OverallRiskScore float64      `json:"overallRiskScore"`
	RiskFactors      []RiskFactor `json:"riskFactors"`
	LastAssessed     string       `json:"lastAssessed"`
}

type VettingReport struct {
	DotNumber      int                    `json:"dotNumber"`
	CompanyName    string                 `json:"companyName"`
	VettingScore   float64                `json:"vettingScore"`
	Recommendation string                 `json:"recommendation"`
	GeneratedAt    string                 `json:"generatedAt"`
	Insurance      map[string]interface{} `json:"insurance"`
	Inspections    []interface{}          `json:"inspections"`
	RiskFactors    map[string]interface{} `json:"riskFactors"`
	SafetyRating   map[string]interface{} `json:"safetyRating"`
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

func (c *Client) Inspections(dotNumber int, inspectionDate string, page, perPage int) (*PaginatedResponse, error) {
	params := url.Values{"page": {itoa(page)}, "perPage": {itoa(perPage)}}
	if dotNumber > 0 {
		params.Set("dotNumber", itoa(dotNumber))
	}
	if inspectionDate != "" {
		params.Set("inspectionDate", inspectionDate)
	}
	body, err := c.get(BaseV1, "/inspections", params)
	if err != nil {
		return nil, err
	}
	var result PaginatedResponse
	return &result, json.Unmarshal(body, &result)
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

func (c *Client) EquipmentDetails(equipmentID string) (map[string]interface{}, error) {
	return c.getMap(BaseV1, "/equipment/details", url.Values{"equipmentId": {equipmentID}})
}

func (c *Client) Export(format string, filters url.Values) (map[string]interface{}, error) {
	if filters == nil {
		filters = url.Values{}
	}
	filters.Set("format", format)
	return c.getMap(BaseV1, "/export", filters)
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

func (c *Client) AddWatch(dotNumber int, notes string, alertEmail bool) (map[string]interface{}, error) {
	reqBody := map[string]interface{}{"alertEmail": alertEmail}
	if notes != "" {
		reqBody["notes"] = notes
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
	var result GeoLocation
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) CompanyLogo(dotNumber int) (map[string]interface{}, error) {
	return c.getMap(BaseV2, fmt.Sprintf("/company/%d/logo", dotNumber), nil)
}

func (c *Client) CompanyFleetCount(dotNumber int) (*FleetCount, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/truck-trailer-driver-count", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result FleetCount
	return &result, json.Unmarshal(body, &result)
}

func (c *Client) CompanyAuthorityStatus(dotNumber int) (*AuthorityStatus, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/common-authority-status", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result AuthorityStatus
	return &result, json.Unmarshal(body, &result)
}

// ---- V2: Risk & Vetting --------------------------------------------------

func (c *Client) RiskFactors(dotNumber int) (*RiskFactorsResponse, error) {
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/risk-factors", dotNumber), nil)
	if err != nil {
		return nil, err
	}
	var result RiskFactorsResponse
	return &result, json.Unmarshal(body, &result)
}

type VettingOptions struct {
	IncludeInsurance    bool
	IncludeInspections  bool
	IncludeRiskFactors  bool
	IncludeSafetyRating bool
}

func DefaultVettingOptions() VettingOptions {
	return VettingOptions{true, true, true, true}
}

func (c *Client) VettingReport(dotNumber int, opts VettingOptions) (*VettingReport, error) {
	params := url.Values{
		"includeInsurance":    {strconv.FormatBool(opts.IncludeInsurance)},
		"includeInspections":  {strconv.FormatBool(opts.IncludeInspections)},
		"includeRiskFactors":  {strconv.FormatBool(opts.IncludeRiskFactors)},
		"includeSafetyRating": {strconv.FormatBool(opts.IncludeSafetyRating)},
	}
	body, err := c.get(BaseV2, fmt.Sprintf("/company/%d/vetting-report", dotNumber), params)
	if err != nil {
		return nil, err
	}
	var result VettingReport
	return &result, json.Unmarshal(body, &result)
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

	// 2. Vetting report
	fmt.Printf("=== Vetting Report for DOT %d ===\n", dotNumber)
	report, err := client.VettingReport(dotNumber, DefaultVettingOptions())
	must(err)
	fmt.Printf("  Score:          %.1f\n", report.VettingScore)
	fmt.Printf("  Recommendation: %s\n", report.Recommendation)

	fmt.Println()

	// 3. Authority status
	fmt.Println("=== Authority Status ===")
	auth, err := client.CompanyAuthorityStatus(dotNumber)
	must(err)
	fmt.Printf("  Active: %v\n", auth.Active)
	fmt.Printf("  Status: %s\n", auth.Status)

	fmt.Println()

	// 4. Fleet count
	fmt.Println("=== Fleet Count ===")
	fleet, err := client.CompanyFleetCount(dotNumber)
	must(err)
	fmt.Printf("  Trucks:   %d\n", fleet.Trucks)
	fmt.Printf("  Trailers: %d\n", fleet.Trailers)
	fmt.Printf("  Drivers:  %d\n", fleet.Drivers)

	fmt.Println()

	// 5. Risk factors
	fmt.Println("=== Risk Factors ===")
	risk, err := client.RiskFactors(dotNumber)
	must(err)
	fmt.Printf("  Overall score: %.1f\n", risk.OverallRiskScore)
	for _, f := range risk.RiskFactors {
		fmt.Printf("  - [%s] %s: %s\n", f.Severity, f.Factor, f.Description)
	}

	fmt.Println()

	// 6. Geographic location
	fmt.Println("=== Geo Location ===")
	geo, err := client.CompanyGeoLocation(dotNumber)
	must(err)
	fmt.Printf("  Lat/Lng: %.6f, %.6f\n", geo.Latitude, geo.Longitude)
	fmt.Printf("  Address: %s, %s, %s\n", geo.Address, geo.City, geo.State)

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
