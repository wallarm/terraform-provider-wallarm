## [v2.5.0] - 2026-12-29

### New Features

* **`wallarm_api_abuse_exceptions`** - new resource managing the API Abuse Prevention exception list: IPs, subnets, countries, datacenters and proxy types that API Abuse Prevention does not mark as bots, per application. Same arguments and import formats as `wallarm_graylist`.
* **`data.wallarm_ip_lists`: `list_type` accepts `api_abuse_exceptions`** - reads the API Abuse Prevention exception list.
* **`wallarm_api_abuse_profile`** - new resource managing API Abuse Prevention profiles: per-bot-type sensitivity and reaction for the applications assigned to the profile.

### Bug Fixes

* **`examples/import-ip-lists`:** fix the for-expression syntax that stopped the module from parsing; the module can also import `api_abuse_exceptions`.

### Other Changes

* **build(deps):** bump `wallarm-go` to v0.15.0.

## [v2.4.2] - 2026-12-28

### Bug Fixes

* **`enumerated_parameters`: integer point indexes** - `wallarm_rule_bola`, `wallarm_rule_enum` and `wallarm_rule_brute` read and import exact-mode points such as `["path", "0"]` instead of dropping the block; an index that is not a plain integer, such as `"abc"` or `"01"`, is rejected.

### Other Changes

* **build(deps):** bump `terraform-plugin-sdk/v2` to v2.40.1; building from source requires Go 1.26.

## [v2.4.1] - 2026-12-11

### New Features

* **`wallarm_rule_disable_attack_type`: `attack_type` accepts `vpatch`** - disables detection of a virtual-patch attack type.

## [v2.4.0] - 2026-09-24

### Upgrade Steps

* [ACTION REQUIRED] `data.wallarm_hits`: remove `mode` and `time` from the `data "wallarm_hits"` block and stop reading `hits[*].attack_id`.

### Breaking Changes

* **`data.wallarm_hits`: `mode`, `time` and `hits[*].attack_id` removed** — HCL setting or reading them now fails validation.
* **`data.wallarm_hits` reads the request's attack vectors** — `hits` and `hits_count` hold one element per vector, at most 100 vectors per read. `hits[*].id` is `[<vector_id>]` instead of the hit `id` list. The read no longer checks `action` against the conditions the API reports for the request's first hit, so a condition mismatch no longer fails the read. The data source id is always `hits_<client_id>_<request_id>` (the `_attack` suffix is gone). `action`, `action_hash`, `action_conditions`, `action_dir_name` and the shape of `aggregated` are unchanged for paths whose last segment has at most one dot.
* **`action_path`: a `*` fused into a larger value is rejected at plan time** — e.g. `report.2024.*`; use `*` as a whole segment, name or extension.

### Bug Fixes

* **Action `action_ext` split on the first dot** — `action_path` expansion and `data.wallarm_hits` split the last path segment into `action_name` and `action_ext` on the first dot, as the API does (`archive.tar.gz` is `archive` + `tar.gz`). For such paths `data.wallarm_hits` returns new `action_hash` and `action_dir_name` values; existing `action_path` resources keep their conditions until a scope field changes.

### Documentation

* **hits-to-rules:** the example drops `variable "default_mode"` and the `mode` key from its per-request config samples.
* **`disable_stamp` roles:** the provider and `wallarm_user` docs no longer say `disable_stamp` rules need the Administrator (extended) or Global Administrator (extended) role — a regular Administrator or Global Administrator token reads and creates them.

### Other Changes

* **build(deps):** bump `wallarm-go` to `v0.14.0` — adds `AttackVectorsByRequest`.

## [v2.3.10] - 2026-05-12

### New Features

* **`wallarm_api_discovery_config`** — singleton resource managing the API Discovery configuration (Settings → API Discovery). Editable: enabled flag, protocols (REST/GraphQL/SOAP/GRPC/MCP), content-type filter, endpoint-stability thresholds, parameter-type and PII detection thresholds, disabled-apps list. Read-only attributes mirror the rest of the API response for drift visibility. Bumps `wallarm-go` to v0.13.0 to add `APIDiscovery` interface.

### Bug Fixes

* **`data.wallarm_hits`: emit `instance` condition for default-app (poolID=-1) hits** — fixes 4-vs-5 condition hash mismatch on instance-included API clients.

### Internal

* **Committed reference data** — added 13 reference docs, `spec/point_map.json`, `spec/actions_examples.json`, and `scripts/fetch_point_refs.py` to the repo. Dedupe of `spec/actions_examples.json` (343 raw samples → 82 unique shapes; 18,447 → 4,776 lines). Real domains in `spec/actions_examples.json` scrubbed to `example.com`. Dead `init-plugin` Makefile target and `plugindircheck.sh` removed.
* **Lint modernization** — `interface{}` → `any` across `wallarm/` and `scripts/` (~990 sites); `WriteString(fmt.Sprintf)` → `fmt.Fprintf` (25 sites); 2 tagged-switch conversions. No behavior change.

## [v2.3.9] - 2026-05-04

