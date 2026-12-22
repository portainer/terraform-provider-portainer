package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesCronJobsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_cron_jobs", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint_id":    k8sDSRequiredInt("Identifier of the Kubernetes environment to query."),
			"include_system": k8sDSOptionalBoolDefault("Whether to include Kubernetes' own system cron jobs. They are filtered out by default because they are not something a configuration acts on."),
			// Computed attributes
			"cron_jobs": k8sDSObjectList("The cron jobs in the cluster.",
				k8sDSField{"id", types.StringType, "Kubernetes UID of the cron job."},
				k8sDSField{"name", types.StringType, "Name of the cron job."},
				k8sDSField{"namespace", types.StringType, "Namespace of the cron job."},
				k8sDSField{"schedule", types.StringType, "Cron expression the job runs on."},
				k8sDSField{"timezone", types.StringType, "Timezone the schedule is evaluated in, empty when it follows the cluster's."},
				k8sDSField{"suspend", types.BoolType, "Whether the cron job is suspended. A suspended job does not fire."},
				k8sDSField{"command", types.StringType, "Command the job runs."},
				k8sDSField{"is_system", types.BoolType, "Whether this is one of Kubernetes' own system cron jobs."},
			),
		},
	}, kubernetesCronJobsRead)
}

type kubernetesCronJobsDSModel struct {
	ID            types.String               `tfsdk:"id"`
	EndpointID    types.Int64                `tfsdk:"endpoint_id"`
	IncludeSystem types.Bool                 `tfsdk:"include_system"`
	CronJobs      []kubernetesCronJobDSEntry `tfsdk:"cron_jobs"`
}

type kubernetesCronJobDSEntry struct {
	ID        string `json:"Id" tfsdk:"id"`
	Name      string `json:"Name" tfsdk:"name"`
	Namespace string `json:"Namespace" tfsdk:"namespace"`
	Schedule  string `json:"Schedule" tfsdk:"schedule"`
	Timezone  string `json:"Timezone" tfsdk:"timezone"`
	Suspend   bool   `json:"Suspend" tfsdk:"suspend"`
	Command   string `json:"Command" tfsdk:"command"`
	IsSystem  bool   `json:"IsSystem" tfsdk:"is_system"`
}

func kubernetesCronJobsRead(ctx context.Context, client *APIClient, m *kubernetesCronJobsDSModel) error {
	k8sDSDefaultFalse(&m.IncludeSystem)
	endpointID := m.EndpointID.ValueInt64()
	includeSystem := m.IncludeSystem.ValueBool()

	var jobs []kubernetesCronJobDSEntry
	listURL := fmt.Sprintf("%s/kubernetes/%d/cron_jobs", client.Endpoint, endpointID)
	if err := doJSON(ctx, client, http.MethodGet, listURL, nil, &jobs); err != nil {
		return fmt.Errorf("failed to list the cron jobs of environment %d: %w", endpointID, err)
	}

	entries := make([]kubernetesCronJobDSEntry, 0, len(jobs))
	for _, job := range jobs {
		if job.IsSystem && !includeSystem {
			continue
		}
		entries = append(entries, job)
	}

	m.CronJobs = entries
	m.ID = types.StringValue(fmt.Sprintf("portainer-kubernetes-cron-jobs-%d", endpointID))
	return nil
}

func newKubernetesEndpointsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_endpoints", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint_id": k8sDSRequiredInt("Identifier of the Kubernetes environment to query."),
			// Computed attributes
			"endpoints": k8sDSObjectList("The Kubernetes Endpoints objects in the cluster - the addresses behind each service.",
				k8sDSField{"uid", types.StringType, "Kubernetes UID of the Endpoints object."},
				k8sDSField{"name", types.StringType, "Name of the Endpoints object, which matches the service it backs."},
				k8sDSField{"namespace", types.StringType, "Namespace of the Endpoints object."},
				k8sDSField{"addresses", k8sDSStringList, "Addresses behind the service. An empty list means the service has no ready backends."},
				k8sDSField{"ports", types.ListType{ElemType: k8sDSObject(
					k8sDSField{"name", types.StringType, "Name of the port."},
					k8sDSField{"port", types.Int64Type, "Port number."},
					k8sDSField{"protocol", types.StringType, "Protocol of the port, for example `TCP`."},
				)}, "Ports the endpoints expose."},
			),
		},
	}, kubernetesEndpointsRead)
}

