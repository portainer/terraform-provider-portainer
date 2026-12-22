package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerSnapshotContainerDataSource = newModelDataSource("docker_snapshot_container", dsDockerSnapshotContainerSchema, dsDockerSnapshotContainerRead)

func dsDockerSnapshotContainerSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":           schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"command":      schema.StringAttribute{Computed: true, Description: "Command the container runs."},
			"container_id": schema.StringAttribute{Required: true, Description: "Identifier of the container to read from the snapshot."},
			"created":      schema.Int64Attribute{Computed: true, Description: "Unix timestamp the container was created at."},
			"details":      schema.StringAttribute{Computed: true, Description: "The whole snapshot entry as Portainer returns it, encoded as JSON. Decode it with `jsondecode()` for the mounts, networks and host configuration the attributes above do not cover."},
			"endpoint_id":  schema.Int64Attribute{Required: true, Description: "Identifier of the Docker environment whose snapshot is read."},
			"image":        schema.StringAttribute{Computed: true, Description: "Image the container runs."},
			"image_id":     schema.StringAttribute{Computed: true, Description: "Identifier of that image."},
			"labels":       schema.MapAttribute{ElementType: types.StringType, Computed: true, Description: "Labels on the container."},
			"names":        schema.ListAttribute{ElementType: types.StringType, Computed: true, Description: "Names of the container, as Docker reports them with a leading slash."},
			"state":        schema.StringAttribute{Computed: true, Description: "State of the container, for example `running` or `exited`."},
			"status":       schema.StringAttribute{Computed: true, Description: "Human-readable status, for example `Up 3 hours`."},
		},
	}
}

type dsDockerSnapshotContainerModel struct {
	ID          types.String      `tfsdk:"id"`
	Command     types.String      `tfsdk:"command"`
	ContainerID types.String      `tfsdk:"container_id"`
	Created     types.Int64       `tfsdk:"created"`
	Details     types.String      `tfsdk:"details"`
	EndpointID  types.Int64       `tfsdk:"endpoint_id"`
	Image       types.String      `tfsdk:"image"`
	ImageID     types.String      `tfsdk:"image_id"`
	Labels      map[string]string `tfsdk:"labels"`
	Names       []string          `tfsdk:"names"`
	State       types.String      `tfsdk:"state"`
	Status      types.String      `tfsdk:"status"`
}

func dsDockerSnapshotContainerRead(ctx context.Context, client *APIClient, m *dsDockerSnapshotContainerModel) error {
	endpointID := m.EndpointID.ValueInt64()
	containerID := m.ContainerID.ValueString()

	containerURL := fmt.Sprintf("%s/docker/%d/snapshot/containers/%s",
		client.Endpoint, endpointID, url.PathEscape(containerID))
	body, err := apiGETRaw(ctx, client, containerURL)
	if err != nil {
		return fmt.Errorf("failed to read container %s from the snapshot of environment %d: %w", containerID, endpointID, err)
	}

	var container dockerSnapshotContainer
	if err := json.Unmarshal(body, &container); err != nil {
		return fmt.Errorf("failed to parse container %s from the snapshot: %w", containerID, err)
	}

	// id and ports are not top-level attributes here: the identifier is an
	// argument, and the port list belongs to the listing data source.
	entry := container.toEntry()
	m.Command = types.StringValue(entry.Command)
	m.Created = types.Int64Value(entry.Created)
	m.Image = types.StringValue(entry.Image)
	m.ImageID = types.StringValue(entry.ImageID)
	m.Labels = entry.Labels
	m.Names = entry.Names
	m.State = types.StringValue(entry.State)
	m.Status = types.StringValue(entry.Status)
	m.Details = types.StringValue(string(body))
	m.ID = idValue(fmt.Sprintf("portainer-docker-snapshot-container-%d-%s", endpointID, containerID))
	return nil
}
