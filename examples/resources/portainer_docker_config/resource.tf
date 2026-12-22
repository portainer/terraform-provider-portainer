resource "portainer_docker_config" "example_config" {
  endpoint_id = 1
  name        = "server.conf"
  data        = base64encode("THIS IS NOT A REAL CERTIFICATE\n")

  labels = {
    property1 = "string"
    property2 = "string"
    foo       = "bar"
  }

  templating = {
    name    = "some-driver"
    OptionA = "value for driver-specific option A"
    OptionB = "value for driver-specific option B"
  }
}