> Rules polish batch — naming cleanup, schema-shape audit (symmetric remove-restores-default), safety hardening, test gap fills. Bumps `wallarm-go` to v0.12.2.
>
> **Migration note:** the `Optional+Computed` → `Optional+Default(<value>)` flips below cover ~13 fields. Resources whose API value differs from the new schema default will produce a one-time plan diff after upgrade — review `terraform plan` output before applying. Affects `active` (all resources), `additional_parameters`/`plain_parameters` (brute/bola/enum), `introspection`/`debug_enabled`/`max_depth`/`max_value_size_kb`/`max_doc_size_kb`/`max_doc_per_batch`/`max_aliases` (graphql_detection), `mode` (overlimit_res_settings, file_upload_size_limit), `time_unit` (rate_limit).

### Upgrade Steps

* [ACTION REQUIRED] `wallarm_rule_graphql_detection`: rename `max_alias_size_kb` → `max_aliases` in HCL.

### Breaking Changes

* **`wallarm_rule_graphql_detection.max_alias_size_kb` renamed to `max_aliases`** (count, not size; wire JSON tag unchanged).
* **`mitigation` (all rule resources) now `Computed` only** (was `Optional+Computed`); HCL setting it now fails validation.
* **`wallarm_rule_regex.experimental` default behaviour**: HCL omitting the field now creates a regular `regex` rule (was `experimental_regex`).

### Bug Fixes

* **`wallarm_rule_graphql_detection.introspection` / `.debug_enabled` now `Optional+Default(true)`** — symmetric remove-restores-default.
* **`active` (all rule resources) now `Optional+Default(true)`** — same.
* **`enumerated_parameters.additional_parameters` / `.plain_parameters` now `Optional+Default(false)`** (rule_brute/_bola/_enum) — same.
* **`wallarm_rule_graphql_detection` int fields now `Optional+Default(<API default>)`** — `max_depth`, `max_value_size_kb` (range `1..100` validator added), `max_doc_size_kb`, `max_doc_per_batch`.
* **`wallarm_rule_graphql_detection.max_aliases` now `Optional+Default(5)`** (was `Optional+Computed+ForceNew`); mutates in place. Adds `wallarm-go.HintUpdateV3Params.MaxAliases` + `resourcerule.WithMaxAliases`.
* **`wallarm_rule_overlimit_res_settings.mode` now `Optional+Default("monitoring")`.**
* **`wallarm_rule_rate_limit.time_unit` now `Optional+Default("rps")`.**
* **`wallarm_rule_file_upload_size_limit.mode` now `Optional+Default("monitoring")`**; `size` gains `IntAtLeast(1)` validator.
* **`wallarm_rule_regex.experimental` now `Optional+Computed+ForceNew`** (was `Optional+Default(true)+ForceNew`; ForceNew retained); Read derives from `rule_type`. Prevents destroy-on-import for regular `regex` rules.
* **`findActionByConditionsHash` 200-page pagination cap** — bounds previously unbounded loop.
* **`setIfExists` panic-swallow removed** — replaced with explicit cty guards in `rawStateHasKey`.
* **Plan-time enum validators added**: `attack_type` on rule_disable_attack_type/vpatch (17 values each), rule_regex (16); `block_by_session/ip+graylist_by_ip` accept `0` (unset, dropped on wire) OR `600..315569520` — preserves `terraform import` + `-generate-config-out` round-trip on partially-set reactions; `threshold.count`/`.period` `IntAtLeast(1)` — surfaces API constraint at plan time.
* **Generic helper `resourcerule.GetPointerIfConfigured[T any]`** replaces type-specific variants — used by rate_limit `delay`/`burst` where 0 is meaningful.

## [v2.3.8] - 2026-05-01

> Schema actualisation against API ground truth, zero-value pointer fixes, plan-time validator for `enumerated_parameters`, full rule-test harness migration. Bumps `wallarm-go` to v0.12.1.

### Upgrade Steps

* [ACTION REQUIRED] `wallarm_rule_rate_limit`: add `rsp_status = <400..599>` (typical `429`) — now Required.
* [ACTION REQUIRED] `wallarm_rule_file_upload_size_limit`: add `size = N` — now Required.
* [ACTION REQUIRED] `wallarm_rule_brute` / `_bola` / `_enum` in regexp mode: set both `name_regexps` and `value_regexps` (use `[""]` to skip a filter).
* Direct callers of `wallarm-go` `ActionCreate`: `Rate`/`Burst`/`Delay`/`OverlimitTime` are `*int` — wrap zero with `lo.ToPtr(0)`.

### Breaking Changes

* **schema(rule):** dropped `Computed: true` from `set`, `title`, `enumerated_parameters.{name_regexps,value_regexps}`, `reaction.{block_by_session,block_by_ip,graylist_by_ip}` — masked SDKv2 zero-value updates. Imports may produce a one-time clearing diff.
* **schema(rule_rate_limit):** `rsp_status` Optional → **Required**; `burst`/`time_unit` Required → Optional+Computed.
* **schema(rule_overlimit_res_settings):** `mode` Required → Optional+Computed.
* **schema(rule_file_upload_size_limit):** `size` Optional → **Required**; `mode`/`size_unit`/`point` Required → Optional+Computed.

