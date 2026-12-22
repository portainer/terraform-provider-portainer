resource "portainer_settings" "this" {
  oidc_provider {
    public_url                      = "https://portainer.example.com"
    access_token_lifetime           = "15m"
    refresh_token_idle_lifetime     = "24h"
    refresh_token_absolute_lifetime = "168h"
  }
}
