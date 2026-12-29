---
layout: "wallarm"
page_title: "Wallarm: wallarm_api_abuse_profile"
subcategory: "Common"
description: |-
  Provides the resource to manage API Abuse Prevention profiles.
---

# wallarm_api_abuse_profile

Provides the resource to manage API Abuse Prevention [profiles][2]. A profile sets, per bot type, how sensitive the detection is and how Wallarm reacts to a detected bot, for the applications assigned to it.

## Example Usage

```hcl
resource "wallarm_application" "shop" {
  name   = "Shop"
  app_id = 42
}

resource "wallarm_api_abuse_profile" "shop" {
  name                     = "Shop bots"
  description              = "Bot protection for the shop"
  applications             = [wallarm_application.shop.app_id]
  ignore_bad_ua_categories = ["crawler"]

  account_takeover {
    sensitivity     = "paranoid"
    response_action = "black"
    block_time      = 120
  }

  scraping {
    sensitivity     = "normal"
    response_action = "monitoring"
  }
}
```

## Argument Reference

* `name` - (**required**) name of the profile, 1 to 128 characters.
* `applications` - (**required**) IDs of the applications the profile covers, 1 to 300. `-1` is the default application. An application belongs to at most one profile.
* `description` - (optional) description of the profile, up to 255 characters. Default: `""`.
* `ignore_bad_ua_categories` - (optional) categories of bad User-Agent that the analysis does not count against a source. Possible values: `scanner`, `script`, `crawler`, `fake_good_bot`.
* `enabled` - (optional) whether the profile is enabled. Default: `true`.
* `grouping_enabled` - (optional) the Console's "Analyze behavior by" setting. `false` - Applications: requests to all domains of an application are analyzed together. `true` - Domains: requests to each domain are analyzed separately. Default: `false`.
* `client_id` - (optional) ID of the client (tenant). The value is required for [multi-tenant scenarios][1]. Changing it creates a new profile.

At least one bot type block is required. A bot type without a block is not detected. Each block appears at most once:

* `account_takeover`
* `api_abuse`
* `resource_consumption`
* `scraping`
* `security_crawlers`

Each bot type block takes:

* `sensitivity` - (**required**) detection sensitivity. Possible values, with their Console names:
  * `paranoid` - Paranoid: fewer bots get through, some legitimate requests may be blocked.
  * `normal` - Normal (recommended): stops most bots with few false positives.
  * `safe` - Safe mode: no legitimate requests are blocked, more bots get through.
* `response_action` - (optional) reaction to a detected bot. Default: `black`. Possible values, with their Console names:
  * `monitoring` - Register attack: the bot's requests are recorded as attacks, not blocked.
  * `black` - Denylist IP: the bot's IP is denylisted for `block_time`.
  * `gray` - Graylist IP: the bot's IP is graylisted for `block_time`.
  * `session` - Denylist session: the bot's session is denylisted for `block_time`.
  * `ip_session` - Denylist session and IP: both are denylisted for `block_time`.
* `block_time` - (optional) minutes the source stays blocked, 1 to 2147483647. Default: `60`.

## Attributes Reference

* `profile_id` - ID of the profile.

## Moving an application between profiles

When one apply moves an application from one profile to another, the profile receiving it retries for up to a minute until the other profile releases it. Swapping applications between two profiles in one apply cannot succeed, because each profile waits for the other: do it in two applies, first removing the applications from both profiles, then adding them.

## Import

```
$ terraform import wallarm_api_abuse_profile.shop 8649/56740
```

* `8649` - Client ID.
* `56740` - Profile ID.

[1]: https://docs.wallarm.com/installation/multi-tenant/overview/
[2]: https://docs.wallarm.com/api-abuse-prevention/setup/