type kubernetesEndpointsDSModel struct {
	ID         types.String                `tfsdk:"id"`
	EndpointID types.Int64                 `tfsdk:"endpoint_id"`
	Endpoints  []kubernetesEndpointDSEntry `tfsdk:"endpoints"`
}

type kubernetesEndpointDSEntry struct {
	UID       string                          `json:"uid" tfsdk:"uid"`
	Name      string                          `json:"name" tfsdk:"name"`
	Namespace string                          `json:"namespace" tfsdk:"namespace"`
	Addresses []string                        `json:"addresses" tfsdk:"addresses"`
	Ports     []kubernetesEndpointPortDSEntry `json:"ports" tfsdk:"ports"`
}

type kubernetesEndpointPortDSEntry struct {
	Name     string `json:"name" tfsdk:"name"`
	Port     int    `json:"port" tfsdk:"port"`
	Protocol string `json:"protocol" tfsdk:"protocol"`
}

func kubernetesEndpointsRead(ctx context.Context, client *APIClient, m *kubernetesEndpointsDSModel) error {
	endpointID := m.EndpointID.ValueInt64()

	var endpoints []kubernetesEndpointDSEntry
	listURL := fmt.Sprintf("%s/kubernetes/%d/endpoints", client.Endpoint, endpointID)
	if err := doJSON(ctx, client, http.MethodGet, listURL, nil, &endpoints); err != nil {
		return fmt.Errorf("failed to list the Kubernetes endpoints of environment %d: %w", endpointID, err)
	}

	entries := make([]kubernetesEndpointDSEntry, 0, len(endpoints))
	for _, endpoint := range endpoints {
		endpoint.Addresses = k8sDSList(endpoint.Addresses)
		endpoint.Ports = k8sDSList(endpoint.Ports)
		entries = append(entries, endpoint)
	}

	m.Endpoints = entries
	m.ID = types.StringValue(fmt.Sprintf("portainer-kubernetes-endpoints-%d", endpointID))
	return nil
}

func newKubernetesServiceAccountDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_service_account", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint_id": k8sDSRequiredInt("Identifier of the Kubernetes environment to query."),
			"namespace":   k8sDSRequiredString("Namespace of the service account."),
			"name":        k8sDSRequiredString("Name of the service account to inspect."),
			// Computed attributes
			"uid":                             k8sDSComputedString("Kubernetes UID of the service account."),
			"is_system":                       k8sDSComputedBool("Whether this is one of Kubernetes' own system service accounts."),
			"automount_service_account_token": k8sDSComputedBool("Whether pods using the account get its token mounted automatically."),
			"image_pull_secrets":              k8sDSComputedStringList("Image pull secrets attached to the account."),
			"labels":                          k8sDSComputedStringMap("Labels on the service account."),
			"annotations":                     k8sDSComputedStringMap("Annotations on the service account."),
			"creation_date":                   k8sDSComputedString("When the service account was created."),
		},
	}, kubernetesServiceAccountRead)
}

type kubernetesServiceAccountDSModel struct {
	ID                           types.String      `tfsdk:"id"`
	EndpointID                   types.Int64       `tfsdk:"endpoint_id"`
	Namespace                    types.String      `tfsdk:"namespace"`
	Name                         types.String      `tfsdk:"name"`
	UID                          types.String      `tfsdk:"uid"`
	IsSystem                     types.Bool        `tfsdk:"is_system"`
	AutomountServiceAccountToken types.Bool        `tfsdk:"automount_service_account_token"`
	ImagePullSecrets             []string          `tfsdk:"image_pull_secrets"`
	Labels                       map[string]string `tfsdk:"labels"`
	Annotations                  map[string]string `tfsdk:"annotations"`
	CreationDate                 types.String      `tfsdk:"creation_date"`
}

