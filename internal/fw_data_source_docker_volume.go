package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerVolumeDataSource = newModelDataSource("docker_volume", dsDockerVolumeSchema, dsDockerVolumeRead)

func dsDockerVolumeSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"driver":      schema.StringAttribute{Computed: true, Description: "Driver used by the Docker volume (e.g., local, nfs, btrfs)."},
			"endpoint_id": schema.Int64Attribute{Required: true, Description: "ID of the Portainer environment (Docker host or Swarm) where the volume is located."},
			"mount_point": schema.StringAttribute{Computed: true, Description: "Filesystem path on the Docker host where the volume is mounted."},
			"name":        schema.StringAttribute{Required: true, Description: "Name of the Docker volume to look up."},
		},
	}
}

type dsDockerVolumeModel struct {
	ID         types.String `tfsdk:"id"`
	Driver     types.String `tfsdk:"driver"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
	MountPoint types.String `tfsdk:"mount_point"`
	Name       types.String `tfsdk:"name"`
}

func dsDockerVolumeRead(ctx context.Context, client *APIClient, m *dsDockerVolumeModel) error {
	endpointID := m.EndpointID.ValueInt64()
	name := m.Name.ValueString()

	path := fmt.Sprintf("/endpoints/%d/docker/volumes", endpointID)
	var result struct {
		Volumes []struct {
			Name       string `json:"Name"`
			Driver     string `json:"Driver"`
			Mountpoint string `json:"Mountpoint"`
		} `json:"Volumes"`
	}
	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &result); err != nil {
		return fmt.Errorf("failed to list docker volumes: %w", err)
	}

	for _, v := range result.Volumes {
		if v.Name == name {
			m.ID = idValue(v.Name) // For volumes, the name is the ID in the API
			m.Driver = types.StringValue(v.Driver)
			m.MountPoint = types.StringValue(v.Mountpoint)
			return nil
		}
	}

	return fmt.Errorf("docker volume %s not found in endpoint %d", name, endpointID)
}
