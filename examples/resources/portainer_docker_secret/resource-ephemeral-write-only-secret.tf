resource "portainer_docker_secret" "example_secret_wo" {
  endpoint_id     = 1
  name            = "api-token"
  data_wo         = base64encode("SOME API TOKEN")
  data_wo_version = 1 # increment this to force secret rotation

  labels = { # optional
    "env"     = "prod"
    "purpose" = "api-auth"
  }

  templating = { # optional
    name    = "custom-driver"
    OptionA = "dynamic-secret"
  }
}
