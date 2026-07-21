---
title: Main Site — Product and Technical Design
description: Product and technical specifications for marketing site, account and tenant, internationalization, OAuth/SSO, Agent analysis, etc. (Draft).
---

# Hootrix Main Site — Product and Technical Design

> **Status**: Draft; **§0** organized as **execution standards** directly usable by the team for development, integration, and acceptance. After review approval, §0 can be frozen as **Baseline** (register version number and date in **§17 Revision History**).  
> **Scope**: Public-facing **marketing/product main site** + **account and tenant entry** (similar to [Comet Opik main site](https://www.comet.com/site/) form), can evolve with same brand but separate application from the "Trace data plane console".  
> **Code location**: Backend `applications/hootrix-main-backend`, frontend `applications/hootrix-main-frontend`.

---

## 0. Execution Standards (Deliverable and Acceptance)

This section is a **normative summary**: When conflicting with subsequent chapters, **this section + §9–§12** takes precedence; product details are indexed by **§5** module IDs.

### 0.1 Terminology Strength (Execution Convention)

| Term | Meaning |
|------|--------|
| **MUST** | If not met, the milestone **will not be merged to main branch / will not be released**. |
| **SHOULD** | Default compliance; deviations must be justified with remediation plan in PR/ADR. |
| **MAY** | Pruned by iteration; does not block MVP. |

### 0.2 MVP Scope and Phase Gates (Aligned with §15)

| Phase | Gate (Must be demonstrable or automatable) |
|-------|-------------------------------------------|
| **P0** | All items in **§0.3 P0 Checklist** checked. |
| **P1** | Workspace creation/invitation available; **Workspace-level API Key** creation/revocation available; asynq email (verification/reset) **bilingual** deliverable. |
| **P2** | Enterprise **SSO (OIDC)** at least one E2E; **audit** covers login and key events. |
| **P4** | **§0.4 Agent Analysis Gate** fully satisfied (consistent with §5.8, §7.1). |

### 0.3 P0 Checklist (Main Site MVP — Execution Use)

The following are **MUST**, paste check results in PR description after completion.

**Internationalization and Marketing**

- [ ] Site UI only **`en`**, **`zh-CN`** two languages; copy **forbids** hard-coded long sentences (see §6.1).  
- [ ] Public routes are **`/[locale]/...`**; `/` **MUST** 302 to valid `locale` (§4, §4.1).  
- [ ] `hreflang` + bilingual **sitemap** can be generated (§5.1 M5).  
- [ ] Frontend requests carry **`Accept-Language`**, consistent with current `locale` (§9.1).

**Identity and Account**

- [ ] **Email+Password**: registration, verification email, login, forgot password (§5.2 A1/A3).  
- [ ] **OAuth**: `github`, `google`, `wechat`, `feishu`, `dingtalk`, `douyin` six channels **configurable switches**; if enabled, **MUST** complete E2E (§5.2 A0, §8.3).  
- [ ] OAuth **`state`** **MUST** be validated; `redirect_uri` **whitelist** (§12).  
- [ ] JWT: **access + refresh** strategy implemented; **forbids** logging refresh plaintext (§8.1, §12).  
- [ ] Data tables: **`users`** (including `locale`, `timezone`, etc.), **`oauth_identities`** migrated and writable (§10).

**User Management Center (Minimum Set)**

- [ ] **`/[locale]/settings/profile`**: read/modify `GET/PATCH /users/me` (§4, §9.2, §5.2.1 U1).  
- [ ] **`/[locale]/settings/account`**: password change, email re-binding process runnable (§9.2, U2).  
- [ ] **`/[locale]/settings/api-keys`**: for current Workspace **create/list/revoke** `.../workspaces/:id/api-keys` (§9.2, U4).

**Engineering and Health**

- [ ] API **version prefix** `/api/v1`; error body contains **stable `error.code`** (§9.1).  
- [ ] **`GET /healthz`**, **`GET /readyz`** (depends on PG+Redis) available (§14).  
- [ ] **CI**: frontend/backend **lint + unit test** on default branch is **must-pass** (§0.8).

### 0.4 Agent Analysis (P4) Gate — Execution Use

**MUST** (consistent with §7.1 data validation conventions):

- [ ] Analysis Job: **create / query status / cancel** API available; asynq **independent queue** `trace_ai` (§9.2, §11).  
- [ ] Worker **read-only** Collector/Trace data plane; **forbids** writing production keys to LLM prompts (§7).  
- [ ] Output validated by **JSON Schema**; **L2 copy must not override L1 values**; unverified token savings **must not** be presented as fact (§7.1).  
- [ ] High-risk write operations **must not** auto-execute by default (§7.1 operation classification).

### 0.5 Technical MUST Checklist (Index)

| Topic | Must Items | See |
|-------|-----------|-----|
| Tech Stack | Frontend Next+TS+Tailwind+shadcn+TanStack Query+Zustand; Backend Go+PG+Redis+asynq | §6 |
| Service Boundary | Trace write/query in Collector; main site is control plane + analysis orchestration | §7 |
| REST | `Accept-Language`; stable `error.code`; Workspace resource paths with `:id` | §9 |
| Data | `api_keys` stores **hash only**; `oauth_identities` unique constraint | §10, §12 |
| Security | TLS, OAuth state, API Key and password not logged | §12 |

### 0.6 Requirement ID → Specification Section (Traceability Matrix)

| Domain | ID Prefix | Specification Section | Notes |
|--------|-----------|------------------------|-------|
| Marketing | M1–M6 | §5.1, §4, §4.1 | Includes SEO/i18n |
| Account / Org | A0–A7 | §5.2, §8–§10 | Includes OAuth/SSO |
| User Center | U1–U8 | §5.2.1, §4, §9, §10 | Profile/Billing etc. |
| Data Plane Integration | D1–D3 | §5.3 | With trace application |
| Agent Visualization | V1–V5 | §5.5 | Coordinate with trace-frontend |
| Agent Optimization | O1–O5 | §5.6 | |
| Agent Security | S1–S5 | §5.7, §8.4 | |
| AI Trace Analysis | T1–T8 | §5.8, §7.1–7.2, §9–§11 | |

**Execution Rule**: PR/Issue **SHOULD** tag at least one requirement ID from above table; if no match, first supplement §5 or ADR.

### 0.7 Contracts and Collaboration (SHOULD → Can upgrade to MUST)

- **OpenAPI**: `hootrix-main-backend` **SHOULD** maintain **OpenAPI 3** artifacts for `/api/v1`; `hootrix-main-frontend` **SHOULD** generate or validate request/response types from contracts.  
- **Breaking Changes**: Path or `error.code` changes **MUST** record revision history and bump **API minor version** (e.g., `v1` → `v2`) or provide compatibility period (in PR description).  
- **Cross-repo (trace-frontend / collector)**: Interface changes **MUST** `@` or link counterpart maintainers in PR; **D1–D3** are integration check items.

### 0.8 Quality Gates (CI / Merge Strategy)

| Gate | MUST/SHOULD |
|------|-------------|
| `pnpm` / `go test` default suite pass | MUST (aligned with repo existing CI) |
| Lint / format | MUST |
| PR with DB migration includes `migrate up/down` instructions | SHOULD |
| Security dependency scan | SHOULD (if present, MUST handle high severity) |

### 0.9 Release / Iteration Admission (Copy to Release Checklist)

- [ ] §0.3 or §0.4 corresponding phase checklist checked with evidence (screenshots, E2E links, or CI).  
- [ ] No **P0** security violations (§12).  
- [ ] Config and secrets **not** committed to repo; production secrets from environment/KMS (§13).  
- [ ] **§17 Revision History** appended one line (summary + optional version number).

### 0.10 Documentation Map (For Retrieval)

| Block | Section | Content |
|-------|---------|---------|
| Product & Narrative | §1–§5 | Purpose, brand, positioning, IA, feature module IDs |
| Tech Stack & Architecture | §6–§8 | Frontend/backend, topology, auth/authorization |
| Interface & Data | §9–§11 | REST, PG models, Redis/asynq |
| Security & Ops | §12–§14 | Security checklist, deployment, health checks |
| Plans & Templates | §15–§16 | Milestones, appendix fill-in |
| Changes | §17 | Revision history |

---

## 1. Document Purpose

1. **Execution and Acceptance** uses **§0** as highest priority summary; detailed design in subsequent chapters.  
2. Align **Hootrix main site** positioning, audience, and hero narrative.  
3. Provide **Information Architecture (IA)** and **Feature Module List (checkable for iteration)**, facilitating your PRD detail fill-in.  
4. Define **tech stack, service boundaries, authentication model, API style** and **async task** usage, reducing frontend/backend rework.  
5. Clarify collaboration with **Trace Collector / Trace Frontend** in the repo, avoiding responsibility confusion.  
6. Refine **Agent Visualization, Cost/Efficiency Optimization, Secure Execution** three capabilities, and plan next iteration axis of **"AI Analyze Agent Trace → Verifiable Recommendations → Tunable Operations"**.  
7. Define main site **multi-language (i18n)** first version only **English (`en`)** and **Simplified Chinese (`zh-CN`)**, covering UI, SEO metadata, and **user-touching emails**.  
8. Define **User Management Center**: **Profile**, **Account/Security**, **Workspace API Key**, **Billing/Usage** capabilities and route/API drafts.

---

## 2. Brand and Narrative

### 2.1 Brand Definition

- **Hootrix** = **Hoot** + **Metrics** (owl's "call/alertness" + quantifiable metrics)  
- **One-liner**: **Hootrix listens to everything your agents do.**  
  - Chinese translation: **Hootrix 倾听智能体的一举一动。** (You can replace with more market-appropriate version)

### 2.2 Slogan (To be finalized by you)

Suggest keeping only **one main slogan** + **one sub-copy** in the main site Hero area. Following are placeholder options, choose one or rewrite:

| Type | English Example | Chinese Example |
|------|----------------|-----------------|
| Main Slogan | *Observe. Understand. Improve every agent.* | *观测每一次推理，改进每一个智能体。* |
| Sub-copy | *Traces, metrics, and experiments — in one place.* | *Trace、指标与实验 —— 一站汇聚。* |

> After finalization, sync to frontend `metadata`, Open Graph, and email footer.

### 2.3 Comparison with Opik Main Site (Not Copying)

| Dimension | Opik / Comet Main Site Common Practice | Hootrix Main Site Suggestion |
|-----------|----------------------------------------|------------------------------|
| Hero | Product value + CTA (register / login / docs) | Same; emphasize **Agent Observability** differentiation |
| Conversion | Demo, customer logos, pricing | Fill per your GTM; can start with "Contact Us" |
| Product Entry | Console subdomain or path redirect | Console URL configurable; redirect after login |

---

## 3. Product Positioning

### 3.1 One-Line Positioning

**Hootrix is an observability and continuous optimization platform for AI Agents and LLM applications**: collects Traces and runtime evidence, aligns team mental models in **visualization**, provides verifiable improvements in **optimization** around "fewer tokens / shorter latency / less rework", constrains high-risk tool calls and unauthorized behavior in **secure execution**, and uses **AI analysis** to convert raw Traces into actionable recommendations (human review + data verification).

### 3.4 Three Product Pillars (Agent Main Line)

| Pillar | User-Perceived Value | Data/Tech Dependencies (Summary) |
|--------|---------------------|---------------------------------|
| **Agent Visualization** | See reasoning chains, tool calls, branches, and failures by session/Run/span; support comparison and annotation | Trace model, timeline UI, DAG/sequence diagrams (coordinate with `hootrix-trace-frontend`) |
| **Agent Optimization (Cost + Efficiency)** | Identify redundant context, repeated tool polling, oversized system prompt, excessive ReAct steps, etc.; provide actions like denoising, caching, trimming, routing changes | Token/latency/step fields, baseline aggregation, "before/after optimization" comparison jobs |
| **Agent Secure Execution** | Sensitive tool guardrails, parameter masking display, policy hit auditing, (optional) approval queue and sandbox | Policy engine, sensitivity classification in trace, alignment with IdP/org policies |

Intersection: **AI Trace Analysis** serves both visualization (auto-generated summaries, anomaly clustering), optimization (token-saving recommendations), and security (risk pattern detection). Next phase development focus in **§5.8** and **§7.1–7.3**.

### 3.2 Target Users

| Role | Needs (Examples) |
|------|------------------|
| Platform / Backend Engineers | SDK integration, authentication, data retention, alerts |
| ML / Application Engineers | Trace query, compare Prompt/model versions, **adopt AI optimization recommendations** and verify benefits |
| AI / Prompt Engineers | Reverse-engineer prompt/tool schema changes from Trace, **token budget** vs quality trade-offs |
| Security / Risk Control | **Tool call policies**, sensitive data detection, audit and exception approval |
| Tech Leads | SSO (single sign-on), audit, quotas, multi-environment isolation |
| Marketing / Operations | Main site content, cases, event landing pages

### 3.3 Non-Goals (Explicitly Not Doing in Phase 1)

Suggest writing following in "Out of Scope" to avoid scope creep; if needed, list separately as Phase 2.

- Complex billing engine (can start with manual contract + Stripe placeholder)  
- Real-time collaborative editing (document type)  
- Fully self-developed vector database (if needed, clarify whether to integrate external)  
- **Unapproved AI auto-changing online Agent routing or security policies** (conflicts with §7.1 operation classification, listed as anti-pattern)

---

## 4. Information Architecture (IA)

Following is the **main site frontend** suggested route tree (Next.js App Router friendly). Specific copy and modules to be detailed by you.

```text
# Language prefix (first version only two types, see §4.1): locale ∈ { en, zh-CN }
# Optional: GET / → 302 to /en or /zh-CN (by Accept-Language or default strategy)

/[locale]/
/[locale]/product
  /[locale]/product/traces
  /[locale]/product/metrics
  /[locale]/product/experiments
  /[locale]/product/agent-insights
  /[locale]/product/trace-ai
/[locale]/pricing
/[locale]/docs                     # External link or redirect
/[locale]/blog
/[locale]/customers
/[locale]/about
/[locale]/legal/privacy
/[locale]/legal/terms

# Account and tenant (still under locale for UI consistency)
/[locale]/login
/[locale]/register
/[locale]/forgot-password

# OAuth / SSO: Recommend API domain without locale prefix to avoid multiple callback URL registrations per IdP
/api/v1/auth/oauth/:provider/callback   # Or equivalent path; see §9.2
/sso/callback                             # Enterprise IdP callback (can be same domain as API)

# User management center (after login; suggest consistent with marketing site with [locale])
/[locale]/settings                    # Overview or redirect to profile
/[locale]/settings/profile            # Avatar, display name, locale, timezone (etc.)
/[locale]/settings/account            # Email, password, OAuth bind/unbind, delete account (process to be defined)
/[locale]/settings/security           # Optional: active sessions, 2FA, login history
/[locale]/settings/api-keys           # API Key under current **Workspace context** (see §5.2.1)
/[locale]/settings/billing            # Current Workspace: **subscription/usage/invoices/payment methods** (permission billing)
/[locale]/settings/members            # Optional: same page or sub-route as workspace members/invites

# Post-login redirect to console (can be without locale, sub-app has its own i18n)
/app                                   # Optional: deeplink to trace-frontend
```

### 4.1 Multi-Language (First Version: English + Simplified Chinese)

| Item | Convention |
|------|------------|
| **Supported Scope (v1)** | **English `en`**, **Simplified Chinese `zh-CN`** (BCP 47); Japanese and other third languages not included (defer to **§15 P3+**). |
| **URL Strategy** | Path prefix **`/[locale]/...`**; marketing and account pages **MUST** have locale for sharing and SEO. |
| **Default Language** | Negotiated by config `DEFAULT_LOCALE` (e.g., `en`) + `Accept-Language`; root path `/` only redirects, does not host content. |
| **Switcher** | Header language switch: replace `en` ↔ `zh-CN` on same path, preserve query; when logged in, **synchronously write** `users.locale` (see §10). |
| **SEO** | `metadata.alternates.languages` (`en`, `zh-CN`), `hreflang`; `sitemap` lists URLs for both languages. |
| **Backend Error Messages** | Prefer returning **stable `error.code`**, frontend maps copy by locale; if returning `message`, must match request **`Accept-Language`** (`en` / `zh-CN`). |
| **Email / asynq** | Verification, password reset templates **bilingual** or send based on `user.locale`. |
| **With Trace Console** | If redirecting to `hootrix-trace-frontend`, must agree on consistent locale parameter or Cookie key name (e.g., `NEXT_LOCALE`) to avoid language jumps. |

**Notes**:

- **Marketing pages** and **logged-in apps** suggest layered caching and layout (marketing pages can use ISR/SSG, account area CSR + RSC data fetching).  
- If **Trace detail UI** already in `hootrix-trace-frontend`, main site only needs **unified login state** and **redirect links** (avoid duplicate implementations).  
- **Login / Register**: Must support **GitHub, Google, WeChat, Feishu, DingTalk, Douyin** OAuth (or equivalent flows per platform) and **custom email** (password + email verification); specific tracking and account merging see **§8.3**.

---

## 5. Feature Module List (For You to Fill Details)

Each item below can be expanded to: user story, acceptance criteria, analytics, dependent services.

### 5.1 Marketing and Content

| ID | Module | Description | Priority (Suggested) |
|----|--------|-------------|----------------------|
| M1 | Home Hero | Brand, Slogan, main CTA, product screenshots/video | P0 |
| M2 | Feature Blocks | Trace / **Agent Visualization** / **Cost Optimization** / **Secure Execution** / AI Insights cards | P0 |
| M3 | Social Proof | Logo wall, testimonials, case entry | P1 |
| M4 | Footer | Link matrix, status page, GitHub/Discord | P1 |
| M5 | SEO / OG | `metadata`, **`hreflang` (en / zh-CN)**, bilingual **sitemap** | P0 |
| M6 | **Internationalization i18n (v1)** | **Only `en` + `zh-CN`**: route prefix, copy directory, default language and switcher; consistent with **§4.1** | P0 |

### 5.2 Account and Organization (Main Site Backend Core)

| ID | Module | Description | Priority |
|----|--------|-------------|----------|
| A0 | **Login / Registration Methods (Overview)** | **GitHub**, **Google**, **WeChat**, **Feishu**, **DingTalk**, **Douyin** OAuth + **Custom Email** (password registration/login); account binding and merging strategy see **§8.3** | P0 |
| A1 | Custom Email | Registration, email verification, password login, password change; `email` suggested **nullable** until OAuth user supplements binding | P0 |
| A2 | Social / App OAuth Login | Independent Client ID per channel, callback URL, scope; after successful login, issue JWT consistent with this system | P0 |
| A3 | Forgot Password | Only for **email+password** users; OAuth-only users go through "channel re-authorization" | P0 |
| A4 | Enterprise SSO (Single Sign-On) | Organization-owned IdP (OIDC preferred / SAML optional); separate track from A0 social OAuth (different configuration dimension) | P1 |
| A5 | Organization (Workspace) | Create, invite members, role RBAC | P0 |
| A6 | API Key (Workspace-level) | Create/rotate/revoke; see **§5.2.1 U4** | P1 |
| A7 | Audit Logs | Login, OAuth bind/unbind, key rotation, enterprise SSO events | P2 |

### 5.2.1 User Management Center (Profile / API Keys / Billing, etc.)

> **Scope**: Post-login "**My Account + Current Workspace Settings**" aggregation area (main site `hootrix-main-frontend`); intersects with **organization/members** (A5), **audit** (A7). API uses **Workspace as billing and key boundary** (individual developers can default to self-created Workspace).

| ID | Module | Description | Priority |
|----|--------|-------------|----------|
| U1 | **Profile** | Display name, avatar (upload or Gravatar), **`locale`**, timezone; aligns with `GET/PATCH /users/me` | P0 |
| U2 | **Account (Account Security)** | Email change (re-verification), **password change** (email users only), **OAuth binding list** and "link more login methods", logout all devices (optional) | P0 |
| U3 | **Security** | Active session list, optional **TOTP 2FA**, login notifications; linked with audit (A7) | P2 |
| U4 | **API Key** | Under current Workspace **create / list (masked) / revoke**; prefix + one-time plaintext secret; **scope** (read trace / write collector, etc.) can be refined later | P1 |
| U5 | **Billing** | **Plan**, usage summary (trace count, analysis job count, etc. placeholder), **payment methods**, **invoice/receipt** list; first phase can be "placeholder + contact us" | P1 placeholder / P2 integrate Stripe etc. |
| U6 | **Usage and Quota** | Workspace-level quota display (consistent with Collector / AI analysis limits); over-limit alert and upgrade CTA | P1 |
| U7 | **Notification Preferences** | Email: product updates, billing, security alerts (toggle by category) | P2 |
| U8 | **Delete Account** | Cooling period + confirmation copy; handle Workspace **owner** transfer or dissolution strategy (PRD must write) | P2 |

**Permissions**: **U5 / U6** default only `owner` and **`billing` role** (see §8.4); **U4** suggested `admin`+; **U1–U2** for self.

**Frontend Context**: Settings area must clearly indicate **current `workspace_id`** (from JWT claim, sub-path like `/settings/w/:wid/...` or Workspace switcher), **U4 / U5 / U6** APIs all carry this id.

**Channel Implementation Notes (for R&D task breakdown)**

| Channel | Typical Protocol | Notes |
|---------|------------------|-------|
| GitHub | OAuth2 Authorization Code | `user:email` etc. scope; enterprise scenarios can coordinate with organization restrictions |
| Google | OIDC / OAuth2 | Google Identity; note domestic network and compliance |
| WeChat | OAuth2 (Open Platform **Website Application** or **Mobile Application**) | Different from official account/mini-program system; PRD must fix "scan QR code Web login" or "WeChat in-app H5" scenario; requires **WeChat Open Platform** qualification and review |
| Feishu | OAuth2 | Feishu Open Platform; enterprise self-built app vs store app selected by GTM |
| DingTalk | OAuth2 / Scan Code Login | Enterprise internal app vs third-party enterprise app different paths; must choose one and clarify |
| Douyin | Douyin Open Platform OAuth | Product form primarily logging in with **Douyin account** must verify open platform capabilities and entity qualification; if only supplementary channel can schedule P1 |

### 5.3 Integration with Observability Data Plane

| ID | Module | Description |
|----|--------|-------------|
| D1 | Console Entry URL | Configure per environment `NEXT_PUBLIC_TRACE_APP_URL` etc. |
| D2 | Cross-App Login | Plan A: Share top-level domain Cookie; Plan B: OIDC delegation; requires security review |
| D3 | Tenant Context Passing | Collector user isolation based on platform `user_id` (see [Trace User Authentication and Data Isolation](../../../docs/trace-user-auth-and-isolation.md)); observability layer can pass `workspace_name` for UI filtering, **excludes** main site `workspace_id` |

### 5.4 Operations and Growth (Optional)

| ID | Module | Description |
|----|--------|-------------|
| G1 | Newsletter Subscription | Integrate ESP |
| G2 | Demo Booking Form | Write to CRM or email |
| G3 | Documentation Search | If docs external, main site only search box redirect |

### 5.5 Agent Visualization (Product List)

| ID | Module | Description | Priority |
|----|--------|-------------|----------|
| V1 | Reasoning Chain Timeline | Aggregate llm_input / tool / error events by `thread_key` / `trace_root_id`; support subtree collapse | P0 (aligned with trace-frontend) |
| V2 | Tool Call Graph | Visualize tool nodes and dependencies (DAG / Flow); highlight failures and retries | P1 |
| V3 | Token Heatmap | Show prompt / completion breakdown on single run or span, help locate "who's consuming tokens" | P1 |
| V4 | Cross-Run Comparison | Trace comparison view under same Prompt version, different models or routing | P2 |
| V5 | Semantic Summary | One-click generate "this Agent goal—outcome—key branches" Chinese/English summary (can be produced by **§5.8** AI analysis) | P1 |

### 5.6 Agent Optimization: Cost and Efficiency (Product List)

| ID | Module | Description | Priority |
|----|--------|-------------|----------|
| O1 | Redundant Context Diagnosis | Detect duplicate system fragments, history round accumulation, irrelevant retrieval blocks; estimate trimmable tokens | P0 |
| O2 | Step / Tool Storm | Alert on patterns like excessive ReAct loops, repeated tool calls with no progress | P0 |
| O3 | Routing and Cache Suggestions | Suggest "try small model first", "intent classification then cheap routing", "short-term cache key for tool results" etc. (requires human review) | P1 |
| O4 | Prompt-Level Diff and Version Tags | Trace carries prompt_version / agent_id, comparative analysis | P1 |
| O5 | Optimization Experiment Job | User checks suggestions → generate "comparison trace job" or export as new config draft (integrate with experiment platform) | P2 |

**North Star Metrics (suggest quantifying in PRD)**: Single task **token cost**, **P95 end-to-end latency**, **tool call count**, **first-pass success rate** (complete without human intervention); all "optimization" features should regress to one of above.

### 5.7 Agent Secure Execution (Product List)

| ID | Module | Description | Priority |
|----|--------|-------------|----------|
| S1 | Tool Risk Classification | Tag risk for database writes, transfers, public network requests, code execution etc.; highlight in trace | P0 |
| S2 | Parameter Masking and Display Strategy | UI defaults to masking; download/copy requires permission and audit | P0 |
| S3 | Policies and Guardrails | Organization-level rules: forbid certain tools, restrict domain whitelist, parameter schema validation failure blocks (execution side + trace verification) | P1 |
| S4 | Approval Queue (Optional) | High-risk tools "approve after send" or "approve before send", trace linked with audit | P2 |
| S5 | Jailbreak / Injection Pattern Library | Cluster suspicious user inputs and abnormal assistant behavior from trace (share model/rule layer with AI analysis) | P2 |

### 5.8 AI Trace Analysis Engine (**Next Development Phase Focus**)

> **Goal**: Perform **offline/near-real-time AI analysis** on existing Agent Traces, output **structured optimization recommendations** and **actionable items** (partially automatic, partially requiring confirmation), making **efficiency improvement and token savings** have **recalculable trace-level evidence**, and form "recommendation → (optional) apply patch → re-run comparison" loop.

| ID | Module | Description | Acceptance Criteria (Draft) |
|----|--------|-------------|---------------------------|
| T1 | **Analysis Job** | User or rule triggered: for single thread, batch within time window, or scheduled scan; status `queued/running/succeeded/failed` | Job queryable, cancellable; idempotent key avoids duplicate charges |
| T2 | **Feature Extraction (Deterministic)** | Parse from trace: per-round tokens, tool call sequence, error codes, retry count, span, model name etc., **without LLM** | Consistent with Collector/DB fields; unit tests cover parser |
| T3 | **LLM Analysis Layer** | Send "structured features + masked fragments" to analysis model, output JSON schema: problem root cause, recommendation list, confidence | Output validated by **schema**; failure retry and degradation (rules only) |
| T4 | **Recommendation Types (Initial Enumeration)** | Example: `trim_context`, `merge_tools`, `reduce_react_steps`, `add_cache_key`, `change_routing`, `harden_tool_schema`, `add_safety_check` | Each recommendation binds **evidence pointers** (span_id / event_idx / aggregate SQL) |
| T5 | **Data Foundation Validation** | Each recommendation carries **baseline metrics** and **estimated delta** (e.g., "if delete 3 duplicate history segments, this run saves ~N tokens"); support "**hypothetical apply**" simulation (only based on trace replay statistics, no real LLM call) or configurable **shadow run** | User sees "evidence from which spans"; forbid unverified numbers |
| T6 | **Operation Loop** | CTA: **copy Prompt patch**, **generate MR description**, **write back Agent config draft** (YAML/JSON), **create comparison experiment** | Operations write audit; sensitive write operations require permission |
| T7 | Human Review and Feedback | User like/dislike/annotate reason for recommendations, used for subsequent evaluation and fine-tuning (not as automatic training source without consent unless your policy allows) | Privacy and compliance review |
| T8 | **Cost and Quota** | Workspace-level: analysis model call count, trace sample limit; anti-abuse rate limiting (Redis) | Observability: analysis job itself has trace (Dogfooding) |

### 5.9 Division of Labor with `hootrix-trace-frontend`

| Capability | Suggested Location | Description |
|------------|---------------------|-------------|
| Trace browsing, real-time stream, debug-level details | `hootrix-trace-frontend` | Existing capability, avoid main site duplicating work |
| AI analysis Job, recommendation storage, quota, enterprise policy linkage | `hootrix-main-backend` + PG | Clear control plane and analysis result ownership |
| Analysis reading trace | **Read Collector existing API** or main site backend internal network forwarding | Ownership and key separation; avoid Postgres double-write trace |
| Main site "selling points" and login traffic | `hootrix-main-frontend` | Deep pages can iframe/same-domain reverse proxy or redirect with SSO |

---

## 6. Tech Stack (Convention)

### 6.1 Frontend (`hootrix-main-frontend`)

| Technology | Purpose |
|------------|---------|
| **Next.js** (App Router suggested) | SSR/SSG, routing, SEO |
| **next-intl** (or equivalent aligned with existing `hootrix-trace-frontend`) | **v1: `en`, `zh-CN`** route prefix, server/client copy, `metadata` multi-language |
| **TypeScript** | Type safety |
| **Tailwind CSS** | Layout and design tokens |
| **shadcn/ui** | Accessible component base |
| **TanStack Query** | Server state, caching, retry; **analysis Job polling / SSE** |
| **Zustand** | Lightweight client UI state (theme, drawer, wizard steps, etc.); **locale based on URL**, avoid RSC hydration inconsistency |

**Engineering Recommendations**:

- Copy centralized in **`messages/en.json`**, **`messages/zh-CN.json`** (or split by domain); forbid hard-coding user-visible long sentences.  
- API client centralized layer (`lib/api`), uniformly add `Authorization`, **`Accept-Language`** (sync with current `locale`), error normalization.  
- Contract with backend can use **OpenAPI** to generate types, or manually write Zod to validate responses.  
- Marketing pages minimize `use client`, account forms then client-side.

### 6.2 Backend (`hootrix-main-backend`)

| Technology | Purpose |
|------------|---------|
| **Go** (existing Gin stack can continue) | REST API, middleware, business services |
| **Middleware** | Parse **`Accept-Language: en | zh-CN`** (invalid values fall back to default), used for **email tasks** and optional server-side `error.message` |
| **PostgreSQL** | User, organization, permission, audit, configuration etc. main transaction data |
| **Redis** | Cache (session additional info, public display config), rate limiting count |
| **asynq** | Email, Webhook, **Trace AI analysis jobs**, batch processing and retry |

**Align with existing code**: When repo main backend already has JWT, SSO (single sign-on), Redis, DB etc. basic capabilities, this design is considered **evolution target**; implement incremental changes based on actual package structure.  
**Trace AI Analysis**: Prioritize implementing with **asynq Worker + independent analysis package**, can start with HTTP API process same binary multi-mode, or split microservice; **analysis LLM API Key** stored separately from tenant data.

---

## 7. System Architecture (Logical View)

```mermaid
flowchart TB
  subgraph clients [Clients]
    Browser[Browser Main Site]
    SDK[Agent SDK / Collector]
  end

  subgraph main_fe [hootrix-main-frontend]
    Marketing[Marketing Pages]
    AuthUI[Login Register Settings]
  end

  subgraph main_be [hootrix-main-backend]
    API[REST API]
    Auth[JWT + SSO]
    Worker[asynq Worker]
  end

  subgraph data [Data]
    PG[(PostgreSQL)]
    Redis[(Redis)]
  end

  subgraph trace_stack [Optional: Existing Trace Stack]
    TraceFE[hootrix-trace-frontend]
    TraceCol[hootrix-trace-collector]
  end

  Browser --> Marketing
  Browser --> AuthUI
  AuthUI --> API
  API --> Auth
  API --> PG
  API --> Redis
  API --> Worker
  Worker --> PG
  Worker --> Redis
  AuthUI -.Redirect.-> TraceFE
  SDK --> TraceCol
  TraceCol -.API Key / Tenant.-> API
```

**Boundary Principles**:

- **Main Site Backend**: Identity, organization, billing placeholder, **control plane** API for console/Collector; **Trace AI analysis job orchestration, recommendation and experiment metadata persistence, quota**.  
- **Trace Collector**: High-throughput write, Trace query, streaming interface; **does not** handle marketing site logic; **can provide read-only query interface for analyzer** (intranet + service account).  
- If short-term cannot connect "TraceCol → main-backend" validation, can keep local API Key on Collector side, main site only sends redirect links (gradual evolution).  
- **Analysis Worker**: Default **read-only** trace in Collector/object storage; **forbids** writing complete production keys to analysis prompts; output must be validated by **schema + evidence chain** before display.

### 7.1 AI Trace Analysis Pipeline (Next Phase Architecture)

```mermaid
flowchart LR
  subgraph ingest [Read-Only Data Plane]
    TraceCol[hootrix-trace-collector]
  end

  subgraph control [Control Plane hootrix-main-backend]
    API2[REST: Create/Query Analysis Job]
    Feat[Feature Extractor Deterministic]
    Val[Evidence and Metrics Validation]
    Store[(PostgreSQL: Recommendations and Jobs)]
  end

  subgraph async [Async]
    Q[asynq Redis Queue]
    W[Analysis Worker]
  end

  subgraph llm [External]
    LLM[Analysis LLM API]
  end

  API2 --> Q
  Q --> W
  W --> TraceCol
  W --> Feat
  Feat --> LLM
  LLM --> Val
  Val --> Store
  API2 --> Store
```

**Data Foundation Validation (Hard Convention)**

1. **Layered Evidence**: `L0` original event reference (event id / offset); `L1` deterministic aggregation (e.g., `sum(completion_tokens)`); `L2` LLM-generated semantic explanation. When displaying to users, **L2 must not override L1 values**; if conflict, L1 takes precedence and LLM output marked red.  
2. **"Save token" type recommendations**: Must attach **recalculable formula** or **shadow trimming simulation** results (e.g., character/token estimate after rule trimming history in trace), and note if model tokenizer unknown use **upper/lower bound interval**.  
3. **"Change routing / Switch model" type recommendations**: Default only **documented + config draft**, not auto-change online routing; if future supports auto-deployment, must **two-person approval + rollback point**.  
4. **Security type recommendations**: Must reference **specific tool name, parameter schema, hit rule ID**; avoid generic "strengthen security".

**Recommendation → Operation (Permission Classification)**

| Operation Type | Example | Default Policy |
|----------------|---------|----------------|
| Read-only | Display evidence chain, download analysis report | Login readable |
| Low-risk Write | Copy prompt fragment, create config draft JSON | `member`+ |
| Medium-risk Write | Write back GitOps repo branch, trigger shadow comparison run | `admin`+ |
| High-risk Write | Production Agent routing switch, disable tool guardrails | `owner` + audit + (optional) approval ticket |

### 7.2 LLM Analysis Prompt and Output Schema (Technical Draft)

- **Input**: Masked span summary table (JSON) + deterministic feature vector + organization-allowed "optimization goal" weights (cost vs quality vs latency).  
- **Output JSON Schema (example fields)**: `issues[]`, `recommendations[]` (including `type`, `rationale`, `evidence_refs`, `estimated_token_delta`, `confidence`), `safety_flags[]`.  
- **Implementation**: Go internal `jsonschema` validation; can choose **structured output** (vendor JSON mode / tool calling) to reduce parsing failure rate.

---

## 8. Authentication and Authorization

**Terminology Note**: **SSO** in this document refers to **Single Sign-On**. After a user completes identity verification once through an enterprise **Identity Provider (IdP)**, they can access multiple applications that have established trust with the IdP (e.g., main site, Trace console) without maintaining separate account passwords for each application (can coexist with local account password login, specific merging strategy see next section).

### 8.1 JWT Auth

| Issue | Suggestion |
|-------|------------|
| Access Token | Short TTL (e.g., 15m), choose HS256/RS256; multi-service suggests **RS256** + JWKS |
| Refresh Token | Long TTL + rotation; store in HttpOnly Cookie or secure storage |
| Claims | `sub` (user ID), `org_id` / `workspace_ids`, role list; optional **`amr`** (authentication method: `password` / `oauth:github` etc.) for audit |
| Revocation | Redis maintains `jti` blacklist or version number `token_version` |

### 8.2 SSO (Single Sign-On)

| Issue | Suggestion |
|-------|------------|
| Protocol | Prefer **OIDC**; SAML schedule per enterprise customer demand |
| Binding | Organization-level enable SSO; domain email auto-join (optional) |
| Account Merging | Email conflict strategy must be specified in PRD |

### 8.3 Login and Registration Methods (GitHub / Google / WeChat / Feishu / DingTalk / Douyin + Custom Email)

**Product List (Must support all, can phase launch)**

| Method | Description |
|--------|-------------|
| **Custom Email** | Email + password registration; email verification; login / forgot password / password change; rate limiting and anti-brute-force (Redis) |
| **GitHub** | OAuth2 Authorization Code, fetch public email or `user:email` |
| **Google** | OAuth2 / OIDC (Google Identity) |
| **WeChat** | WeChat Open Platform OAuth (**website app scan code** or your selected H5/PC solution); different from official account/mini-program login credentials, must hardcode one type in config |
| **Feishu** | Feishu Open Platform OAuth2 (mainly self-built apps) |
| **DingTalk** | DingTalk Open Platform OAuth2 / scan code login (enterprise internal app path must distinguish between environments) |
| **Douyin** | Douyin Open Platform OAuth; if qualification or scenario limited, can first gray-scale switch off, keep code extension point |

**Distinction from §8.2 Enterprise SSO**

| Dimension | Social / Platform OAuth (This Section) | Enterprise SSO (§8.2) |
|-----------|----------------------------------------|----------------------|
| Typical Scenario | Individual developers, small/medium teams quick registration | Enterprise forced to use own IdP |
| Configuration Subject | Platform-level Client ID (global or per environment) | Configure IdP metadata per `workspace` |
| Callback Path | `/oauth/callback` or `/api/v1/oauth/...` | `/sso/callback` etc. |

**Account Merging (Must hardcode rules in PRD)**

- **Same Email**: OAuth returns email matching existing local user email → auto-link or prompt confirm binding.  
- **No Email OAuth** (some channels): When creating `user`, `email` is empty, require supplement email binding before sensitive operations (invitation, billing, etc.).  
- **Forbid Silent Merge**: Ignore probability of same `subject` across different channels; base on **verified email** or **user explicit confirmation**.  
- **First Visit Language (v1)**: When registering or OAuth **first creates user**, write **`users.locale`**, value limited to **`en` \| `zh-CN`**, source priority: `hootrix_locale` Cookie → `Accept-Language` → `DEFAULT_LOCALE` (consistent with **§4.1**).

Minimum set: `owner`, `admin`, `member`, `billing` (optional).  
Resource dimensions: `workspace`, `api_key`, `audit_log`, **`user_profile`** (self or admin), **`billing`** (Workspace subscription and payment), **`trace_analysis_job`**, **`recommendation`**, **`guardrail_policy`** (aligned with §5.7).

---

## 9. REST API Conventions

### 9.1 General

- **Version Prefix**: `/api/v1/...`  
- **Content-Type**: `application/json`; file upload TBD  
- **Accept-Language**: Client should send **`en`** or **`zh-CN`** (consistent with current page `locale`); if not sent, backend uses user preference `users.locale` or `DEFAULT_LOCALE`.  
- **Error Body**: Unified structure, e.g., `{ "error": { "code": "string", "message": "string", "details": {} } }` — **`code` stable**; `message` is human-readable copy, language must match **Accept-Language** (v1 only English/Simplified Chinese).  
- **Pagination**: `cursor` or `page+page_size`, response includes `next_cursor` / `total` (per scenario)

### 9.2 Route Draft (For OpenAPI Expansion)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | **Email+Password** registration (triggers verification email) |
| POST | `/api/v1/auth/login` | **Email+Password** login, returns JWT |
| GET | `/api/v1/auth/oauth/providers` | Returns currently enabled OAuth list in current environment (for login page rendering) |
| GET | `/api/v1/auth/oauth/:provider/start` | 302 to IdP; server generates **state** stored in Redis (CSRF protection) |
| GET | `/api/v1/auth/oauth/:provider/callback` | Validate `state`, exchange token, create/link user, issue JWT (or Set-Cookie) |
| POST | `/api/v1/auth/refresh` | Refresh |
| POST | `/api/v1/auth/logout` | Revoke refresh |
| GET | `/api/v1/users/me` | Current user (Profile summary: includes `locale`, avatar URL, OAuth summary, etc.) |
| PATCH | `/api/v1/users/me` | Update profile (**`locale`**, display_name, timezone, etc.) |
| POST | `/api/v1/users/me/password` | **Password change** (email users; body: old password + new password) |
| POST | `/api/v1/users/me/email/request-change` | Initiate email re-binding (send verification email to new email) |
| POST | `/api/v1/users/me/email/confirm` | Confirm re-binding (token) |
| GET | `/api/v1/users/me/oauth-identities` | List of bound social logins |
| DELETE | `/api/v1/users/me/oauth-identities/:id` | Unbind (must keep at least one login method) |
| GET | `/api/v1/users/me/sessions` | Optional: active refresh / session list |
| DELETE | `/api/v1/users/me/sessions/:id` | Optional: revoke single session |
| POST | `/api/v1/workspaces` | Create workspace |
| GET | `/api/v1/workspaces` | List |
| GET | `/api/v1/workspaces/:id` | Detail |
| POST | `/api/v1/workspaces/:id/invites` | Invite members |
| POST | `/api/v1/workspaces/:id/api-keys` | Create **Workspace** API Key (**one-time** return secret; only store hash) |
| GET | `/api/v1/workspaces/:id/api-keys` | List (masked) |
| DELETE | `/api/v1/workspaces/:id/api-keys/:key_id` | Revoke |
| GET | `/api/v1/workspaces/:id/billing/summary` | **Billing summary**: plan, period, usage placeholder (requires `billing` or `owner`) |
| GET | `/api/v1/workspaces/:id/billing/invoices` | Invoice/receipt list (placeholder can be empty array) |
| POST | `/api/v1/workspaces/:id/billing/checkout` | Initiate checkout session (Stripe etc.; placeholder can 501) |
| PATCH | `/api/v1/workspaces/:id/billing` | Update billing info (e.g., tax number, billing email; fields TBD) |
| POST | `/api/v1/workspaces/:id/trace-analysis/jobs` | Create **AI Trace Analysis** job (body: `thread_key` / `trace_root_id` / time window, etc.) |
| GET | `/api/v1/trace-analysis/jobs/:job_id` | Query Job status and progress |
| GET | `/api/v1/trace-analysis/jobs/:job_id/result` | Get structured results (recommendation list + evidence); 202 if incomplete |
| POST | `/api/v1/trace-analysis/jobs/:job_id/cancel` | Cancel queued job |
| POST | `/api/v1/recommendations/:id/feedback` | User accept/reject/note on single recommendation (drive iteration) |
| POST | `/api/v1/recommendations/:id/actions` | Trigger **low-risk** operations (e.g., generate config draft); medium/high-risk go through separate approval API (TBD) |

Single Sign-On (SSO) related: `/.well-known/openid-configuration` provided by **enterprise** IdP; this service provides `GET/POST /api/v1/sso/...` specific paths finalized per selected library.  
**`:provider` enumeration (suggested)**: `github`, `google`, `wechat`, `feishu`, `dingtalk`, `douyin` (consistent with config keys,便于审计与开关).

### 9.3 Idempotency

For **creation-type** interfaces that may retry (invitation, keys, **billing checkout**), suggest supporting `Idempotency-Key` header (optional Phase 2).

---

## 10. Data Model Draft (PostgreSQL)

Following entity names for review, fields to be detailed by you in sub-documents.

| Entity | Key Fields (Example) |
|--------|----------------------|
| `users` | id, email **nullable**, password_hash **nullable**, email_verified_at, display_name, avatar_url, **timezone** (nullable, IANA), **locale** (`en` \| `zh-CN`, default `DEFAULT_LOCALE`), **sso_subject** (nullable, **enterprise SSO §8.2** IdP subject), created_at |
| `oauth_identities` | id, user_id, provider (github/google/wechat/feishu/dingtalk/douyin), provider_user_id **unique(provider, provider_user_id)**, raw_profile JSONB, linked_at |
| `workspaces` | id, name, slug, plan, created_at |
| `workspace_members` | workspace_id, user_id, role |
| `refresh_tokens` | id, user_id, jti, expires_at, revoked_at |
| `api_keys` | id, **workspace_id**, created_by_user_id, name, prefix, secret_hash, scopes, last_used_at, revoked_at |
| `user_notification_prefs` | user_id, channel, categories JSONB (product/billing/security), optional |
| `billing_customers` | id, workspace_id, provider (`stripe` etc.), external_customer_id **unique**, created_at |
| `billing_subscriptions` | id, workspace_id, provider, external_subscription_id, status, current_period_end, plan_slug, metadata JSONB |
| `billing_invoices` | id, workspace_id, provider, external_invoice_id, amount_cents, currency, status, issued_at, pdf_url |
| `audit_events` | id, actor_id, action, resource, metadata, created_at |
| `trace_analysis_jobs` | id, workspace_id, trigger_user_id, target_thread_key, status, idempotency_key, model_id, token_usage, error, created_at, finished_at |
| `trace_analysis_results` | id, job_id, feature_snapshot JSONB, raw_llm_output JSONB, validated_output JSONB, schema_version |
| `recommendations` | id, job_id, type, title, body, evidence_refs JSONB, metrics_before JSONB, estimated_metrics_after JSONB, confidence, user_feedback |
| `guardrail_policies` | id, workspace_id, rules JSONB, enabled, version (sync with execution side policy TBD) |

**Index Suggestions**: `users.email` **partial unique** (`WHERE email IS NOT NULL`); `workspace_members (workspace_id, user_id)` unique; `api_keys.prefix` unique (for O(1) lookup); `billing_customers (workspace_id)`; `billing_subscriptions (workspace_id, status)`; `trace_analysis_jobs (workspace_id, status, created_at)`; `recommendations (job_id)`; **`oauth_identities (provider, provider_user_id)` unique**.

---

## 11. Redis and asynq

### 11.1 Redis Usage Division

| Usage | Key Example | Description |
|-------|-------------|-------------|
| Rate Limiting | `ratelimit:ip:{ip}` | Login, registration, OAuth start |
| Cache | `config:public` | Pricing table, feature switches (short TTL) |
| Session Auxiliary | `session:{sid}` | If using server-side session extension |
| OAuth | `oauth:state:{state}` | Short-term storage PKCE verifier / redirect_uri (TTL suggest ≤10min) |

### 11.2 asynq Task Types (Example)

| Queue | Task | Description |
|-------|------|-------------|
| `mail` | `send_verification_email` | Registration verification; language from **`user.locale`** or registration request locale |
| `mail` | `send_password_reset` | Password reset; same as above |
| `webhook` | `notify_crm` | Form submission (optional) |
| **`trace_ai`** | **`run_trace_analysis_job`** | Fetch trace → feature extraction → call LLM → validate → write PG; supports retry and dead letter |
| **`trace_ai`** | **`recompute_metrics_only`** | Deterministic recompute only (no LLM), for cost verification or user "data only" |
| **`trace_ai`** | **`shadow_simulate_trim`** | Context trimming simulation for single job, refresh `estimated_metrics_after` |

**Reliability**: Task idempotency keys, dead letter queue, monitoring (Prometheus / OTel) suggested to complete in ops documentation. **Analysis queue** isolated from mail queue to avoid mutual blocking.

---

## 12. Security and Compliance (Checklist)

- **Transmission**: Site-wide TLS; HSTS.  
- **Password**: Argon2id or bcrypt (cost factor configurable).  
- **Headers**: CORS whitelist; `Content-Security-Policy` baseline.  
- **Logging**: Forbid plaintext passwords and refresh tokens; API Key stores hash only.  
- **OAuth**: Enforce **`state`** (and optional **PKCE**); **redirect_uri** whitelist; each channel Client Secret via key management; **forbid** long-term storage of third-party `access_token` in database (unless product explicitly needs and encrypted).  
- **Privacy**: Privacy policy URL, data retention period, export and deletion (GDPR-type requirements schedule as needed).  
- **AI Analysis**: Prompts and trace fragments **minimum necessary principle**; retain **data retention policy** (e.g., delete `raw_llm_output` within 30 days); users can disable "semantic layer" keeping only L0/L1 metrics.  
- **Prompt Injection**: Analysis interface input must validate `thread_key` belongs to current workspace; prevent malicious ID inducing leakage of other tenant traces.

---

## 13. Deployment and Environment

| Environment | Purpose |
|-------------|---------|
| `local` | Local Docker Compose: Postgres + Redis + frontend/backend |
| `staging` | Integration, preview single sign-on (SSO) |
| `production` | Main site domain + console subdomain |

**Configuration**: 12-factor; secrets from environment variables or key management (Vault / KMS).

---

## 14. Observability and Health

Main site backend itself should expose:

- `GET /healthz` (liveness)  
- `GET /readyz` (depends on Postgres/Redis)  
- **OpenTelemetry** (optional): "self-bootstrapping observability" consistent with Hootrix brand.

---

## 15. Milestone Suggestions (You Can Change Priority)

| Phase | Deliverables |
|-------|--------------|
| P0 | Home + static footer; **`[locale]`: `en` + `zh-CN` full site UI and SEO**; **email registration login + GitHub/Google/WeChat/Feishu/DingTalk/Douyin OAuth**; JWT; Postgres + `oauth_identities`; basic CI |
| P1 | Workspace + invitation; API Key; asynq email tasks (**bilingual templates**) |
| P2 | Single Sign-On (SSO) OIDC; audit logs; console redirect and shared login solution |
| P3 | Pricing page, billing integration; **third language and regional variants** (beyond v1 `en` / `zh-CN`) |
| **P4 (Agent Intelligence)** | **Deterministic feature extraction + Job API + asynq analysis Worker**; **L0/L1 evidence chain and schema-validated recommendation list**; trace-frontend side **"one-click analysis" entry** and main site quota |
| P5 | **Shadow trimming / token estimation**, comparison experiment integration; **guardrail rules** and trace highlight integration; human review loop for multi-model routing recommendations |

---

## 16. Appendix for You to Fill (Template)

### 16.1 Competitors and Differentiation

(Blank: list 3 competitors + Hootrix differentiation points)

### 16.2 Hero Copy Table

| Block | Title | Sub-copy | CTA |
|-------|-------|----------|-----|
| Hero | | | |
| Feature 1 | | | |

### 16.3 Non-Functional Requirements (NFR)

| Item | Target Value |
|------|--------------|
| Home TTFB | |
| API P99 | |
| RTO / RPO | |

---

### 16.4 AI Recommendation Acceptance and Data Validation (Template)

| Recommendation Type | Required L1 Evidence | User-Visible Verification Action |
|---------------------|---------------------|---------------------------------|
| trim_context | Token count per segment, duplication hash | Expand trimmed span list, simulation interval |
| … | … | … |

---

## 17. Revision History

| Date | Author | Change Summary |
|------|--------|---------------|
| 2026-05-12 | Architecture Draft | Initial: brand, IA, feature list, frontend/backend tech stack, authentication, API and data draft |
| 2026-05-12 | Architecture Draft | Add: Agent visualization/optimization/security, **AI Trace Analysis**, §7.1–7.2, REST/DB/asynq, milestones P4–P5 etc. |
| 2026-05-12 | Architecture Draft | Add: login/registration **GitHub/Google/WeChat/Feishu/DingTalk/Douyin** + email; §8.3, `oauth_identities`, Redis `oauth:state` |
| 2026-05-12 | Architecture Draft | Add: **multi-language v1** `en` + `zh-CN` (§4.1, §6, §9.1, `users.locale`, email bilingual, P0/P3) |
| 2026-05-12 | Architecture Draft | Add: **User Management Center** (Profile, Account, Security, **Workspace API Key**, **Billing/Usage**); §4 `settings/*` routes, §5.2.1, §8.4 resources, §9.2 REST, §10 billing-related table draft |
| 2026-05-12 | Architecture Draft | **Organize §0 "Execution Standards"**: MVP/P4 gate checklist, MUST index, requirement traceability matrix, contracts and CI gates, release admission; reference **§17 Revision History** for Baseline registration |
