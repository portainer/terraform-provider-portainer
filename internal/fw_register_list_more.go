package internal

// List resources (`terraform query`, Terraform 1.14+) of the remaining
// collection resources; see fw_list_resources_more.go.
func init() {
	frameworkListResources = append(frameworkListResources,
		newAddonListResource,
		newAlertingRuleListResource,
		newCloudCredentialsListResource,
		newD2KEnvironmentListResource,
		newEdgeUpdateSchedulesListResource,
		newHelmUserRepositoryListResource,
		newKubeSoloOfflineBundleListResource,
		newPolicyListResource,
		newSharedGitCredentialListResource,
		newTeamMembershipListResource,
		newEndpointGroupAccessListResource,
		newRegistryAccessListResource,
	)
}
