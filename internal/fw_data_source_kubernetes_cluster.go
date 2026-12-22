package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesClusterDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_cluster", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier of the Kubernetes environment to describe."),
			// Computed attributes
			"version":              k8sDSComputedString("Full Kubernetes version of the cluster, as reported by the API server (for example `v1.31.4+k3s1`)."),
			"major":                k8sDSComputedString("Major version component of the cluster."),
			"minor":                k8sDSComputedString("Minor version component of the cluster."),
			"platform":             k8sDSComputedString("Platform the API server runs on, such as `linux/amd64`."),
			"supports_pod_restart": k8sDSComputedBool("Whether the cluster is new enough for Portainer's pod restart action."),
			"rbac_enabled":         k8sDSComputedBool("Whether RBAC is enabled on the cluster. Roles, role bindings and namespace access policies only take effect when it is."),
			"applications_count":   k8sDSComputedInt("Number of applications Portainer sees in the cluster."),
			"namespaces_count":     k8sDSComputedInt("Number of namespaces visible to the API token."),
			"services_count":       k8sDSComputedInt("Number of services in the cluster."),
			"ingresses_count":      k8sDSComputedInt("Number of ingresses in the cluster."),
			"config_maps_count":    k8sDSComputedInt("Number of ConfigMaps in the cluster."),
			"secrets_count":        k8sDSComputedInt("Number of secrets in the cluster."),
			"volumes_count":        k8sDSComputedInt("Number of volumes in the cluster."),
			"max_cpu":              k8sDSComputedInt("Largest CPU allocation a single workload could still request, in millicores, across the cluster's nodes."),
			"max_memory":           k8sDSComputedInt("Largest memory allocation a single workload could still request, in bytes, across the cluster's nodes."),
		},
	}, kubernetesClusterRead)
}

type kubernetesClusterDSModel struct {
	ID                 types.String `tfsdk:"id"`
	EnvironmentID      types.Int64  `tfsdk:"environment_id"`
	Version            types.String `tfsdk:"version"`
	Major              types.String `tfsdk:"major"`
	Minor              types.String `tfsdk:"minor"`
	Platform           types.String `tfsdk:"platform"`
	SupportsPodRestart types.Bool   `tfsdk:"supports_pod_restart"`
	RBACEnabled        types.Bool   `tfsdk:"rbac_enabled"`
	ApplicationsCount  types.Int64  `tfsdk:"applications_count"`
	NamespacesCount    types.Int64  `tfsdk:"namespaces_count"`
	ServicesCount      types.Int64  `tfsdk:"services_count"`
	IngressesCount     types.Int64  `tfsdk:"ingresses_count"`
	ConfigMapsCount    types.Int64  `tfsdk:"config_maps_count"`
	SecretsCount       types.Int64  `tfsdk:"secrets_count"`
	VolumesCount       types.Int64  `tfsdk:"volumes_count"`
	MaxCPU             types.Int64  `tfsdk:"max_cpu"`
	MaxMemory          types.Int64  `tfsdk:"max_memory"`
}

func kubernetesClusterRead(ctx context.Context, client *APIClient, m *kubernetesClusterDSModel) error {
	envID := int(m.EnvironmentID.ValueInt64())

	var version struct {
		GitVersion         string `json:"gitVersion"`
		Major              string `json:"major"`
		Minor              string `json:"minor"`
		Platform           string `json:"platform"`
		SupportsPodRestart bool   `json:"supportsPodRestart"`
	}
	if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/version", client.Endpoint, envID), nil, &version); err != nil {
		return fmt.Errorf("failed to read the Kubernetes version of environment %d: %w", envID, err)
	}

	// The endpoint answers with a bare JSON boolean rather than an object.
	var rbacEnabled bool
	if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/rbac_enabled", client.Endpoint, envID), nil, &rbacEnabled); err != nil {
		return fmt.Errorf("failed to read the RBAC status of environment %d: %w", envID, err)
	}

	// Portainer's API specification types this response as a list, but the
	// server answers with a single object. Both shapes are accepted rather
	// than trusting either one: a decode failure here used to take the whole
	// data source down over a handful of counters.
	type dashboardCounters struct {
		ApplicationsCount int `json:"applicationsCount"`
		NamespacesCount   int `json:"namespacesCount"`
		ServicesCount     int `json:"servicesCount"`
		IngressesCount    int `json:"ingressesCount"`
		ConfigMapsCount   int `json:"configMapsCount"`
		SecretsCount      int `json:"secretsCount"`
		VolumesCount      int `json:"volumesCount"`
	}

	dashboardURL := fmt.Sprintf("%s/kubernetes/%d/dashboard", client.Endpoint, envID)
	body, err := apiGETRaw(ctx, client, dashboardURL)
	if err != nil {
		return fmt.Errorf("failed to read the Kubernetes dashboard of environment %d: %w", envID, err)
	}

	var dashboard []dashboardCounters
	var single dashboardCounters
	if err := json.Unmarshal(body, &single); err == nil {
		dashboard = []dashboardCounters{single}
	} else if err := json.Unmarshal(body, &dashboard); err != nil {
		return fmt.Errorf("failed to parse the Kubernetes dashboard of environment %d: %w", envID, err)
	}

	var maxLimits struct {
		CPU    int `json:"CPU"`
		Memory int `json:"Memory"`
	}
	if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/max_resource_limits", client.Endpoint, envID), nil, &maxLimits); err != nil {
		return fmt.Errorf("failed to read the resource limits of environment %d: %w", envID, err)
	}

	m.Version = types.StringValue(version.GitVersion)
	m.Major = types.StringValue(version.Major)
	m.Minor = types.StringValue(version.Minor)
	m.Platform = types.StringValue(version.Platform)
	m.SupportsPodRestart = types.BoolValue(version.SupportsPodRestart)
	m.RBACEnabled = types.BoolValue(rbacEnabled)
	m.MaxCPU = types.Int64Value(int64(maxLimits.CPU))
	m.MaxMemory = types.Int64Value(int64(maxLimits.Memory))
	// Without a dashboard entry the counters stay unset (null).
	if len(dashboard) > 0 {
		dash := dashboard[0]
		m.ApplicationsCount = types.Int64Value(int64(dash.ApplicationsCount))
		m.NamespacesCount = types.Int64Value(int64(dash.NamespacesCount))
		m.ServicesCount = types.Int64Value(int64(dash.ServicesCount))
		m.IngressesCount = types.Int64Value(int64(dash.IngressesCount))
		m.ConfigMapsCount = types.Int64Value(int64(dash.ConfigMapsCount))
		m.SecretsCount = types.Int64Value(int64(dash.SecretsCount))
		m.VolumesCount = types.Int64Value(int64(dash.VolumesCount))
	}
	m.ID = types.StringValue(strconv.Itoa(envID) + "/cluster")
	return nil
}
