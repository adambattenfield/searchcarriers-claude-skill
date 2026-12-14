#!/usr/bin/env ruby
# frozen_string_literal: true

# SearchCarriers API — Ruby example (Net::HTTP)
# No external gems required.
#
# Usage:
#   export SEARCHCARRIERS_API_TOKEN="your_token_here"
#   ruby ruby.rb

require "net/http"
require "uri"
require "json"

# ---------------------------------------------------------------------------
# Client
# ---------------------------------------------------------------------------

class SearchCarriersClient
  BASE_V1 = "https://searchcarriers.com/api/v1"
  BASE_V2 = "https://searchcarriers.com/api/v2"

  MAX_RETRIES = 3

  class APIError < StandardError
    attr_reader :status, :body

    def initialize(status, body)
      @status = status
      @body   = body
      super("SearchCarriers API error #{status}: #{body["message"]}")
    end
  end

  def initialize(token = ENV.fetch("SEARCHCARRIERS_API_TOKEN"))
    @token = token
  end

  # ---- V1: Search ----------------------------------------------------------

  # Super search — the main entry point.
  # params: superSearchTerm, dotNumber, docketNumber, addressState,
  #         minPowerUnits, maxPowerUnits, page, perPage, etc.
  def search(params = {})
    get(BASE_V1, "/search", params)
  end

  def search_by_scac(scac, page: 1, per_page: 10)
    get(BASE_V1, "/search/scac", scac: scac, page: page, perPage: per_page)
  end

  def search_by_vin(vin)
    get(BASE_V1, "/search/by-vin/#{URI.encode_uri_component(vin)}", {})
  end

  # ---- V1: Inspections -----------------------------------------------------

  # Search inspections across all carriers. violation_types use "part|section",
  # e.g. ["391.11|B2", "391.11|B2-Q"] for English-proficiency violations.
  # Note: this endpoint uses a flat paginator ("total", "next_page_url").
  def inspections(dot_number: nil, start_date: nil, end_date: nil, violation_types: nil,
                  page: 1, per_page: 25)
    params = { page: page, perPage: per_page }
    params[:dotNumber]      = dot_number      if dot_number
    params[:startDate]      = start_date      if start_date
    params[:endDate]        = end_date        if end_date
    params[:violationTypes] = violation_types if violation_types
    get(BASE_V1, "/inspections", params)
  end

  def inspection_details(inspection_id)
    get(BASE_V1, "/inspection/details", inspectionId: inspection_id)
  end

  # ---- V1: Company details -------------------------------------------------

  def company_insurances_v1(dot_number)
    get(BASE_V1, "/company/#{dot_number}/insurances", {})
  end

  def company_inspections(dot_number, page: 1, per_page: 10)
    get(BASE_V1, "/company/#{dot_number}/inspections", page: page, perPage: per_page)
  end

  def company_out_of_service_orders(dot_number)
    get(BASE_V1, "/company/#{dot_number}/out-of-service-orders", {})
  end

  def company_safety_summary(dot_number)
    get(BASE_V1, "/company/#{dot_number}/safety-summary", {})
  end

  def company_authorities(dot_number)
    get(BASE_V1, "/company/#{dot_number}/authorities", {})
  end

  def company_equipment(dot_number)
    get(BASE_V1, "/company/#{dot_number}/equipment", {})
  end

  # ---- V1: Authority, Equipment, Export, Watches ---------------------------

  def authority_history(docket_number)
    get(BASE_V1, "/authority/#{URI.encode_uri_component(docket_number)}/history", {})
  end

  def equipment_details(vin)
    get(BASE_V1, "/equipment/details", vin: vin)
  end

  # Exports the listed companies only; it does not take search filters.
  def export(dot_numbers, file_format: "json")
    get(BASE_V1, "/export", dot_numbers: Array(dot_numbers), file_format: file_format)
  end

  def all_watches(page: 1, per_page: 10)
    get(BASE_V1, "/company/watch", page: page, perPage: per_page)
  end

  def company_watch(dot_number)
    get(BASE_V1, "/company/#{dot_number}/watch", {})
  end

  # watch_types e.g. ["all"] or ["details", "inspections"]
  def add_watch(dot_number, watch_types: ["all"], note: nil)
    body = { watch_types: watch_types }
    body[:note] = note if note
    post(BASE_V1, "/company/#{dot_number}/watch", body)
  end

  # ---- V2: Enhanced company details ----------------------------------------

  def company_insurances(dot_number)
    get(BASE_V2, "/company/#{dot_number}/insurances", {})
  end

  def company_service_areas(dot_number)
    get(BASE_V2, "/company/#{dot_number}/service-areas", {})
  end

  def company_geo_location(dot_number)
    get(BASE_V2, "/company/#{dot_number}/physical-geo-location", {})
  end

  def company_logo(dot_number)
    get(BASE_V2, "/company/#{dot_number}/logo", {})
  end

  def company_authority_status(dot_number)
    get(BASE_V2, "/company/#{dot_number}/common-authority-status", {})
  end

  # ---- V2: Risk & Vetting --------------------------------------------------

  def risk_factors(dot_number)
    get(BASE_V2, "/company/#{dot_number}/risk-factors", {})
  end

  # Runs your account's vetting rules. Stores a new report on every call (HTTP 201).
  def vetting_report(dot_number)
    get(BASE_V2, "/company/#{dot_number}/vetting-report", {})
  end

  # Self-reported truck, trailer and driver counts. Note the path has no DOT
  # number; pass dot_number: or docket_number:. Returns {dot_number, name, trucks, trailers, drivers}.
  def truck_driver_trailer_count(dot_number: nil, docket_number: nil)
    params = {}
    params[:dotNumber]    = dot_number    if dot_number
    params[:docketNumber] = docket_number if docket_number
    get(BASE_V2, "/company/truck-driver-trailer-count", params)
  end

  # ELP-related out-of-service violation in the trailing 24 months.
  def has_elp_oos_history?(dot_number)
    get(BASE_V2, "/company/#{dot_number}/risk-factor/has-elp-oos-history", {})["has-elp-oos-history"]
  end

  private

  # ---- HTTP helpers --------------------------------------------------------

  def headers
    {
      "Authorization" => "Bearer #{@token}",
      "Accept"        => "application/json",
      "Content-Type"  => "application/json"
    }
  end

  def get(base, path, params)
    query  = URI.encode_www_form(flatten_params(params)) unless params.empty?
    url    = URI.parse("#{base}#{path}#{query ? "?#{query}" : ""}")
    request_with_retry do
      req = Net::HTTP::Get.new(url)
      headers.each { |k, v| req[k] = v }
      http_do(url, req)
    end
  end

  def post(base, path, body)
    url = URI.parse("#{base}#{path}")
    request_with_retry do
      req = Net::HTTP::Post.new(url)
      headers.each { |k, v| req[k] = v }
      req.body = body.to_json
      http_do(url, req)
    end
  end

  def http_do(url, req)
    Net::HTTP.start(url.host, url.port, use_ssl: true, read_timeout: 30) do |http|
      http.request(req)
    end
  end

  def request_with_retry
    attempt = 0
    begin
      response = yield
      handle_response(response)
    rescue APIError => e
      raise unless e.status == 429 && attempt < MAX_RETRIES
      wait = 2**attempt
      warn "Rate limited — retrying in #{wait}s (attempt #{attempt + 1}/#{MAX_RETRIES})"
      sleep wait
      attempt += 1
      retry
    end
  end

  def handle_response(response)
    body = JSON.parse(response.body) rescue response.body

    case response.code.to_i
    when 200..299 then body
    when 401      then raise APIError.new(401, body)
    when 403      then raise APIError.new(403, body)
    when 404      then raise APIError.new(404, body)
    when 422      then raise APIError.new(422, body)
    when 429      then raise APIError.new(429, body)
    else               raise APIError.new(response.code.to_i, body)
    end
  end

  # Flatten nested params and convert arrays to bracket notation
  def flatten_params(params)
    params.flat_map do |key, value|
      if value.is_a?(Array)
        value.map { |v| ["#{key}[]", v] }
      else
        [[key, value]]
      end
    end
  end
end

# ---------------------------------------------------------------------------
# Demo
# ---------------------------------------------------------------------------

client = SearchCarriersClient.new

# 1. Super search
puts "=== Super Search ==="
results = client.search(superSearchTerm: "interstate trucking", perPage: 5)
puts "Total results: #{results["meta"]["total"]}"
results["data"].each do |c|
  puts "  #{c["legal_name"]} | DOT #{c["dot_number"]} | #{c["phy_state"]}"
end

puts

# 2. Look up a specific carrier by DOT number
profile = results["data"].first
dot = profile&.dig("dot_number")
if dot
  # 2. Fleet size
  puts "=== Fleet for DOT #{dot} ==="
  fleet = client.truck_driver_trailer_count(dot_number: dot)
  puts "  Trucks: #{fleet["trucks"]}  Trailers: #{fleet["trailers"]}  Drivers: #{fleet["drivers"]}"
  puts "  ELP out-of-service history (24 mo): #{client.has_elp_oos_history?(dot)}"

  puts

  # 3. Authority status
  puts "=== Authority Status ==="
  client.company_authority_status(dot)["data"].each do |a|
    puts "  #{a["docket_number"]}: #{a["common_status"]} since #{a["common_status_since"]}"
  end

  puts

  # 4. Safety summary (24 months)
  puts "=== Safety Summary ==="
  s = client.company_safety_summary(dot)["data"]
  puts "  Inspections: #{s["total_inspections"]}  Driver OOS: #{s["driver_oos_rate"]}%  Vehicle OOS: #{s["vehicle_oos_rate"]}%  Crashes: #{s["total_crashes"]}"

  puts

  # 5. Risk events
  puts "=== Risk Factors ==="
  risk = client.risk_factors(dot)
  puts "  (none)" if risk.empty?
  risk.each { |f| puts "  - [#{f["type"]}] #{f["message"]}" }
end

# 6. Paginate through all results
puts
puts "=== Paginating all results ==="
page = 1
total_fetched = 0
loop do
  batch = client.search(superSearchTerm: "trucking", page: page, perPage: 50)
  total_fetched += batch["data"].size
  puts "  Page #{page}/#{batch["meta"]["last_page"]} — fetched #{total_fetched} so far"
  break if batch["links"]["next"].nil? || page >= 3 # limit demo to 3 pages
  page += 1
end
