resource "seerr_radarr" "example" {
  name                 = "Radarr"
  hostname             = "radarr.local"
  port                 = 7878
  api_key              = var.radarr_api_key
  active_profile_id    = 4
  active_profile_name  = "HD-1080p"
  active_directory     = "/movies"
  minimum_availability = "released"
  is_default           = true
  tags                 = [1]
}
