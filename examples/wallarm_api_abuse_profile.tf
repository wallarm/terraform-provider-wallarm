resource "wallarm_application" "api_abuse_shop" {
  name   = "Shop"
  app_id = 44
}

# API Abuse Prevention profile for the default application and the shop.
# An application belongs to at most one profile.
resource "wallarm_api_abuse_profile" "shop" {
  name                     = "Shop bots"
  description              = "Bot protection for the shop"
  applications             = [-1, wallarm_application.api_abuse_shop.app_id]
  ignore_bad_ua_categories = ["crawler"]

  account_takeover {
    sensitivity     = "paranoid"
    response_action = "black"
    block_time      = 120
  }

  scraping {
    sensitivity     = "normal"
    response_action = "gray"
  }

  # Detects security crawlers without blocking them.
  security_crawlers {
    sensitivity     = "safe"
    response_action = "monitoring"
  }
}
