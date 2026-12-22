package internal

// List resources (`terraform query`, Terraform 1.14+) of the Kubernetes
// resources that are not defined by a manifest; see
// fw_list_resources_k8s_more.go.
func init() {
	frameworkListResources = append(frameworkListResources,
		newKubernetesNamespaceListResource,
		newKubernetesHelmListResource,
		newKubernetesIngressesListResource,
		newKubernetesGatewayListResource,
		newKubernetesGatewayHTTPRouteListResource,
		newKubernetesPersistentVolumeListResource,
		newKubernetesScopedKubeconfigListResource,
	)
}
