# API Abuse Prevention

Reference for the API Abuse Prevention API: analysis profiles, and the
exception list that exempts sources from bot checks. Turning bot checks off
for a request scope is a rule, `wallarm_rule_api_abuse_mode`
(`rules-core.md`); the other IP lists are in `ip-lists.md`.

## 1. Overview

A profile sets, per bot type, how sensitive the detection is and what
happens to a detected bot, for the applications assigned to it. An
application belongs to at most one profile. The exception list holds IPs,
subnets, locations and source types that the bot checks skip, per
application.

## 2. Profile routes

All under `/v2/antibot/api/{client_id}`; a write's body is wrapped in
`profile`.

| Call | Route | Response |
|---|---|---|
| List | `GET /profiles` | `200`, every profile, no paging |
| Read | `GET /profile/{id}` | `200` and the profile; `200` and `{}` for a missing or deleted ID |
| Create | `POST /profile` | `201` and the full profile, `id` included |
| Replace | `PUT /profile/{id}` | `200` and a `null` body, for a deleted ID too |
| Update | `PATCH /profile/{id}` | `200` and a `null` body, for a deleted ID too |
| Delete | `DELETE /profile/{id}` | `200`, again on a second delete; the profile is removed, not archived |

`GET /v1/antibot/api/{client_id}/protected-applications` lists the IDs of
the applications a profile covers.

## 3. Profile fields

| Field | Type | Rules |
|---|---|---|
| `name` | string | required; up to 128 characters, empty accepted |
| `description` | string | required; up to 255 characters |
| `applications` | list of integers | required; 1 to 300 IDs, `-1` (the default application) or greater, not `0`; there is no value for "all applications" |
| `types` | list of objects | required; at least one, see below |
| `ignore_bad_ua_categories` | list of strings | `scanner`, `script`, `crawler`, `fake_good_bot`; default empty |
| `enabled` | boolean | default `true` |
| `grouping_enabled` | boolean | default `false` |
| `id`, `client_id`, `client_uuid`, `is_subscription_active`, `traffic_processing_status` | | read-only |

Each `types` entry:

| Field | Values | Default |
|---|---|---|
| `bot_type` | `api_abuse`, `account_takeover`, `security_crawlers`, `scraping`, `resource_consumption` | required |
| `sensitivity` | `paranoid`, `normal`, `safe` | required |
| `response_action` | `black`, `gray`, `monitoring`, `session`, `ip_session` | `black` |
| `block_time` | minutes, 1 to 2147483647 | 60 |

Enum values match case-insensitively and are stored lowercase.

## 4. Profile behaviour

- **Writes.** A `POST` and a `PUT` take the whole profile; a `PUT` ignores
  unknown fields. A `PATCH` merges the fields it sends into the stored
  profile, each replaced whole, `types` and `applications` included, and
  validates the result.
- **Normalisation.** `types` comes back sorted by `bot_type`, a repeated
  `bot_type` reduced to its first entry. `applications` and
  `ignore_bad_ua_categories` come back deduplicated and sorted.
- **One profile per application.** A create or an update that assigns an
  application already in another profile fails with `409` and changes
  nothing, even with both profiles disabled. The error names each
  conflicting profile in `details.conflicts[]` as `{profile_id,
  applications}`; when there is another conflict, it lists the updated
  profile's own applications too. An update that resends the profile's own
  applications succeeds, so an application moves between profiles by
  leaving the first before it joins the second.

## 5. `wallarm_api_abuse_profile`

`wallarm/provider/resource_api_abuse_profile.go`; client methods
`APIAbuseProfileCreate`, `APIAbuseProfileRead`, `APIAbuseProfileUpdate` and
`APIAbuseProfileDelete` in wallarm-go.

- **ID** `{client_id}/{profile_id}`, also the import ID. `client_id` is the
  only `ForceNew` field; every other change is an in-place `PUT`.
- **Bot types** are one `MaxItems: 1` block per `bot_type`, at least one
  required (`AtLeastOneOf`), so the API's sorting of `types` never shows as a
  diff. `applications` and `ignore_bad_ua_categories` are sets for the same
  reason.
- **Create** flattens the `POST` response; **update** sends a `PUT`, whose
  body is `null`, then reads the profile back. A read that returns `{}`
  drops the resource from state, and an update that finds it gone fails.
- **409 retry.** A create or update that gets a `409` retries for up to
  `APIAbuseConflictRetryTimeout` (constants.go): Terraform updates two
  profiles in parallel, so the profile receiving an application can run
  before the one releasing it. A swap between two profiles deadlocks and
  needs two applies.

## 6. Exception list

The exception list is a fourth IP list, `list` `api_abuse_exceptions`, next
to `allow`, `gray` and `block`. It uses the same routes, rule types,
validations and create behaviour as the other lists (`ip-lists.md`).

`wallarm_api_abuse_exceptions` (`resource_api_abuse_exceptions.go`) is
`resourceWallarmIPList(wallarm.APIAbuseExceptionsType)`: the schema, the
config-driven Read, the incremental update, the import ID formats and the
`IPListCache` lock are those of `wallarm_allowlist`, `wallarm_denylist` and
`wallarm_graylist`. Its resource ID carries `api_abuse_exceptions` where theirs
carry `allow`, `deny` or `gray`. The `wallarm_ip_lists` data source reads it
with `list_type = "api_abuse_exceptions"`.
