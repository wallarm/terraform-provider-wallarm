# Partner IPs that API Abuse Prevention never marks as bots in the shop.
resource "wallarm_api_abuse_exceptions" "partners" {
  ip_range    = ["203.0.113.10", "198.51.100.0/24"]
  application = [wallarm_application.api_abuse_shop.app_id]
  reason      = "Partner integrations"
  time_format = "Forever"
}

# Own services in AWS, for one week.
resource "wallarm_api_abuse_exceptions" "aws" {
  datacenter  = ["aws"]
  application = [-1] # Default Application
  reason      = "Own services in AWS"
  time_format = "Weeks"
  time        = 1
}
