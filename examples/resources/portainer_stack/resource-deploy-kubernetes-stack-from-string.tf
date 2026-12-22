resource "portainer_stack" "k8s_string" {
  name               = "k8s-inline"
  deployment_type    = "kubernetes"
  method             = "string"
  endpoint_id        = 2
  namespace          = "default"
  stack_file_content = <<-EOT
    apiVersion: v1
    kind: Pod
    metadata:
      name: nginx
    spec:
      containers:
      - name: nginx
        image: nginx
  EOT
}