### Bug Fixes

* **resourcerule.Create:** `active` defaulted to `false` for 7 mitigation controls; now `true`. May produce a one-time `false → true` plan diff for legacy rules.
* **rule_rate_limit, rule_overlimit_res_settings:** user-typed `rate=0`/`burst=0`/`delay=0`/`overlimit_time=0` now reach the API (bumps `wallarm-go` to v0.12.1 for `*int+omitempty`).
* **rule_graphql_detection:** `max_depth`, `max_value_size_kb`, `max_doc_size_kb`, `max_doc_per_batch`, `introspection`, `debug_enabled` → Optional+Computed; Update used to zero API-defaulted ints.
* **rule_brute, rule_bola, rule_enum:** new plan-time validator rejects `enumerated_parameters` fields that don't apply to the chosen mode; regexp mode also requires both `name_regexps` and `value_regexps`.
* **enumerated_parameters:** `additional_parameters`/`plain_parameters` are Optional+Computed; previous `Default: false` corrupted regexp-mode imports.
* **mapper_tftoapi:** regexp-mode `name_regexps`/`value_regexps = [""]` now reaches the API (was dropped by `cty.NullVal` normalization).
* **arbitrary_conditions:** mapper now re-chunks the flat-stored `point` per paired/simple element rules instead of wrapping it as a single sub-array — fixes a force-replacement diff every plan.
* **action_helpers:** `existingHintForAction` paginates `ActionList` — previously missed page-2+ collisions on tenants with >500 actions of a given hint type.
* **test/rule_*:** 12 `CheckDestroy` had inverted `if err != nil &&`; replaced with shared `testAccCheckHintDestroyed` helper.

### Documentation

* **rules_import:** new `filter_rules_in_state` variable (default `true`) skips rules whose `rule_id` is already in state, preventing duplicate state entries.
* **examples:** added minimal HCL for `wallarm_rule_graphql_detection`, `_brute`, `_bola`, `_enum`, `_forced_browsing`, `_rate_limit_enum`, `_bola_counter`.

### Other Changes

* 26 rule acceptance test files migrated to v2.3.5 patterns (`ProtoV5ProviderFactories`, `testAccNewAPIClient`); `-race` re-enabled on `make testacc`.
* New unit tests: `existingHintForAction`, `CachedClient.HintCreate`/`HintDelete` cache cycles, `validateEnumeratedParamsBlock`, `ArbitraryConditionsToTF`, `isFieldSetInRawConfig`.
* New acc tests: `enumerated_parameters.mode = "exact"` for bola/brute, `ActionScopeCustomizeDiff` valid/invalid scopes.
* Shared `testAccCheckHintDestroyed` extracted; ~700 LoC removed.

## [v2.3.7] - 2026-04-28

> Rule lifecycle stability: 45 schema fields go mutable so `plan` reports update-in-place instead of destroy+recreate, several long-standing false-diff sources are fixed, and counter / empty-body destroy semantics are clarified.

### Upgrade Steps

* Bump the provider to `v2.3.7`. No HCL migration required.
* [ACTION REQUIRED] Provider developers consuming `wallarm-go` directly: `wallarm.API.HintDelete(...)` now returns `*HintDeleteResp{Status, Body}` (was `error` only). Update call sites. End users writing only HCL are unaffected.

### Bug Fixes

* **fix(rule):** `terraform plan` reports update-in-place (instead of destroy+recreate) for 45 rule fields whose API supports PUT updates. Existing state remains compatible.
* **fix(action_scope):** `iequal` action conditions no longer perpetually drift on mixed-case values; covers both `value` field and value-bearing point keys (`action_name`, `action_ext`, `method`, `instance`, `proto`, `scheme`, `uri`).
* **fix(action_scope):** action conditions no longer perpetually drift on header-name case (API uppercases header names regardless of `type`).
* **fix(rule_overlimit_res_settings):** Create now returns `ImportAsExistsError` when a same-scope rule already exists, matching `wallarm_rule_mode` / `_api_abuse_mode` behaviour.
* **fix(rule_credential_stuffing):** `data.wallarm_rules` no longer double-counts credential_stuffing rules within the same `terraform apply` — completes the v2.3.2 dedup at the missed `HintCache.Insert` site.
* **fix(rule_counters):** `terraform destroy` of `bruteforce_counter` / `dirbust_counter` / `bola_counter` is state-only; counters auto-clean ~30s after their last trigger reference is removed.
* **fix(rule_counters):** `title`, `active`, `set` are now `Computed` so counters don't surface phantom diffs after Create.
* **fix(rule):** Delete emits a `[WARN]` when the API returns an empty body (rule already absent server-side).

### Other Changes

