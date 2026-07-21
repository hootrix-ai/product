# Billing and metering (operator reference)

Target product policy for Hootrix credits. User-facing docs: Mintlify **Metering Policy** (`applications/hootrix-main-frontend/docs/billing/metering-policy.mdx`).

**Note:** This document describes the **target** behavior. Production code may still use legacy meters until Phase 2 rollout.

## Credit anchor

- Starter package: **1,000 credits = $10 USD** → **1 credit = $0.01 USD**
- Configurable via `credit_usd_anchor` in Sage pricing file

## Target meter slugs

| Slug | Unit | Rate | Trigger |
|------|------|------|---------|
| `storage.spans_per_100` | spans | 1 credit / 100 spans | Ingest commit (`ceil(spans/100)`) |
| `ai_agent.tokens` | tokens | Per model (see pricing file) | Each Sage LLM call after usage |

### Retired / free (target)

| Legacy slug | Target |
|-------------|--------|
| `query.trace_list` | Free |
| `analysis.report` | Free |
| `analysis.security_audit` | Free |
| `ai_agent.insight` (flat job) | Replaced by `ai_agent.tokens` |
| `storage.traces_per_1k` | Replaced by `storage.spans_per_100` |

## Storage formula

```
credits = ceil(new_spans / 100)   // min 1 when new_spans > 0
idempotency_key = ingest:{owner}:{workspace}:{batch_id}
```

Implementation hook (planned): `applications/hootrix-trace-collector/controller/router/router_init.go` ingest post-commit.

## Sage token billing

### Per-request formula

```
rate = resolveModelRate(actual_model)
credits = round(
  input_tokens/1000  * rate.credits_per_1k_input_tokens
  + output_tokens/1000 * rate.credits_per_1k_output_tokens
, 4)
```

### Provider × 4 → credits

```
credits_per_1k = provider_usd_per_1m × markup_multiplier / (1000 × credit_usd_anchor)
               = provider_usd_per_1m × 4 / 10    // with defaults
```

Example: gpt-4o input $2.50/1M → **1.0 credit / 1k input tokens**.

### Model rate resolution order

1. `profile_overrides[profile_id]` (optional contract pricing)
2. `models[exact_model_name]` (primary)
3. `model_prefixes[]` (longest prefix match)
4. `default` (gpt-4o-mini tier: 0.06 / 0.24)

Model names are matched case-insensitively.

### Configuration file

- Example: [`conf/sage_credit_pricing.example.json`](../conf/sage_credit_pricing.example.json)
- Production path (planned): `SAGE_CREDIT_PRICING_FILE` or `conf/sage_credit_pricing.json`
- Independent from `SAGE_LLM_PROFILES` (endpoint config in `service/sage/cfg/profiles.go`)

### Provider reference prices (USD / 1M tokens)

Used to precompute example JSON. Update when vendors change list prices.

| Model key | Input $/1M | Output $/1M | Credits/1k in | Credits/1k out |
|-----------|------------|-------------|---------------|----------------|
| gpt-4o-mini | 0.15 | 0.60 | 0.06 | 0.24 |
| gpt-4o | 2.50 | 10.00 | 1.00 | 4.00 |
| gpt-4-turbo | 10.00 | 30.00 | 4.00 | 12.00 |
| o1-mini | 3.00 | 12.00 | 1.20 | 4.80 |
| o1 | 15.00 | 60.00 | 6.00 | 24.00 |
| claude-3-5-haiku-20241022 | 0.80 | 4.00 | 0.32 | 1.60 |
| claude-3-5-sonnet-20241022 | 3.00 | 15.00 | 1.20 | 6.00 |
| claude-3-opus-20240229 | 15.00 | 75.00 | 6.00 | 30.00 |
| deepseek-chat | 0.14 | 0.28 | 0.056 | 0.112 |
| deepseek-reasoner | 0.55 | 2.19 | 0.22 | 0.876 |
| gemini-2.0-flash | 0.10 | 0.40 | 0.04 | 0.16 |
| gemini-1.5-pro | 1.25 | 5.00 | 0.50 | 2.00 |

### Idempotency keys (planned)

- Chat: `sage-llm:{conversation_id}:{message_id}:{call_index}:{model}`
- Job: `sage-job-llm:{job_id}:{call_index}:{model}`

### Implementation hooks (Phase 2)

- Charge after usage: `service/sage/llm/client.go` → `sitecredit.Consume`
- Preflight: `GET /api/v1/users/me/credits/preflight`
- Ledger metadata: `meter_slug`, `model`, `profile_id`, `input_tokens`, `output_tokens`

## Deficit interception tiers

Environment: `CREDIT_SOFT_THRESHOLD` (default **10** credits).

| Tier | Condition | Block | Allow |
|------|-----------|-------|-------|
| Green | available > threshold | — | All |
| Yellow | 0 < available ≤ threshold | — | All; ingest + Sage require preflight |
| Red (deficit) | available ≤ 0 | Ingest, Sage LLM | Trace list, overview, security audit, billing |

HTTP **402** body (planned): `code`, `deficit`, `tier`, `required_credits`, `available_credits`, `meter_slug`.

### Collector changes (planned)

- Free read routes: bypass `MeterCreditQuery` and deficit block
- Ingest: tiered gate + span-based metering
- Files: `applications/hootrix-trace-collector/controller/middleware/credit_gate.go`, `router/router_trace.go`

## Phase 2 (not in docs-only rollout)

- Load `sage_credit_pricing.json` in Go
- Update `credit_meter_rules` seed / migration
- Billing UI token breakdown
- Align collector ingest metering with span counts
