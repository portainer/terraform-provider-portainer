package internal

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// newKubernetesScopedKubeconfigsDataSource lists issued scoped kubeconfigs,
// for one environment or across all of them. Portainer never returns the
// credential after issuing it, so nothing listed here is secret.
func newKubernetesScopedKubeconfigsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_scoped_kubeconfigs", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": schema.Int64Attribute{
				Optional:    true,
				Description: "Identifier of the Kubernetes environment to list the scoped kubeconfigs of. Leave unset to list them across every environment.",
			},
			// Computed attributes
			"scoped_kubeconfigs": k8sDSObjectList("Scoped kubeconfigs, newest first. A user sees the ones they issued; an administrator sees every one.",
				k8sDSField{"id", types.Int64Type, "Portainer identifier of the scoped kubeconfig."},
				k8sDSField{"environment_id", types.Int64Type, "Environment the kubeconfig gives access to."},
				k8sDSField{"user_id", types.Int64Type, "Identifier of the user who issued the kubeconfig."},
				k8sDSField{"username", types.StringType, "Name of the user who issued the kubeconfig."},
				k8sDSField{"description", types.StringType, "Description given when the kubeconfig was issued."},
				k8sDSField{"namespaces", k8sDSStringList, "Namespaces the kubeconfig covers."},
				k8sDSField{"include_secrets", types.BoolType, "Whether the kubeconfig can read Secrets."},
				k8sDSField{"service_account", types.StringType, "Kubernetes service account the kubeconfig authenticates as."},
				k8sDSField{"active", types.BoolType, "False once the kubeconfig has expired, or was revoked but its Kubernetes objects could not be removed."},
				k8sDSField{"created_at", types.Int64Type, "Time the kubeconfig was issued, as a Unix timestamp."},
				k8sDSField{"expires_at", types.Int64Type, "Time the kubeconfig stops working, as a Unix timestamp."},
			),
		},
	}, kubernetesScopedKubeconfigsRead)
}

type kubernetesScopedKubeconfigsDSModel struct {
	ID                types.String                        `tfsdk:"id"`
	EnvironmentID     types.Int64                         `tfsdk:"environment_id"`
	ScopedKubeconfigs []kubernetesScopedKubeconfigDSModel `tfsdk:"scoped_kubeconfigs"`
}

type kubernetesScopedKubeconfigDSModel struct {
	ID             int      `tfsdk:"id"`
	EnvironmentID  int      `tfsdk:"environment_id"`
	UserID         int      `tfsdk:"user_id"`
	Username       string   `tfsdk:"username"`
	Description    string   `tfsdk:"description"`
	Namespaces     []string `tfsdk:"namespaces"`
	IncludeSecrets bool     `tfsdk:"include_secrets"`
	ServiceAccount string   `tfsdk:"service_account"`
	Active         bool     `tfsdk:"active"`
	CreatedAt      int      `tfsdk:"created_at"`
	ExpiresAt      int      `tfsdk:"expires_at"`
}

func kubernetesScopedKubeconfigsRead(ctx context.Context, client *APIClient, m *kubernetesScopedKubeconfigsDSModel) error {
	url := client.Endpoint + "/kubernetes/scoped_kubeconfigs"
	id := "portainer-scoped-kubeconfigs"
	if envID := m.EnvironmentID.ValueInt64(); envID != 0 {
		url = fmt.Sprintf("%s/kubernetes/%d/scoped_kubeconfig", client.Endpoint, envID)
		id = strconv.FormatInt(envID, 10) + "/scoped_kubeconfigs"
	}

	var items []scopedKubeconfigStatus
	if err := doJSON(ctx, client, http.MethodGet, url, nil, &items); err != nil {
		err = explainUnsupported(ctx, client, err, "portainer_kubernetes_scoped_kubeconfigs", requiresBE30)
		return fmt.Errorf("failed to list scoped kubeconfigs: %w", err)
	}

	list := make([]kubernetesScopedKubeconfigDSModel, 0, len(items))
	for _, item := range items {
		list = append(list, kubernetesScopedKubeconfigDSModel{
			ID:             item.ID,
			EnvironmentID:  item.EndpointID,
			UserID:         item.UserID,
			Username:       item.Username,
			Description:    item.Description,
			Namespaces:     k8sDSList(item.Namespaces),
			IncludeSecrets: item.IncludeSecrets,
			ServiceAccount: item.ServiceAccount,
			Active:         item.Active,
			CreatedAt:      item.CreatedAt,
			ExpiresAt:      item.ExpiresAt,
		})
	}

	m.ScopedKubeconfigs = list
	m.ID = types.StringValue(id)
	return nil
}
