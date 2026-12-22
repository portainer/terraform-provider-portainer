package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerNodeDataSource = newModelDataSource("docker_node", dsDockerNodeSchema, dsDockerNodeRead)

func dsDockerNodeSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"endpoint_id": schema.Int64Attribute{Required: true, Description: "ID of the Portainer environment (Docker Swarm cluster) where the node is located."},
			"hostname":    schema.StringAttribute{Required: true, Description: "Hostname of the Docker Swarm node to look up."},
			"role":        schema.StringAttribute{Computed: true, Description: "Role of the Swarm node (worker or manager)."},
			"status":      schema.StringAttribute{Computed: true, Description: "Current status state of the Swarm node (e.g., ready, down, disconnected)."},
		},
	}
}

type dsDockerNodeModel struct {
	ID         types.String `tfsdk:"id"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
	Hostname   types.String `tfsdk:"hostname"`
	Role       types.String `tfsdk:"role"`
	Status     types.String `tfsdk:"status"`
}

func dsDockerNodeRead(ctx context.Context, client *APIClient, m *dsDockerNodeModel) error {
	endpointID := m.EndpointID.ValueInt64()
	hostname := m.Hostname.ValueString()

	path := fmt.Sprintf("/endpoints/%d/docker/nodes", endpointID)
	var nodes []struct {
		ID          string `json:"ID"`
		Description struct {
			Hostname string `json:"Hostname"`
		} `json:"Description"`
		Spec struct {
			Role string `json:"Role"`
		} `json:"Spec"`
		Status struct {
			State string `json:"State"`
		} `json:"Status"`
	}
	// Nodes endpoint might fail if not in a Swarm cluster
	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &nodes); err != nil {
		return fmt.Errorf("failed to list docker nodes (is this a Swarm cluster?): %w", err)
	}

	for _, n := range nodes {
		if n.Description.Hostname == hostname {
			m.ID = idValue(n.ID)
			m.Role = types.StringValue(n.Spec.Role)
			m.Status = types.StringValue(n.Status.State)
			return nil
		}
	}

	return fmt.Errorf("docker node with hostname %s not found in endpoint %d", hostname, endpointID)
}
