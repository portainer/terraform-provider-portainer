package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerNetworkDataSource = newModelDataSource("docker_network", dsDockerNetworkSchema, dsDockerNetworkRead)

func dsDockerNetworkSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"driver":      schema.StringAttribute{Computed: true, Description: "Driver used by the Docker network (e.g., bridge, overlay, macvlan, host)."},
			"endpoint_id": schema.Int64Attribute{Required: true, Description: "ID of the Portainer environment (Docker host or Swarm) where the network is located."},
			"name":        schema.StringAttribute{Required: true, Description: "Name of the Docker network to look up."},
			"scope":       schema.StringAttribute{Computed: true, Description: "Scope of the Docker network (e.g., local, global, swarm)."},
		},
	}
}

type dsDockerNetworkModel struct {
	ID         types.String `tfsdk:"id"`
	Driver     types.String `tfsdk:"driver"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
	Name       types.String `tfsdk:"name"`
	Scope      types.String `tfsdk:"scope"`
}

func dsDockerNetworkRead(ctx context.Context, client *APIClient, m *dsDockerNetworkModel) error {
	endpointID := m.EndpointID.ValueInt64()
	name := m.Name.ValueString()

	path := fmt.Sprintf("/endpoints/%d/docker/networks", endpointID)
	var networks []struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}
	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &networks); err != nil {
		return fmt.Errorf("failed to list docker networks: %w", err)
	}

	for _, n := range networks {
		if n.Name == name {
			m.ID = idValue(n.ID)
			m.Driver = types.StringValue(n.Driver)
			m.Scope = types.StringValue(n.Scope)
			return nil
		}
	}

	return fmt.Errorf("docker network %s not found in endpoint %d", name, endpointID)
}
