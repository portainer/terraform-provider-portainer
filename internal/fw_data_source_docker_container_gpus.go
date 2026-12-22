package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerContainerGpusDataSource = newModelDataSource("docker_container_gpus", dsDockerContainerGpusSchema, dsDockerContainerGpusRead)

func dsDockerContainerGpusSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"container_id":   schema.StringAttribute{Required: true, Description: "Identifier of the container to inspect."},
			"environment_id": schema.Int64Attribute{Required: true, Description: "Environment (endpoint) identifier of the Docker environment the container runs in."},
			"gpus":           schema.StringAttribute{Computed: true, Description: "GPUs assigned to the container, as Portainer reports them. Empty when the container has none."},
		},
	}
}

type dsDockerContainerGpusModel struct {
	ID            types.String `tfsdk:"id"`
	ContainerID   types.String `tfsdk:"container_id"`
	EnvironmentID types.Int64  `tfsdk:"environment_id"`
	Gpus          types.String `tfsdk:"gpus"`
}

func dsDockerContainerGpusRead(ctx context.Context, client *APIClient, m *dsDockerContainerGpusModel) error {
	envID := m.EnvironmentID.ValueInt64()
	containerID := m.ContainerID.ValueString()

	var result struct {
		Gpus string `json:"gpus"`
	}
	url := fmt.Sprintf("%s/docker/%d/containers/%s/gpus", client.Endpoint, envID, containerID)
	if err := doJSON(ctx, client, http.MethodGet, url, nil, &result); err != nil {
		return fmt.Errorf("failed to read the GPUs of container %s: %w", containerID, err)
	}

	m.Gpus = types.StringValue(result.Gpus)
	m.ID = idValue(fmt.Sprintf("%d/%s/gpus", envID, containerID))
	return nil
}
