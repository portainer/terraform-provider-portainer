package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesResourceQuotasDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_resource_quotas", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier of the Kubernetes environment to query."),
			"namespace":      k8sDSRequiredString("Namespace whose resource quotas are listed."),
			// Computed attributes
			"resource_quotas": k8sDSObjectList("Resource quotas defined in the namespace.",
				k8sDSField{"name", types.StringType, "Name of the resource quota object."},
				k8sDSField{"namespace", types.StringType, "Namespace the quota applies to."},
				k8sDSField{"hard", k8sDSStringMap, "Enforced limit per resource name (for example `limits.cpu` or `requests.memory`), as Kubernetes quantity strings."},
				k8sDSField{"used", k8sDSStringMap, "Current usage per resource name, as Kubernetes quantity strings."},
				k8sDSField{"scopes", k8sDSStringList, "Scopes the quota is restricted to (for example `BestEffort` or `NotTerminating`), empty when the quota applies to every object."},
				k8sDSField{"creation_timestamp", types.StringType, "RFC3339 creation timestamp of the quota object."},
			),
		},
	}, kubernetesResourceQuotasRead)
}

type kubernetesResourceQuotasDSModel struct {
	ID             types.String                     `tfsdk:"id"`
	EnvironmentID  types.Int64                      `tfsdk:"environment_id"`
	Namespace      types.String                     `tfsdk:"namespace"`
	ResourceQuotas []kubernetesResourceQuotaDSModel `tfsdk:"resource_quotas"`
}

type kubernetesResourceQuotaDSModel struct {
	Name              string            `tfsdk:"name"`
	Namespace         string            `tfsdk:"namespace"`
	Hard              map[string]string `tfsdk:"hard"`
	Used              map[string]string `tfsdk:"used"`
	Scopes            []string          `tfsdk:"scopes"`
	CreationTimestamp string            `tfsdk:"creation_timestamp"`
}

func kubernetesResourceQuotasRead(ctx context.Context, client *APIClient, m *kubernetesResourceQuotasDSModel) error {
	envID := m.EnvironmentID.ValueInt64()
	namespace := m.Namespace.ValueString()

	// The endpoint returns a corev1.ResourceQuotaList verbatim, so quantities
	// arrive as Kubernetes quantity strings ("2", "500m", "1Gi").
	var result struct {
		Items []struct {
			Metadata struct {
				Name              string `json:"name"`
				Namespace         string `json:"namespace"`
				CreationTimestamp string `json:"creationTimestamp"`
			} `json:"metadata"`
			Spec struct {
				Hard   map[string]string `json:"hard"`
				Scopes []string          `json:"scopes"`
			} `json:"spec"`
			Status struct {
				Hard map[string]string `json:"hard"`
				Used map[string]string `json:"used"`
			} `json:"status"`
		} `json:"items"`
	}

	url := fmt.Sprintf("%s/kubernetes/%d/namespaces/%s/resource_quotas", client.Endpoint, envID, namespace)
	if err := doJSON(ctx, client, http.MethodGet, url, nil, &result); err != nil {
		return fmt.Errorf("failed to list Kubernetes resource quotas in namespace %q: %w", namespace, err)
	}

	quotas := make([]kubernetesResourceQuotaDSModel, len(result.Items))
	for i, q := range result.Items {
		// status.hard is what the quota controller actually enforces; it matches
		// spec.hard once observed, so spec is only the fallback before then.
		hard := q.Status.Hard
		if len(hard) == 0 {
			hard = q.Spec.Hard
		}
		quotas[i] = kubernetesResourceQuotaDSModel{
			Name:              q.Metadata.Name,
			Namespace:         q.Metadata.Namespace,
			Hard:              k8sDSStringMapOf(hard),
			Used:              k8sDSStringMapOf(q.Status.Used),
			Scopes:            k8sDSList(q.Spec.Scopes),
			CreationTimestamp: q.Metadata.CreationTimestamp,
		}
	}

	m.ResourceQuotas = quotas
	m.ID = types.StringValue(fmt.Sprintf("%d/%s/resource_quotas", envID, namespace))
	return nil
}