* **build(deps):** bump `wallarm-go` to `v0.12.0` (typed `HintDelete` response, extended `HintUpdateV3Params` with ~30 mutable-field pointers).
* **refactor(rule):** shared `resourcerule.Delete` factory (21 rule resources).
* **refactor(rule):** `resourcerule.Update` accepts variadic `UpdateCustomizer`s; new `With*` helper library wires per-resource Update in one line.
* **test(rule):** in-place Update acceptance tests for every mutable rule resource; ported pinterest-scope (`api_abuse_mode`) and multi-vpatch-per-action smokes to acc; unit tests for Update customizers and `HintCache.LoadAll` / `All`.
* **docs(api_spec):** moved `wallarm_api_spec` and `wallarm_api_spec_policy` to the `Common` subcategory.
* **build(makefile):** dropped `-race` from `make testacc` until remaining rule tests migrate to the v2.3.5 pattern (`ProtoV5ProviderFactories` + `testAccNewAPIClient`); unit tests still run under `-race`.

## [v2.3.6] - 2026-04-24

> Full Terraform support for Wallarm's API Specification Enforcement: expanded `wallarm_api_spec` schema, new `wallarm_api_spec_policy` resource for per-violation block/monitor/ignore controls, and wallarm-go v0.11.0 with the backing endpoints.

### Upgrade Steps

* Bump the provider to `v2.3.6`. No HCL migration is required — existing `wallarm_api_spec` configurations continue to apply unchanged.
* `wallarm_api_spec.domains` and `wallarm_api_spec.instances` changed from Required to Optional. If you relied on Terraform failing fast when these were missing, add `validation` blocks on your input variables instead.
* [ACTION REQUIRED] Provider developers consuming `wallarm-go` directly must update imports: the `Api*` prefix is gone. Rename `ApiSpec` → `APISpec`, `ApiSpecBody` → `APISpecBody`, `ApiDetection` → `APIDetection`, etc. JSON tags are unchanged, so API payloads are wire-compatible. End users writing only HCL are unaffected.

### New Features

* New resource `wallarm_api_spec_policy` — manages the [API Specification Enforcement][api-spec-enf] policy attached to an uploaded spec. Six violation modes (`undefined_endpoint_mode`, `undefined_parameter_mode`, `missing_parameter_mode`, `invalid_parameter_value_mode`, `missing_auth_mode`, `invalid_request_mode`), two threshold modes (`timeout_mode`, `max_request_size_mode`), and a repeatable `condition` block that reuses the rule action-scope schema. Destroy is a soft-delete (PUT `enabled: false`) — the policy record is removed only when the parent spec is deleted.
* `wallarm_api_spec`: extended schema with `auth_headers` (list of `{key, value}` blocks, sensitive values) used when Wallarm fetches the spec URL, plus API-computed attributes — `status`, `spec_version`, `openapi_version`, `endpoints_count`, `shadow_endpoints_count`, `orphan_endpoints_count`, `zombie_endpoints_count`, `format`, `version`, `node_sync_version`, `last_synced_at`, `last_compared_at`, `updated_at`, `created_at`, `file_changed_at`, and a nested `file` block (`name`, `signed_url`, `checksum`, `mime_type`, `version`). `file.signed_url` is Sensitive and regenerates on every Read (short-lived, ~10 min).
* `wallarm_api_spec`: Update is now wired via `APISpecUpdate` (partial PUT), so fields can be mutated in place instead of forcing destroy/recreate.

### Other Changes

* **build(deps):** bump `wallarm-go` to `v0.11.0` — adds `APISpecReadByID`, `APISpecUpdate`, `APISpecPolicyPut` endpoints; extends `APISpecBody` with `AuthHeaders` and the new computed fields; renames `Api*` Go identifiers to `API*` for idiomatic Go initialisms (JSON tags unchanged).
* **refactor(api_spec):** `domains` and `instances` relaxed from Required to Optional. The Wallarm console now hides these legacy fields and Wallarm computes the applicable scope from other signals, so forcing a value in HCL was misleading.
* **feat(api_spec):** `title`, `description`, `file_remote_url`, `regular_file_update`, `api_detection`, `domains`, `instances` are now mutable (no more `ForceNew`). Edits apply as an in-place PUT via `APISpecUpdate` instead of destroy/recreate. `client_id` remains `ForceNew`.
* **test(api_spec):** acceptance-test suite migrated to v2.3.5 patterns (`ProtoV5ProviderFactories`, `testAccNewAPIClient`, unique per-test `title`). Added Update-in-place, Import-round-trip, and `auth_headers` lifecycle coverage. New `resource_api_spec_policy_test.go` covers Create, Update-mode-flip, scoped `condition` blocks, soft-delete, and import.
* **docs(api_spec):** resource doc rewritten against the v2.3.6 schema — full attribute list including the nested `file` block with `signed_url` caveat; example updated.
* **docs(api_spec_policy):** new resource doc with Example Usage, Argument Reference split into Scope / Violation Modes / Threshold Limits, Import (3-part ID `{client_id}/{api_spec_id}/policy`), and a Limitations section documenting soft-delete behaviour and the one-policy-per-spec constraint.
* **docs(examples):** new `examples/wallarm_api_spec_policy.tf` with three scenarios (observation-mode rollout, block on undefined endpoints with host scope, paused policy preserving settings).
* **docs(readme):** added `wallarm_api_spec_policy` to the Infrastructure & Tooling table; resource count bumped 11 → 12.
* **chore(schema):** added `Description` strings to 15+ previously-undocumented `wallarm_api_spec` fields so `terraform providers schema` and registry docs surface helpful text.

