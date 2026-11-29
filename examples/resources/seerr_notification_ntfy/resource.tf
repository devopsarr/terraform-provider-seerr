resource "seerr_notification_ntfy" "example" {
  url                = "https://ntfy.sh"
  topic              = "seerr"
  notification_types = 4094
}
