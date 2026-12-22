data "portainer_stack_conversion" "web" {
  stack_id      = portainer_stack.web.id
  target_format = "kubernetes"
  namespace     = "apps"
}

resource "local_file" "manifests" {
  for_each = data.portainer_stack_conversion.web.files

  filename = "${path.module}/converted/${each.key}"
  content  = each.value
}
