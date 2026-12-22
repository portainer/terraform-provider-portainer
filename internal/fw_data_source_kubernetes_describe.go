package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesDescribeDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_describe", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier of the Kubernetes environment to query."),
			"kind":           k8sDSRequiredString("Kind of the resource to describe, as `kubectl describe` takes it (for example `pod`, `deployment` or `node`)."),
			"name":           k8sDSRequiredString("Name of the resource to describe."),
			"namespace":      k8sDSOptionalString("Namespace of the resource. Leave unset for a cluster-scoped kind such as `node`."),
			// Computed attributes
			"describe": k8sDSComputedString("Output of `kubectl describe` for the resource, as plain text."),
		},
	}, kubernetesDescribeRead)
}

type kubernetesDescribeDSModel struct {
	ID            types.String `tfsdk:"id"`
	EnvironmentID types.Int64  `tfsdk:"environment_id"`
	Kind          types.String `tfsdk:"kind"`
	Name          types.String `tfsdk:"name"`
	Namespace     types.String `tfsdk:"namespace"`
	Describe      types.String `tfsdk:"describe"`
}

func kubernetesDescribeRead(ctx context.Context, client *APIClient, m *kubernetesDescribeDSModel) error {
	envID := m.EnvironmentID.ValueInt64()
	kind, name, namespace := m.Kind.ValueString(), m.Name.ValueString(), m.Namespace.ValueString()

	q := url.Values{}
	q.Set("kind", kind)
	q.Set("name", name)
	if namespace != "" {
		q.Set("namespace", namespace)
	}

	var result struct {
		Describe string `json:"describe"`
	}
	target := fmt.Sprintf("%s/kubernetes/%d/describe?%s", client.Endpoint, envID, q.Encode())
	if err := doJSON(ctx, client, http.MethodGet, target, nil, &result); err != nil {
		return fmt.Errorf("failed to describe %s/%s: %w", kind, name, err)
	}

	m.Describe = types.StringValue(result.Describe)
	m.ID = types.StringValue(fmt.Sprintf("%d/%s/%s/%s", envID, namespace, kind, name))
	return nil
}