func kubernetesServiceAccountRead(ctx context.Context, client *APIClient, m *kubernetesServiceAccountDSModel) error {
	endpointID := m.EndpointID.ValueInt64()
	namespace := m.Namespace.ValueString()
	name := m.Name.ValueString()

	var account struct {
		UID                          string            `json:"uid"`
		IsSystem                     bool              `json:"isSystem"`
		AutomountServiceAccountToken bool              `json:"automountServiceAccountToken"`
		ImagePullSecrets             []string          `json:"imagePullSecrets"`
		Labels                       map[string]string `json:"labels"`
		Annotations                  map[string]string `json:"annotations"`
		CreationDate                 string            `json:"creationDate"`
	}
	accountURL := fmt.Sprintf("%s/kubernetes/%d/namespaces/%s/service_accounts/%s",
		client.Endpoint, endpointID, url.PathEscape(namespace), url.PathEscape(name))
	if err := doJSON(ctx, client, http.MethodGet, accountURL, nil, &account); err != nil {
		return fmt.Errorf("failed to read service account %s/%s: %w", namespace, name, err)
	}

	m.UID = types.StringValue(account.UID)
	m.IsSystem = types.BoolValue(account.IsSystem)
	m.AutomountServiceAccountToken = types.BoolValue(account.AutomountServiceAccountToken)
	m.ImagePullSecrets = k8sDSList(account.ImagePullSecrets)
	m.Labels = k8sDSStringMapOf(account.Labels)
	m.Annotations = k8sDSStringMapOf(account.Annotations)
	m.CreationDate = types.StringValue(account.CreationDate)
	m.ID = types.StringValue(fmt.Sprintf("portainer-kubernetes-service-account-%d-%s-%s", endpointID, namespace, name))
	return nil
}

func newKubernetesApplicationDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_application", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint_id":   k8sDSRequiredInt("Identifier of the Kubernetes environment to query."),
			"namespace":     k8sDSRequiredString("Namespace of the application."),
			"name":          k8sDSRequiredString("Name of the application to inspect."),
			"resource_type": k8sDSOptionalString("Kind to look the application up as, for example `Deployment`. Leave unset to let Portainer work it out."),
			// Computed attributes
			"uid":               k8sDSComputedString("Kubernetes UID of the application."),
			"kind":              k8sDSComputedString("Kind of the workload, for example `Deployment` or `StatefulSet`."),
			"image":             k8sDSComputedString("Container image the application runs."),
			"status":            k8sDSComputedString("Status Portainer reports for the application."),
			"running_pods":      k8sDSComputedInt("Pods currently running."),
			"total_pods":        k8sDSComputedInt("Pods the application asks for. A gap between this and `running_pods` is what to watch."),
			"application_type":  k8sDSComputedString("How Portainer classifies the application."),
			"application_owner": k8sDSComputedString("Who Portainer records as the application's owner."),
			"deployment_type":   k8sDSComputedString("How the application was deployed."),
			"stack_id":          k8sDSComputedString("Stack the application belongs to, empty when it is not part of one."),
			"stack_name":        k8sDSComputedString("Name of that stack."),
			"service_name":      k8sDSComputedString("Service fronting the application, empty when it has none."),
			"service_type":      k8sDSComputedString("Type of that service, for example `ClusterIP` or `LoadBalancer`."),
			"load_balancer_ip":  k8sDSComputedString("External address of the load balancer, empty until one is assigned."),
			"labels":            k8sDSComputedStringMap("Labels on the application."),
			"creation_date":     k8sDSComputedString("When the application was created."),
			// Pods, containers, published ports and resource figures nest
			// several levels deep and differ by workload kind; the fields
			// above are the ones worth acting on, and this carries the rest.
			"details": k8sDSComputedString("The whole response as Portainer returns it, encoded as JSON. Decode it with `jsondecode()` for the pod, container and resource detail the attributes above do not cover."),
		},
	}, kubernetesApplicationRead)
}

