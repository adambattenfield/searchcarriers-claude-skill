<?php
/**
 * SearchCarriers API — PHP example (cURL, no external dependencies)
 *
 * Usage:
 *   export SEARCHCARRIERS_API_TOKEN="your_token_here"
 *   php php.php
 *
 * PHP 8.0+ recommended (uses named arguments and nullsafe operator).
 */

declare(strict_types=1);

// ---------------------------------------------------------------------------
// Exception
// ---------------------------------------------------------------------------

class SearchCarriersApiException extends RuntimeException
{
    public function __construct(
        public readonly int   $statusCode,
        public readonly array $body,
        string $message = '',
    ) {
        parent::__construct($message ?: "SearchCarriers API error {$statusCode}: " . ($body['message'] ?? $statusCode));
    }
}

// ---------------------------------------------------------------------------
// Client
// ---------------------------------------------------------------------------

class SearchCarriersClient
{
    private const BASE_V1    = 'https://searchcarriers.com/api/v1';
    private const BASE_V2    = 'https://searchcarriers.com/api/v2';
    private const MAX_RETRIES = 3;

    private string $token;
    private int    $timeoutSeconds;
    private array  $cache = [];
    private int    $cacheTtlSeconds;

    public function __construct(
        string $token         = '',
        int    $timeoutSeconds  = 30,
        int    $cacheTtlSeconds = 300,
    ) {
        $this->token           = $token ?: (getenv('SEARCHCARRIERS_API_TOKEN') ?: throw new RuntimeException('SEARCHCARRIERS_API_TOKEN is not set'));
        $this->timeoutSeconds  = $timeoutSeconds;
        $this->cacheTtlSeconds = $cacheTtlSeconds;
    }

    // ---- V1: Search --------------------------------------------------------

    /** Super search. Params: superSearchTerm, dotNumber, docketNumber,
     *  addressState, minPowerUnits, maxPowerUnits, page, perPage, etc. */
    public function search(array $params = []): array
    {
        return $this->get(self::BASE_V1, '/search', $params);
    }

    public function searchByScac(string $scac, int $page = 1, int $perPage = 10): array
    {
        return $this->get(self::BASE_V1, '/search/scac', compact('scac', 'page', 'perPage'));
    }

    public function searchByVin(string $vin): array
    {
        return $this->get(self::BASE_V1, '/search/by-vin/' . urlencode($vin), []);
    }

    // ---- V1: Inspections ---------------------------------------------------

    /**
     * Search inspections across all carriers. $violationTypes use "part|section",
     * e.g. ['391.11|B2', '391.11|B2-Q'] for English-proficiency violations.
     * Uses a flat paginator ('total', 'next_page_url').
     */
    public function inspections(
        ?int $dotNumber = null,
        ?string $startDate = null,
        ?string $endDate = null,
        array $violationTypes = [],
        int $page = 1,
        int $perPage = 25,
    ): array {
        $params = compact('page', 'perPage');
        if ($dotNumber)      $params['dotNumber']      = $dotNumber;
        if ($startDate)      $params['startDate']      = $startDate;
        if ($endDate)        $params['endDate']        = $endDate;
        if ($violationTypes) $params['violationTypes'] = $violationTypes;
        return $this->get(self::BASE_V1, '/inspections', $params);
    }

    public function inspectionDetails(string $inspectionId): array
    {
        return $this->get(self::BASE_V1, '/inspection/details', ['inspectionId' => $inspectionId]);
    }

    // ---- V1: Company details -----------------------------------------------

    public function companyInsurancesV1(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/insurances", []);
    }

