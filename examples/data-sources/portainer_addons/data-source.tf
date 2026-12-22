data "portainer_addons" "all" {}

output "upgradable" {
  value = [for a in data.portainer_addons.all.addons : a.id if a.upgrade_available]
}