type kubernetesApplicationDSModel struct {
	ID               types.String      `tfsdk:"id"`
	EndpointID       types.Int64       `tfsdk:"endpoint_id"`
	Namespace        types.String      `tfsdk:"namespace"`
	Name             types.String      `tfsdk:"name"`
	ResourceType     types.String      `tfsdk:"resource_type"`
	UID              types.String      `tfsdk:"uid"`
	Kind             types.String      `tfsdk:"kind"`
	Image            types.String      `tfsdk:"image"`
	Status           types.String      `tfsdk:"status"`
	RunningPods      types.Int64       `tfsdk:"running_pods"`
	TotalPods        types.Int64       `tfsdk:"total_pods"`
	ApplicationType  types.String      `tfsdk:"application_type"`
	ApplicationOwner types.String      `tfsdk:"application_owner"`
	DeploymentType   types.String      `tfsdk:"deployment_type"`
	StackID          types.String      `tfsdk:"stack_id"`
	StackName        types.String      `tfsdk:"stack_name"`
	ServiceName      types.String      `tfsdk:"service_name"`
	ServiceType      types.String      `tfsdk:"service_type"`
	LoadBalancerIP   types.String      `tfsdk:"load_balancer_ip"`
	Labels           map[string]string `tfsdk:"labels"`
	CreationDate     types.String      `tfsdk:"creation_date"`
	Details          types.String      `tfsdk:"details"`
}

func kubernetesApplicationRead(ctx context.Context, client *APIClient, m *kubernetesApplicationDSModel) error {
	endpointID := m.EndpointID.ValueInt64()
	namespace := m.Namespace.ValueString()
	name := m.Name.ValueString()

	applicationURL := fmt.Sprintf("%s/kubernetes/%d/namespaces/%s/applications/%s",
		client.Endpoint, endpointID, url.PathEscape(namespace), url.PathEscape(name))
	if v := m.ResourceType.ValueString(); v != "" {
		applicationURL += "?resourceType=" + url.QueryEscape(v)
	}

	body, err := apiGETRaw(ctx, client, applicationURL)
	if err != nil {
		return fmt.Errorf("failed to read application %s/%s: %w", namespace, name, err)
	}

	var application struct {
		UID                   string            `json:"Uid"`
		Kind                  string            `json:"Kind"`
		Image                 string            `json:"Image"`
		Status                string            `json:"Status"`
		RunningPodsCount      int               `json:"RunningPodsCount"`
		TotalPodsCount        int               `json:"TotalPodsCount"`
		ApplicationType       string            `json:"ApplicationType"`
		ApplicationOwner      string            `json:"ApplicationOwner"`
		DeploymentType        string            `json:"DeploymentType"`
		StackID               string            `json:"StackId"`
		StackName             string            `json:"StackName"`
		ServiceName           string            `json:"ServiceName"`
		ServiceType           string            `json:"ServiceType"`
		LoadBalancerIPAddress string            `json:"LoadBalancerIPAddress"`
		Labels                map[string]string `json:"Labels"`
		CreationDate          string            `json:"CreationDate"`
	}
	if err := json.Unmarshal(body, &application); err != nil {
		return fmt.Errorf("failed to parse application %s/%s: %w", namespace, name, err)
	}

	m.UID = types.StringValue(application.UID)
	m.Kind = types.StringValue(application.Kind)
	m.Image = types.StringValue(application.Image)
	m.Status = types.StringValue(application.Status)
	m.RunningPods = types.Int64Value(int64(application.RunningPodsCount))
	m.TotalPods = types.Int64Value(int64(application.TotalPodsCount))
	m.ApplicationType = types.StringValue(application.ApplicationType)
	m.ApplicationOwner = types.StringValue(application.ApplicationOwner)
	m.DeploymentType = types.StringValue(application.DeploymentType)
	m.StackID = types.StringValue(application.StackID)
	m.StackName = types.StringValue(application.StackName)
	m.ServiceName = types.StringValue(application.ServiceName)
	m.ServiceType = types.StringValue(application.ServiceType)
	m.LoadBalancerIP = types.StringValue(application.LoadBalancerIPAddress)
	m.Labels = k8sDSStringMapOf(application.Labels)
	m.CreationDate = types.StringValue(application.CreationDate)
	m.Details = types.StringValue(string(body))
	m.ID = types.StringValue(fmt.Sprintf("portainer-kubernetes-application-%d-%s-%s", endpointID, namespace, name))
	return nil
}