    public function companyInspections(int $dotNumber, int $page = 1, int $perPage = 10): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/inspections", compact('page', 'perPage'));
    }

    public function companyOutOfServiceOrders(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/out-of-service-orders", []);
    }

    public function companySafetySummary(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/safety-summary", []);
    }

    public function companyAuthorities(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/authorities", []);
    }

    public function companyEquipment(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/equipment", []);
    }

    // ---- V1: Authority, Equipment, Export, Watches -------------------------

    public function authorityHistory(string $docketNumber): array
    {
        return $this->get(self::BASE_V1, '/authority/' . urlencode($docketNumber) . '/history', []);
    }

    public function equipmentDetails(string $vin): array
    {
        return $this->get(self::BASE_V1, '/equipment/details', ['vin' => $vin]);
    }

    /**
     * Export the listed companies. Does not take search filters.
     * For 'csv' or 'tsv', the file text is returned under the 'raw' key.
     */
    public function export(array $dotNumbers, string $fileFormat = 'json'): array
    {
        return $this->get(self::BASE_V1, '/export', ['dot_numbers' => $dotNumbers, 'file_format' => $fileFormat]);
    }

    public function allWatches(int $page = 1, int $perPage = 10): array
    {
        return $this->get(self::BASE_V1, '/company/watch', compact('page', 'perPage'));
    }

    public function companyWatch(int $dotNumber): array
    {
        return $this->get(self::BASE_V1, "/company/{$dotNumber}/watch", []);
    }

    /** $watchTypes e.g. ['all'] or ['details', 'inspections'] */
    public function addWatch(int $dotNumber, array $watchTypes = ['all'], ?string $note = null): array
    {
        $body = ['watch_types' => $watchTypes];
        if ($note !== null) $body['note'] = $note;
        return $this->post(self::BASE_V1, "/company/{$dotNumber}/watch", $body);
    }

    // ---- V2: Enhanced company details --------------------------------------

    public function companyInsurances(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/insurances", []);
    }

    public function companyServiceAreas(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/service-areas", []);
    }

    public function companyGeoLocation(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/physical-geo-location", []);
    }

    public function companyLogo(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/logo", []);
    }

    public function companyAuthorityStatus(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/common-authority-status", []);
    }

    // ---- V2: Risk & Vetting ------------------------------------------------

    /** Returns a plain list of risk events: ['type', 'message', 'effective_date', 'source'] */
    public function riskFactors(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/risk-factors", []);
    }

    /** Runs your account's vetting rules. Stores a new report on every call (HTTP 201). */
    public function vettingReport(int $dotNumber): array
    {
        return $this->get(self::BASE_V2, "/company/{$dotNumber}/vetting-report", []);
    }

    /**
     * Self-reported truck, trailer and driver counts. The path has no DOT number;
     * pass $dotNumber or $docketNumber. Returns ['dot_number', 'name', 'trucks', 'trailers', 'drivers'].
     */
    public function truckDriverTrailerCount(?int $dotNumber = null, ?string $docketNumber = null): array
    {
        $params = [];
        if ($dotNumber)    $params['dotNumber']    = $dotNumber;
        if ($docketNumber) $params['docketNumber'] = $docketNumber;
        return $this->get(self::BASE_V2, '/company/truck-driver-trailer-count', $params);
    }

    /** ELP-related out-of-service violation in the trailing 24 months. */
    public function hasElpOosHistory(int $dotNumber): bool
    {
        return (bool) $this->get(self::BASE_V2, "/company/{$dotNumber}/risk-factor/has-elp-oos-history", [])['has-elp-oos-history'];
    }

    // ---- Pagination generator ----------------------------------------------

    /**
     * Iterate all pages for a search query.
     * @return Generator<int, array>  yields each page's data array
     */
    public function paginateAll(array $params = []): Generator
    {
        $page = 1;
        while (true) {
            $result = $this->search(array_merge($params, ['page' => $page]));
            yield $result['data'];
            if (empty($result['links']['next'])) break;
            $page++;
        }
    }

    // ---- Internal helpers --------------------------------------------------

    private function get(string $base, string $path, array $params): array
    {
        $url = $base . $path . ($params ? '?' . $this->buildQuery($params) : '');

        // Cache lookup
        if ($this->cacheTtlSeconds > 0) {
            $cached = $this->cache[$url] ?? null;
            if ($cached && (time() - $cached['ts']) < $this->cacheTtlSeconds) {
                return $cached['data'];
            }
        }

        $data = $this->request('GET', $url);

        if ($this->cacheTtlSeconds > 0) {
            $this->cache[$url] = ['data' => $data, 'ts' => time()];
        }

        return $data;
    }

    private function post(string $base, string $path, array $body): array
    {
        return $this->request('POST', $base . $path, $body);
    }

    private function request(string $method, string $url, array $body = []): array
    {
        for ($attempt = 0; $attempt <= self::MAX_RETRIES; $attempt++) {
            $ch = curl_init();
            curl_setopt_array($ch, [
                CURLOPT_URL            => $url,
                CURLOPT_RETURNTRANSFER => true,
                CURLOPT_TIMEOUT        => $this->timeoutSeconds,
                CURLOPT_HTTPHEADER     => [
                    'Authorization: Bearer ' . $this->token,
                    'Accept: application/json',
                    'Content-Type: application/json',
                ],
            ]);

            if ($method === 'POST') {
                curl_setopt($ch, CURLOPT_POST, true);
                curl_setopt($ch, CURLOPT_POSTFIELDS, json_encode($body));
            }

            // Capture response headers
            $responseHeaders = [];
            curl_setopt($ch, CURLOPT_HEADERFUNCTION, function ($ch, $header) use (&$responseHeaders) {
                $parts = explode(':', $header, 2);
                if (count($parts) === 2) {
                    $responseHeaders[strtolower(trim($parts[0]))] = trim($parts[1]);
                }
                return strlen($header);
            });

            $rawBody    = curl_exec($ch);
            $statusCode = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
            $curlError  = curl_error($ch);
            curl_close($ch);

            if ($curlError) {
                throw new RuntimeException("cURL error: {$curlError}");
            }

            $parsed = json_decode($rawBody, true) ?? ['message' => $rawBody, 'raw' => $rawBody];

            // Warn on low rate limit
            $remaining = $responseHeaders['x-ratelimit-remaining'] ?? null;
            if ($remaining !== null && (int) $remaining < 20) {
                fwrite(STDERR, "[rate limit] Only {$remaining} requests remaining\n");
            }

            if ($statusCode === 429) {
                $wait = (int) ($responseHeaders['retry-after'] ?? pow(2, $attempt));
                fwrite(STDERR, "[rate limit] Retry in {$wait}s (attempt " . ($attempt + 1) . "/" . self::MAX_RETRIES . ")\n");
                sleep($wait);
                continue;
            }

            if ($statusCode < 200 || $statusCode >= 300) {
                throw new SearchCarriersApiException($statusCode, $parsed);
            }

            return $parsed;
        }

        throw new SearchCarriersApiException(429, ['message' => 'Max retries exceeded']);
    }

    /** Build query string, handling array params with bracket notation */
    private function buildQuery(array $params): string
    {
        $parts = [];
        foreach ($params as $key => $value) {
            if (is_array($value)) {
                foreach ($value as $v) {
                    $parts[] = urlencode($key . '[]') . '=' . urlencode((string) $v);
                }
            } else {
                $parts[] = urlencode($key) . '=' . urlencode((string) $value);
            }
        }
        return implode('&', $parts);
    }
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

