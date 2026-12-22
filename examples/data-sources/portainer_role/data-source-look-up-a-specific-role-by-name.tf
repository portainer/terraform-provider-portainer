data "portainer_role" "helpdesk" {
  name = "HelpDesk"
}

output "helpdesk_role_id" {
  value = data.portainer_role.helpdesk.roles[0].id
}
