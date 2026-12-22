package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesConfigDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_config", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Environments to include in the generated kubeconfig. Leave unset to include every Kubernetes environment the API token can reach.",
			},
			"exclude_environment_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.Int64Type,
				Description: "Environments to leave out of the generated kubeconfig.",
			},
			// Computed attributes
			"kubeconfig": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The generated kubeconfig, as YAML. It carries a bearer token for the calling user, so it is a credential in its own right and is stored in state as a sensitive value.",
			},
		},
	}, kubernetesConfigRead)
}

type kubernetesConfigDSModel struct {
	ID                    types.String  `tfsdk:"id"`
	EnvironmentIDs        []types.Int64 `tfsdk:"environment_ids"`
	ExcludeEnvironmentIDs []types.Int64 `tfsdk:"exclude_environment_ids"`
	Kubeconfig            types.String  `tfsdk:"kubeconfig"`
}

func kubernetesConfigRead(ctx context.Context, client *APIClient, m *kubernetesConfigDSModel) error {
	q := url.Values{}
	for _, id := range m.EnvironmentIDs {
		q.Add("ids", strconv.FormatInt(id.ValueInt64(), 10))
	}
	for _, id := range m.ExcludeEnvironmentIDs {
		q.Add("excludeIds", strconv.FormatInt(id.ValueInt64(), 10))
	}
	target := client.Endpoint + "/kubernetes/config"
	if len(q) > 0 {
		target += "?" + q.Encode()
	}

	// The endpoint answers with a YAML document, not JSON, so this goes through
	// the raw byte helper rather than doJSON.
	body, status, err := apiGETWithCodeCtx(ctx, target, client.APIKey, client)
	if err != nil {
		return fmt.Errorf("failed to generate a kubeconfig: %w", err)
	}
	if status >= http.StatusBadRequest {
		return fmt.Errorf("failed to generate a kubeconfig: status %d: %s", status, strings.TrimSpace(string(body)))
	}

	m.Kubeconfig = types.StringValue(string(body))
	m.ID = types.StringValue("kubernetes-config-" + strconv.FormatInt(makeTimestamp(), 10))
	return nil
}