// newKubernetesResourceCountsDataSource folds Portainer's seven count
// endpoints into one data source. They are separate calls but a single
// question - how much is in this cluster - and pulling them apart would mean
// seven data sources that are each one number.
func newKubernetesResourceCountsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_resource_counts", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint_id": k8sDSRequiredInt("Identifier of the Kubernetes environment to query."),
			// Computed attributes
			"applications": k8sDSComputedInt("Applications in the cluster."),
			"namespaces":   k8sDSComputedInt("Namespaces in the cluster."),
			"services":     k8sDSComputedInt("Services in the cluster."),
			"ingresses":    k8sDSComputedInt("Ingresses in the cluster."),
			"config_maps":  k8sDSComputedInt("ConfigMaps in the cluster."),
			"secrets":      k8sDSComputedInt("Secrets in the cluster."),
			"volumes":      k8sDSComputedInt("Volumes in the cluster."),
		},
	}, kubernetesResourceCountsRead)
}

type kubernetesResourceCountsDSModel struct {
	ID           types.String `tfsdk:"id"`
	EndpointID   types.Int64  `tfsdk:"endpoint_id"`
	Applications types.Int64  `tfsdk:"applications"`
	Namespaces   types.Int64  `tfsdk:"namespaces"`
	Services     types.Int64  `tfsdk:"services"`
	Ingresses    types.Int64  `tfsdk:"ingresses"`
	ConfigMaps   types.Int64  `tfsdk:"config_maps"`
	Secrets      types.Int64  `tfsdk:"secrets"`
	Volumes      types.Int64  `tfsdk:"volumes"`
}

func kubernetesResourceCountsRead(ctx context.Context, client *APIClient, m *kubernetesResourceCountsDSModel) error {
	endpointID := m.EndpointID.ValueInt64()

	// Each count is its own endpoint answering with a bare number. They are
	// read in a fixed order so a failure names the same resource every time.
	counts := []struct {
		attribute *types.Int64
		path      string
	}{
		{&m.Applications, "applications"},
		{&m.Namespaces, "namespaces"},
		{&m.Services, "services"},
		{&m.Ingresses, "ingresses"},
		{&m.ConfigMaps, "configmaps"},
		{&m.Secrets, "secrets"},
		{&m.Volumes, "volumes"},
	}

	values := make([]int64, len(counts))
	for i, count := range counts {
		var value int
		countURL := fmt.Sprintf("%s/kubernetes/%d/%s/count", client.Endpoint, endpointID, count.path)
		if err := doJSON(ctx, client, http.MethodGet, countURL, nil, &value); err != nil {
			return fmt.Errorf("failed to count the %s of environment %d: %w", count.path, endpointID, err)
		}
		values[i] = int64(value)
	}
	for i, count := range counts {
		*count.attribute = types.Int64Value(values[i])
	}

	m.ID = types.StringValue(fmt.Sprintf("portainer-kubernetes-resource-counts-%d", endpointID))
	return nil
}
