provider "portainer" {
  endpoint        = "https://portainer.example.com"
  max_retries     = 5
  request_timeout = "5m"
}
