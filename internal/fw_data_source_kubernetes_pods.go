package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesPodsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_pods", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier of the Kubernetes environment to query."),
			"namespace":      k8sDSOptionalString("Namespace to list pods from. Leave unset to list pods across every namespace the API token can access."),
			"label_selector": k8sDSOptionalString("Kubernetes label selector used to filter the pods (for example `app=nginx`)."),
			"field_selector": k8sDSOptionalString("Kubernetes field selector used to filter the pods (for example `status.phase=Running`)."),
			// Computed attributes
			"pods": k8sDSObjectList("Pods matching the query, in the order returned by the Kubernetes API.",
				k8sDSField{"name", types.StringType, "Name of the pod."},
				k8sDSField{"namespace", types.StringType, "Namespace the pod lives in."},
				k8sDSField{"node_name", types.StringType, "Node the pod is scheduled on, empty while the pod is still pending."},
				k8sDSField{"phase", types.StringType, "Pod lifecycle phase: `Pending`, `Running`, `Succeeded`, `Failed` or `Unknown`."},
				k8sDSField{"pod_ip", types.StringType, "IP address assigned to the pod, empty before it is scheduled."},
				k8sDSField{"host_ip", types.StringType, "IP address of the node hosting the pod."},
				k8sDSField{"service_account", types.StringType, "Service account the pod runs as."},
				k8sDSField{"labels", k8sDSStringMap, "Labels set on the pod object."},
				k8sDSField{"ready", types.BoolType, "Whether every container in the pod reports ready."},
				k8sDSField{"restart_count", types.Int64Type, "Total container restarts across the pod."},
				k8sDSField{"containers", types.ListType{ElemType: k8sDSObject(
					k8sDSField{"name", types.StringType, "Name of the container."},
					k8sDSField{"image", types.StringType, "Image the container is declared with."},
					k8sDSField{"ready", types.BoolType, "Whether the container currently reports ready."},
					k8sDSField{"restart_count", types.Int64Type, "Number of times the container has restarted."},
				)}, "Containers declared by the pod, in container order."},
				k8sDSField{"start_time", types.StringType, "RFC3339 timestamp at which the kubelet acknowledged the pod, empty while it is pending."},
			),
		},
	}, kubernetesPodsRead)
}

type kubernetesPodsDSModel struct {
	ID            types.String           `tfsdk:"id"`
	EnvironmentID types.Int64            `tfsdk:"environment_id"`
	Namespace     types.String           `tfsdk:"namespace"`
	LabelSelector types.String           `tfsdk:"label_selector"`
	FieldSelector types.String           `tfsdk:"field_selector"`
	Pods          []kubernetesPodDSModel `tfsdk:"pods"`
}

type kubernetesPodDSModel struct {
	Name           string                          `tfsdk:"name"`
	Namespace      string                          `tfsdk:"namespace"`
	NodeName       string                          `tfsdk:"node_name"`
	Phase          string                          `tfsdk:"phase"`
	PodIP          string                          `tfsdk:"pod_ip"`
	HostIP         string                          `tfsdk:"host_ip"`
	ServiceAccount string                          `tfsdk:"service_account"`
	Labels         map[string]string               `tfsdk:"labels"`
	Ready          bool                            `tfsdk:"ready"`
	RestartCount   int                             `tfsdk:"restart_count"`
	Containers     []kubernetesPodContainerDSModel `tfsdk:"containers"`
	StartTime      string                          `tfsdk:"start_time"`
}

type kubernetesPodContainerDSModel struct {
	Name         string `tfsdk:"name"`
	Image        string `tfsdk:"image"`
	Ready        bool   `tfsdk:"ready"`
	RestartCount int    `tfsdk:"restart_count"`
}

func kubernetesPodsRead(ctx context.Context, client *APIClient, m *kubernetesPodsDSModel) error {
	envID := m.EnvironmentID.ValueInt64()
	namespace := m.Namespace.ValueString()

	path := fmt.Sprintf("/kubernetes/%d/pods", envID)
	if namespace != "" {
		path = fmt.Sprintf("/kubernetes/%d/namespaces/%s/pods", envID, namespace)
	}

	var result struct {
		Items []struct {
			Metadata struct {
				Name      string            `json:"name"`
				Namespace string            `json:"namespace"`
				Labels    map[string]string `json:"labels"`
			} `json:"metadata"`
			Spec struct {
				NodeName           string `json:"nodeName"`
				ServiceAccountName string `json:"serviceAccountName"`
				Containers         []struct {
					Name  string `json:"name"`
					Image string `json:"image"`
				} `json:"containers"`
			} `json:"spec"`
			Status struct {
				Phase             string `json:"phase"`
				PodIP             string `json:"podIP"`
				HostIP            string `json:"hostIP"`
				StartTime         string `json:"startTime"`
				ContainerStatuses []struct {
					Name         string `json:"name"`
					Ready        bool   `json:"ready"`
					RestartCount int    `json:"restartCount"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}

	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path+kubernetesListQuery(m.LabelSelector, m.FieldSelector, nil), nil, &result); err != nil {
		return fmt.Errorf("failed to list Kubernetes pods: %w", err)
	}

	pods := make([]kubernetesPodDSModel, len(result.Items))
	for i, p := range result.Items {
		// Readiness and restart counts live in status.containerStatuses, which is
		// keyed by container name and absent until the kubelet reports in.
		type containerState struct {
			ready        bool
			restartCount int
			reported     bool
		}
		states := make(map[string]containerState, len(p.Status.ContainerStatuses))
		restarts := 0
		for _, cs := range p.Status.ContainerStatuses {
			states[cs.Name] = containerState{ready: cs.Ready, restartCount: cs.RestartCount, reported: true}
			restarts += cs.RestartCount
		}

		containers := make([]kubernetesPodContainerDSModel, len(p.Spec.Containers))
		allReady := len(p.Spec.Containers) > 0
		for j, c := range p.Spec.Containers {
			st := states[c.Name]
			if !st.reported || !st.ready {
				allReady = false
			}
			containers[j] = kubernetesPodContainerDSModel{
				Name:         c.Name,
				Image:        c.Image,
				Ready:        st.ready,
				RestartCount: st.restartCount,
			}
		}

		pods[i] = kubernetesPodDSModel{
			Name:           p.Metadata.Name,
			Namespace:      p.Metadata.Namespace,
			NodeName:       p.Spec.NodeName,
			Phase:          p.Status.Phase,
			PodIP:          p.Status.PodIP,
			HostIP:         p.Status.HostIP,
			ServiceAccount: p.Spec.ServiceAccountName,
			Labels:         k8sDSStringMapOf(p.Metadata.Labels),
			Ready:          allReady,
			RestartCount:   restarts,
			Containers:     containers,
			StartTime:      p.Status.StartTime,
		}
	}

	m.Pods = pods
	m.ID = types.StringValue(fmt.Sprintf("%d/%s/pods", envID, namespace))
	return nil
}
