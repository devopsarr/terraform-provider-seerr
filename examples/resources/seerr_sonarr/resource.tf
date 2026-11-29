resource "seerr_sonarr" "example" {
  name                   = "Sonarr"
  hostname               = "sonarr.local"
  port                   = 8989
  api_key                = var.sonarr_api_key
  active_profile_id      = 4
  active_profile_name    = "HD-1080p"
  active_directory       = "/tv"
  active_anime_directory = "/anime"
  enable_season_folders  = true
  is_default             = true
}
