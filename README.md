# SearchCarriers API — Claude Code Skill

A [Claude Code skill](https://code.claude.com/docs/en/skills) that gives Claude complete knowledge of the [SearchCarriers API](https://searchcarriers.com) — programmatic access to U.S. DOT motor carrier data from the FMCSA database.

## What this skill does

When active, Claude can help you:

- Search carriers by name, DOT number, MC/MX/FF number, SCAC, VIN, or location
- Build API integrations in any language (Python, JavaScript, Go, Ruby, PHP)
- Understand all 26 endpoints (V1: 18, V2: 8)
- Vet carriers using the risk factor and vetting report endpoints
- Handle authentication, rate limiting, pagination, and error handling correctly
- Monitor carriers via watch lists with email alerting

## Installation

**Personal (applies to all your projects):**
```bash
mkdir -p ~/.claude/skills
git clone https://github.com/adambattenfield/searchcarriers-claude-skill ~/.claude/skills/searchcarriers-api
```

**Project-specific (applies only to the current project):**
```bash
mkdir -p .claude/skills
git clone https://github.com/adambattenfield/searchcarriers-claude-skill .claude/skills/searchcarriers-api
```

## Usage

Claude loads this skill automatically when you ask about the SearchCarriers API, carrier vetting, FMCSA data, or related topics. You can also invoke it directly:

```
/searchcarriers-api
/searchcarriers-api 1911857
/searchcarriers-api ACME Trucking
```

## What's included

| File | Purpose |
|------|---------|
| `skills/searchcarriers-api/SKILL.md` | Condensed API guide with progressive disclosure (≤150 lines) |
| `skills/searchcarriers-api/references/` | Detailed API reference documentation loaded on-demand |
| `quick-reference.md` | At-a-glance cheatsheet of all endpoints |
| `examples/python.py` | Full Python client with retry logic and pagination |
| `examples/javascript.js` | JavaScript/Node.js client |
| `examples/go.go` | Go client |
| `examples/ruby.rb` | Ruby client |
| `examples/php.php` | PHP client |

## Structure

This skill follows the [Claude Code progressive disclosure pattern](https://leehanchung.github.io/blogs/2025/10/26/claude-skills-deep-dive/):

- **Main SKILL.md** (104 lines): Core instructions, best practices, quick vetting checklist
- **references/** directory: On-demand documentation loaded only when needed
  - `v1-endpoints.md` — Complete V1 API reference
  - `v2-endpoints.md` — Complete V2 API reference
  - `authentication-and-rate-limits.md` — Auth, rate limiting, error handling
  - `common-patterns.md` — Pagination, array params, recommended flows

This reduces token overhead by 79% (from ~4,800 to ~1,000 tokens) while preserving all content.

## Requirements

You need a SearchCarriers API token. Store it as an environment variable (never hardcode it):

```bash
export SEARCHCARRIERS_API_TOKEN="your_token_here"
```

## API Coverage

- **V1** (18 endpoints): Search, inspections, company details, authority history, equipment, export, watch lists
- **V2** (8 endpoints): Enhanced insurance, service areas, geo location, logos, fleet counts, authority status, risk factors, vetting reports

Rate limit: 180 requests/minute.
