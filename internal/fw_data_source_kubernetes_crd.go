package internal

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesCRDDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_crd", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier."),
			"name":           k8sDSOptionalString("Name of a specific CRD to retrieve. If not set, all CRDs are listed."),
			// Computed attributes
			"crds": k8sDSObjectList("List of Kubernetes Custom Resource Definitions returned by the Portainer API.",
				k8sDSField{"name", types.StringType, "CRD name."},
				k8sDSField{"group", types.StringType, "CRD API group."},
				k8sDSField{"scope", types.StringType, "CRD scope (Namespaced or Cluster)."},
				k8sDSField{"creation_date", types.StringType, "Creation timestamp."},
				k8sDSField{"release_name", types.StringType, "Helm release name (if applicable)."},
				k8sDSField{"release_namespace", types.StringType, "Helm release namespace (if applicable)."},
				k8sDSField{"release_version", types.StringType, "Helm release version (if applicable)."},
			),
		},
	}, kubernetesCRDRead)
}

type kubernetesCRDDSModel struct {
	ID            types.String                  `tfsdk:"id"`
	EnvironmentID types.Int64                   `tfsdk:"environment_id"`
	Name          types.String                  `tfsdk:"name"`
	CRDs          []k8sCustomResourceDefinition `tfsdk:"crds"`
}

func kubernetesCRDRead(ctx context.Context, client *APIClient, m *kubernetesCRDDSModel) error {
	envID := int(m.EnvironmentID.ValueInt64())

	if crdName := m.Name.ValueString(); crdName != "" {
		// Get a specific CRD
		path := fmt.Sprintf("/kubernetes/%d/customresourcedefinitions/%s", envID, crdName)
		var crd k8sCustomResourceDefinition
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &crd); err != nil {
			return fmt.Errorf("failed to get CRD: %w", explainUnsupported(ctx, client, err, "portainer_kubernetes_crd", requiresBE))
		}

		m.CRDs = []k8sCustomResourceDefinition{crd}
		m.ID = types.StringValue(fmt.Sprintf("%d/%s", envID, crd.Name))
		return nil
	}

	// List all CRDs
	path := fmt.Sprintf("/kubernetes/%d/customresourcedefinitions", envID)
	var result []k8sCustomResourceDefinition
	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &result); err != nil {
		// Business Edition only: Community Edition has no CRD route (404).
		return fmt.Errorf("failed to list CRDs: %w", explainUnsupported(ctx, client, err, "portainer_kubernetes_crd", requiresBE))
	}

	m.CRDs = k8sDSList(result)
	m.ID = types.StringValue(strconv.FormatInt(time.Now().Unix(), 10) + "/" + strconv.Itoa(envID))
	return nil
}
