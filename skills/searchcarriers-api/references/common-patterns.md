while True:
    resp = get("/api/v1/search", params={"superSearchTerm": "trucking", "page": page, "perPage": 100})
    data = resp.json()
    process(data["data"])
    if data["links"]["next"] is None:
        break
    page += 1
```

### Array parameters

Repeat the key with bracket notation:

```
?companyTypes[]=Broker&companyTypes[]=Carrier
```

In code, most HTTP libraries handle this automatically when you pass an array value.

### Lookup by DOT number (recommended flow)

1. `GET /api/v1/search?dotNumber=1911857` — confirm the company
2. `GET /api/v2/company/1911857/common-authority-status` — check authority
3. `GET /api/v2/company/1911857/vetting-report` — full vetting in one call

### Watch a carrier
