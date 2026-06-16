terraform {
  required_providers {
    seerr = {
      source = "devopsarr/seerr"
    }
  }
}

provider "seerr" {
  url     = "http://localhost:5055"
  api_key = "your-api-key"
}
