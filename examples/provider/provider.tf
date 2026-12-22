provider "portainer" {
  endpoint = "..."

  # Option 1: API key authentication
  api_key = "..."

  # Option 2: Username/password authentication (generates JWT token internally)
  # api_user     = "..."
  # api_password = "..."

  skip_ssl_verify = true # optional (default value is `false`)

  # Optional: add custom headers to ALL requests (e.g. Cloudflare Access / auth proxy)
  # custom_headers = {
  #   "CF-Access-Client-Id"     = "..."
  #   "CF-Access-Client-Secret" = "..."
  # }

  # Optional: retries for transient failures and a per-request time limit
  # max_retries     = 3    # default
  # request_timeout = "5m" # default: no limit
}