[api-spec-enf]: https://docs.wallarm.com/api-specification-enforcement/overview/

# v2.3.5 (Apr 22, 2026)

## FEATURES:

* New resource `wallarm_rule_api_abuse_mode` — toggles [API Abuse Prevention](https://docs.wallarm.com/api-abuse-prevention/overview/) for requests matching an action scope. Primary use case: allowlist trusted crawlers (Pinterest, Google, monitoring agents) with `mode = "disabled"`. `mode` is `ForceNew` — changing it destroys and recreates the rule.

## IMPROVEMENTS:

* Extracted shared `existingHintForAction` helper for duplicate-rule detection on Create. Used by `wallarm_rule_mode` and `wallarm_rule_api_abuse_mode`; replaces the per-resource `existsAction` + `existsHint` pair.
* Replaced hand-rolled action-conditions comparison (`equalWithoutOrder`, `compareActionDetails`, `actionPointsEqual`, `convertToStringSlice`) with a single `resourcerule.ConditionsHash` compare. Matches the Wallarm API's own canonical action identity and removes ~85 lines of per-field equality logic.
* Added `testAccNewAPIClient()` test helper for CheckDestroy in tests that use `ProtoV5ProviderFactories`. Constructs an API client from `WALLARM_API_TOKEN` / `WALLARM_API_HOST` without going through the shared `testAccProvider`, avoiding a `Configure` race under `-race`.

## BUG FIXES:

* `CachedClient.HintDelete` now invalidates the hint cache on success. Previously the cache could return stale entries for just-deleted rules, surfacing in acceptance tests as "dangling resource" errors in CheckDestroy after a Create path that populated the cache.

## DOCUMENTATION:

* New `docs/resources/rule_api_abuse_mode.md` with Pinterest allowlist example, Argument/Attributes reference, and 3-part (`{client_id}/{action_id}/{rule_id}`) Import section.
* New `examples/wallarm_rule_api_abuse_mode.tf` with three scope patterns (enable per instance, enable per host, Pinterest allowlist).
* README Rules table: added `wallarm_rule_api_abuse_mode` entry; Rules count bumped 20 → 21.

# v2.3.4 (Apr 20, 2026)

## IMPROVEMENTS:

* Bumped `wallarm-go` dependency to v0.10.0 — adds Attack, Activity Log, and Security Issues API methods; nil-input guards on request helpers; IP-list search query encoding fix; cursor pagination for `AttackRead`; hit block-status filter.
* Extracted shared `ResourceRuleWallarmImport` / `ResourceRuleWallarmUpdate` helpers in `wallarm/common/resourcerule/` — 42 rule resources migrated, ~850 net LOC of duplicated boilerplate removed.
* Shortened `resourcerule` public API: `ResourceRuleWallarm{Read,Create,Update,Import}` → `{Read,Create,Update,Import}`. Callers use `resourcerule.Read(...)` etc.
* Added unit tests for `validateActionSet` (6 cases), `EnumeratedParametersToTF/ToAPI`, `ArbitraryConditionsToTF/ToAPI`, `mapEnumeratedParameter{Regexp,Exact}ToAPI`, plus 5 cases for the new `importIntegration` helper. `resourcerule` coverage 55.7% → 69.3%.
* Extracted `modeExact` / `modeRegexp` constants in `resourcerule/const.go`, replacing repeated string literals.

## BUG FIXES:

* `terraform import` now works correctly for `wallarm_api_spec` and `wallarm_user`. Previously these used `schema.ImportStatePassthroughContext` which did not populate the fields `Read` requires, so import commands failed with zero-ID API calls. Real `StateContextFunc` parsers have been added.
* `data.wallarm_security_issues` no longer panics when an issue has no vpatch mitigation. `SecurityIssueMitigations.Vpatch` (now a pointer in `wallarm-go` v0.10.0) is nil-checked before dereference.
* `wallarm_api_spec` import ID format changed to `{client_id}/{api_spec_id}` (was single integer `{api_spec_id}`) to align with the `{client_id}/{resource_id}` convention used by other resources. Existing state with bare-integer IDs remains functional — `Read` does not parse `d.Id()`, so no destroy/recreate occurs on upgrade.

## BREAKING CHANGES:

* Removed the `ignore_existing` provider argument and the `WALLARM_IGNORE_EXISTING_RESOURCES` environment variable. The field was defined in the schema but never read by any code, so existing configurations that set it had no effect. Remove the assignment from your `provider "wallarm" {}` block after upgrading.

## DOCUMENTATION:

* Added `## Import` sections to 4 resource docs (`api_spec`, `node`, `tenant`, `user`) with concrete ID-format examples.
* Renamed `docs/resources/integration_ms_teams.md` → `integration_teams.md` to match the resource name `wallarm_integration_teams`.

# v2.3.3 (Apr 19, 2026)

## IMPROVEMENTS:

* Bumped `wallarm-go` dependency to v0.9.1 — adds unit test coverage (79.5%), removes unused `vuln_prefix` and `get_vulns` endpoints
* Restructured `wallarm/common/` — collapsed `mapper/` packages into `resourcerule/`, deleted `common` package, all constants and helpers consolidated
* Split monolithic `resource_rule.go` (647 lines) into focused files: `rule_crud.go`, `action_hash.go`, `action_expand.go`
* Dissolved `utils.go` — moved functions to domain files (`integration_helpers.go`, `action_helpers.go`, `resource_user.go`, etc.)
* Renamed files for clarity: `default.go` → `schema_common.go`, `utils.go` → `provider_helpers.go`, `resource_hcl_generator.go` → `hcl_generator.go`
* Added `make dev` / `make dev-clean` targets for local provider development without version hardcoding
* CI: dedicated test tenant per acceptance test run — eliminates orphaned resources from failed pipelines
* Removed `vuln_prefix` from tenant creation (field removed from Wallarm API)
* Unit test coverage: `resourcerule` raised to 55.7%, added ~50 unit tests across `resourcerule` and `provider` packages

## BUG FIXES:

* Removed `generateVulnPrefix` — sending `vuln_prefix` to the API now causes errors
* Fixed counter resources (`bola_counter`, `bruteforce_counter`, `dirbust_counter`) failing with 403 on import — removed Update (counters are immutable), made `comment` and `variativity_disabled` computed-only

## DOCUMENTATION:

* `docs/index.md` — documented `hint_prefetch` and `require_explicit_client_id` provider arguments; corrected `max_backoff` default from 30 to 5
* `README.md` — Terraform required version raised to >= 1.5

# v2.3.2 (Apr 10, 2026)

## IMPROVEMENTS:

* Instance action conditions now preserve `type="equal"` in state instead of clearing to empty string, enabling future `type="regex"` support
* Added `admin_ext` role to `wallarm_user` resource for Administrator (extended) support

## BUG FIXES:

* Fixed credential stuffing rules appearing twice in `data.wallarm_rules` when API token has elevated permissions
* Fixed instance condition `type` field lost after resource Read, causing perpetual drift when explicitly set
* Fixed wrong field name `resource_type` → `terraform_resource` in 5 resource docs and `rules_import` guide
* Fixed incorrect `rule_type` examples in `rule_bola`, `rule_brute`, `rule_forced_browsing`, `rule_graphql_detection`, `rule_rate_limit_enum` docs

## DOCUMENTATION:

* Rewrote `rules_import` guide with complete configuration, all workflows (native import, generator fallback), sync status, and filtering
* Added `terraform {}` block with `required_version >= 1.5` to provider example
* Added Administrator (extended) role documentation to provider and user resource docs
* Fixed `action` guide: `type` field documented as optional (was incorrectly marked required), added missing common fields (`title`, `active`, `set`)
* Fixed `mitigation_controls` guide: corrected file upload parameters (`size` not `max_size`, removed non-existent `file_types`), clarified `safe_blocking` is `rule_mode` only

# v2.3.1 (Apr 7, 2026)

## IMPROVEMENTS:

* Stamps grouped per attack type for traceability — each group now has `attack_type` always set
* New `disable_attack_type` bool field in aggregated groups — controls whether `disable_attack_type` rule is created, decoupled from `attack_type` key
* `rule_types` filter correctly controls both stamp and attack_type rule creation

## BUG FIXES:

* Fixed `rule_types = ["disable_stamp"]` still creating `disable_attack_type` rules
* Fixed nil stamps for stampless types (`xxe`, `invalid_xml`) causing HCL null errors
* Fixed stamp group key truncation dropping attack_type suffix

# v2.3.0 (Apr 6, 2026)

## FEATURES:

* **`data.wallarm_hits`: `rule_types` filter** — controls which rule types to generate (`disable_stamp`, `disable_attack_type`, or both). Validated at plan time.
* **`data.wallarm_hits`: `include_instance` parameter** — controls whether instance (pool ID) is included in action conditions
* **`data.wallarm_hits`: `aggregated` output** — compact JSON representation for efficient caching in `terraform_data`
* **`wallarm_rule_generator`: `source = "rules"` mode** — generates HCL from pre-built rules via `rules_json` input, with per-rule action conditions (different action scopes generate correct HCL)
* **`wallarm_hits_index`: `ready` flag** — enables single-apply workflow (no double-apply on first run)
* **`wallarm_hits_index`: `cached_request_ids` as TypeSet** — replaces comma-separated string
* **Hits-to-rules deduplication** — multiple request_ids with identical actions are deduplicated in HCL locals
* **16-char hash prefixes** — action_hash and point_hash in `for_each` keys use 16 hex chars (was 8) for collision safety

## BREAKING CHANGES:

* **`data.wallarm_hits`: `attack_types` now filters in all modes** — previously only filtered API fetch in attack mode. Now also filters which hits produce rules in request mode.
* **`data.wallarm_hits`: `rules` output removed** — use `aggregated` output with `terraform_data` caching instead. Also removed: `rules_count`, `rules_stamp_count`, `rules_attack_type_count`. See the [Hits to Rules Guide](docs/guides/hits_to_rules.md).
* **`wallarm_hits_index`: `cached_request_ids` type changed** — from comma-separated `string` to `TypeSet`. HCL using `split(",", ...)` must be updated to use the set directly.
* **`wallarm_rule_generator`: `source = "hits"` removed** — use `source = "rules"` (now default) with `rules_json` input. The `requests_json` field is removed.

## IMPROVEMENTS:

* Stamps grouped per attack type in aggregated output for traceability
* Error propagation in `buildAggregatedJSON` (returns error instead of logging)
* `PointValuePoints` exported from `resourcerule` package for shared use
* `containsInt`/`containsStr` moved to `utils.go`
* Removed dead code: `generateFromHits`, `groupHitsByPoint`, `parseActionConditionsJSON`, `hitJSON`, `requestEntry`
* New unit tests for `common.ConvertToStringSlice`, `apitotf`, `tftoapi` mappers
* New integration tests for `generateFromRulesJSON` with multiple action scopes

## DOCUMENTATION:

* New: `docs/data-sources/actions.md`
* Updated: `docs/resources/rule_parser_state.md` — added `jwt` and `gql` parsers
* Updated: `docs/guides/hits_to_rules.md` — single-apply flow, resource naming, deduplication, stampless types
* Updated: `docs/resources/hits_index.md` — `ready` flag, TypeSet `cached_request_ids`
* Updated: `docs/resources/rule_generator.md` — `source = "rules"` default, removed `source = "hits"`

# v2.2.1 (Apr 2, 2026)

## DOCUMENTATION:

* Reorganized registry sidebar: resources and data sources grouped into Common, Integrations, IP Lists, and Rules subcategories
* Fixed guide page titles for registry display (`action` → "Wallarm Rule Action", `point` → "Wallarm Rule Point")
* Removed redundant "Guide" subcategory from guides

# v2.2.0 (Apr 1, 2026)

## FEATURES:

* **New resource: `wallarm_rule_generator`** — generates Terraform rule files from `wallarm_hits` data source output or existing API rules (`source = "hits"` / `source = "api"`)
* **New resource: `wallarm_action`** — read-only resource for manual action scope tracking
* **New resource: `wallarm_hits_index`** — persistent index for tracking fetched request IDs, enables hits-to-rules caching workflow
* **New data source: `wallarm_actions`** — discovers all non-empty action scopes with pagination
* **New example: `hits-to-rules`** — creates false positive suppression rules from hit data with persistent state caching
* **New example: `import-ip-lists`** — imports all existing IP list entries into Terraform state
* **IP list import by application scope** — new import ID format `{clientID}/subnet/{expiredAt}/apps/{appIDs}` groups subnets by both expiration and application IDs
* **Credential stuffing cache** — shared cache at `ProviderMeta` level, eliminates redundant API calls
* **Gzip compression** — all API requests use `Accept-Encoding: gzip` (~19x payload reduction)

## IMPROVEMENTS:

* IP list cache at `ProviderMeta` level with per-rule-type fetching and Create serialization
* Centralized API limits in `constants.go`
* Action scope validation in `CustomizeDiff`
* `variativity_disabled` changed to `Optional+Default:true` for consistent import behavior
* `[multiple]` path handling — hits spanning multiple paths produce HOST-header-only scope
* Action conditions mismatch error prints both condition sets inline
* Lint fixes: extracted string constants, pre-allocated slices, checked `d.Set()` returns

## SECURITY:

* Added `Sensitive: true` to node `token` field in resource and data source
* Added `Sensitive: true` to webhook integration `headers` field
* Safe type assertions in `tftoapi` mapper — returns errors instead of panicking on corrupted state

## BUG FIXES:

* Fixed IP list import merging entries with different application scopes into one resource
* Fixed IP list import chunk index: chunk 0 now correctly includes `/0` suffix when chunking is needed
* Fixed `context.TODO()` in 52 CRUD functions — now passes actual `ctx`
* Fixed unchecked `d.Set()` on aggregate types
* Fixed hint cache pagination slice reuse bug
* Fixed `HitFilter.AttackID` type from `[]string` to `[][]string`

## DOCUMENTATION:

* New guide: `docs/guides/hits_to_rules.md`
* New docs: `hits_index`, `rule_generator` resources
* Added ephemeral hits warning to `data.wallarm_hits` doc
* Added common fields section to action guide
* Fixed `integration_ms_teams.md` resource name, `rule_file_upload.md` name and field optionality
* Rewrote `global_mode.md` and `rules_settings.md` with complete field references

# v2.1.0 (Mar 17, 2026)

## NOTES:

* Completed migration to Terraform Plugin SDKv2
* Added IP Lists Auto Import
* Improved logging system
* Implemented APIError type
* Added errors handling for 5xx and some 4xx responses
* Added 'attack' mode to fetch hits by data source
* Fixed bugs
* Updated tests
* Updated documentation
* Added a module for interaction with Wallarm API: `./examples/terraform-wallarm-api`

# v2.0.0 (Mar 12, 2026)

## NOTES:

* Updated Terraform Plugin SDK to v2
* Updated IP List to support all current API source types
* Updated existing integrations
* Removed Scanner
* Added data_source_rules for bulk rules imports
* Added data_source_applications for bulk applications imports
* Added retries for rules CREATE/UPDATE/DELETE methods to handle snapshot 423 error
* Fixed tests
* Fixed bugs

# v1.9.0 (Mar 6, 2026)

## NOTES:

* Added new data source `data_source_wallarm_hits.go`
* Added middleware between API and terraform provider `hint_cache.go`
* Bug fixes

# v1.8.6 (Feb 12, 2026)

## NOTES:

* Added new resource `wallarm_rule_disable_stamp`

# v1.8.5 (Feb 06, 2026)

## NOTES:

* Add updating comment and variativity_disabled
* Patch wrapPointElements -> support gql params

# v1.8.4 (Jan 28, 2026)

## NOTES:

* Resource rule cred stuff is removed

# v1.8.3 (Jan 28, 2026)

## NOTES:

* Resource rules import refactored
* Go mod updated 1.23 -> 1.24

# v1.8.2 (Jul 24, 2025)

## NOTES:

* Added new rules
* Code refactored

# v1.8.1 (Jul 24, 2025)

## NOTES:

* Added fields 'set', 'active', 'title', 'mitigation' for all resource_rules
* Code refactored

# v1.8.0 (April 17, 2025)

## NOTES:

* Code refactored
* Go mod updated 1.15 -> 1.23

# v1.7.0 (April 15, 2025)

## NOTES:

* Updated event_type: 'vuln' -> 'vuln_high' in docs/resources
* Removed unused resources 'attack_rechecker', 'attack_rechecker_rewrite'
* Extended validation for resourceWallarmTrigger, added check 'forced_browsing_started'
* Fixed lock_time for triggers, now it fills only for action_id 'block_ips' or 'add_to_graylist'

# v1.6.0 (December 6, 2024)

## NOTES:

* Added import support
* Added OverlimitResSettingsRule resource
* Changed rule vpatch resource according to api
* Changed rule set response header resource according to api
* Fixed some api methods

# v1.5.0 (September 1, 2024)

## NOTES:

* Added integration with DataDog
* Added integration with Telegram
* Added integration with MS Teams
* Added API Spec resource for managing API specifications
* Added Rate Limit rule
* Added support for all triggers that we have in the UI

# v1.1.0 (May 24, 2023)

## BUG FIXES:

* Fixed intergation api methods
* Fixed rule api methods
* Fixed trigger api methods

## NOTES:

* Added support for the following new resources: `wallarm_allowlist`, `wallarm_graylist`
* Added support of the query field in rules
* Change api authentication method using X-WallarmAPI-Token

# v1.0.0 (November 3, 2022)

## BUG FIXES:

* Fixed the following resources that were broken by changes in the API: `wallarm_blacklist`, `wallarm_rule_bruteforce_counter`, `wallarm_rule_dirbust_counter`, `wallarm_global_mode`
* Fixed various other bugs

## NOTES:

* Added support for the following new resources: `wallarm_rule_binary_data`, `wallarm_rule_disable_attack_type`, `wallarm_rule_parser_state`, `wallarm_rule_uploads`, `wallarm_rule_variative_keys`, `wallarm_rule_variative_values`
* Renamed the resource `wallarm_blacklist` to `wallarm_denylist`
* Updated the docs

# v0.0.10 (September 10, 2021)

## BUG FIXES:

* Fixed Opsgenie integration resource

## NOTES:

* Minor changes in the dependencies
* Fixed broken links and typos in the docs

# v0.0.9 (January 8, 2021)

## NOTES:

* Fix bug with the incorrect state
* Now `PASSPHRASE` for Release workflow is taken from `secrets.PASSPHRASE` as per best practices
* Added support of `go 1.15` in tests
* Two newly created resources: `wallarm_rule_bruteforce_counter` and `wallarm_rule_dirbust_counter`. The source code and documentation have been included altogether.
* `Trigger` arbitrary time value replaced by enum type
* New `wallarm-go` library structure approach

# v0.0.8 (December 16, 2020)

## NOTES:

* Minor changes in markdown

# v0.0.7 (October 23, 2020)

## NOTES:

* Documentation layout have been modified

# v0.0.3 (October 10, 2020)

## NOTES:

* Automatic GO release have been added

# v0.0.2 (September 16, 2020)

## FEATURES:

**New Resource:** `wallarm_blacklist` - is used to manage the blacklist

## ENHANCEMENTS:

**Resource:** `wallarm_rule_*` - bumped a client library version to comply with the new struct for `[][]interface{}`

## BUG FIXES:

**Resource:** - fixed 400 HTTP response code when there is an incorrect JSON body for requests on the update call

# v0.0.1 (September 10, 2020)

## NOTES:

* The first public release
