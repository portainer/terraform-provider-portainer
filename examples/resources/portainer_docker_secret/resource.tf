resource "portainer_docker_secret" "example_secret" {
  endpoint_id = 1
  name        = "app-key.crt"
  data        = base64encode("THIS IS NOT A REAL CERTIFICATE\n")

  labels = { # optional
    "com.example.some-label" = "some-value"
  }

  driver = { # optional
    name    = "secret-driver"
    option1 = "value1"
    option2 = "value2"
  }

  templating = { # optional
    name    = "some-driver"
    OptionA = "value for driver-specific option A"
  }
}