$client = new SearchCarriersClient();

// 1. Super search
echo "=== Super Search ===\n";
$results = $client->search(['superSearchTerm' => 'interstate trucking', 'perPage' => 5]);
echo "Total results: " . $results['meta']['total'] . "\n";
foreach ($results['data'] as $c) {
    echo "  {$c['legal_name']} | DOT {$c['dot_number']} | {$c['phy_state']}\n";
}

echo "\n";

$profile = $results['data'][0] ?? null;
$dot = (int) ($profile['dot_number'] ?? 0);
if ($dot) {
    // 2. Fleet size
    echo "=== Fleet for DOT {$dot} ===\n";
    $fleet = $client->truckDriverTrailerCount($dot);
    echo "  Trucks: {$fleet['trucks']}  Trailers: {$fleet['trailers']}  Drivers: {$fleet['drivers']}\n";
    echo "  ELP out-of-service history (24 mo): " . ($client->hasElpOosHistory($dot) ? 'true' : 'false') . "\n";

    echo "\n";

    // 3. Authority status
    echo "=== Authority Status ===\n";
    foreach ($client->companyAuthorityStatus($dot)['data'] as $a) {
        echo "  {$a['docket_number']}: {$a['common_status']} since {$a['common_status_since']}\n";
    }

    echo "\n";

    // 4. Safety summary (24 months)
    echo "=== Safety Summary ===\n";
    $s = $client->companySafetySummary($dot)['data'];
    echo "  Inspections: {$s['total_inspections']}  Driver OOS: {$s['driver_oos_rate']}%  Vehicle OOS: {$s['vehicle_oos_rate']}%  Crashes: {$s['total_crashes']}\n";

    echo "\n";

    // 5. Risk events
    echo "=== Risk Factors ===\n";
    $risk = $client->riskFactors($dot);
    if (!$risk) echo "  (none)\n";
    foreach ($risk as $f) {
        echo "  - [{$f['type']}] {$f['message']}\n";
    }

    // 6. Watch a carrier. This changes your account, so it only runs when DEMO_ADD_WATCH=1
    if (getenv('DEMO_ADD_WATCH') === '1') {
        echo "\n=== Watch a Carrier ===\n";
        $watch = $client->addWatch($dot, ['all'], 'Monitoring for changes');
        echo "  Watch response: " . json_encode($watch) . "\n";
    }
}

echo "\n";

// 7. Paginate (limit to 3 pages for demo)
echo "=== Paginating Results ===\n";
$count   = 0;
$pageNum = 0;
foreach ($client->paginateAll(['superSearchTerm' => 'trucking', 'perPage' => 50]) as $pageData) {
    $pageNum++;
    $count += count($pageData);
    echo "  Page {$pageNum}: " . count($pageData) . " records ({$count} total)\n";
    if ($pageNum >= 3) {
        echo "  (stopping at page 3 for demo)\n";
        break;
    }
}
