package internal

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerSnapshotDataSource = newModelDataSource("docker_snapshot", dsDockerSnapshotSchema, dsDockerSnapshotRead)

func dsDockerSnapshotSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"endpoint_id": schema.Int64Attribute{Required: true, Description: "Identifier of the Docker environment whose snapshot is read."},
			"snapshot":    schema.StringAttribute{Computed: true, Description: "The latest snapshot as Portainer returns it, encoded as JSON. Decode it with `jsondecode()`. Use `portainer_docker_snapshot_containers` for a typed view of the containers in it."},
		},
	}
}

type dsDockerSnapshotModel struct {
	ID         types.String `tfsdk:"id"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
	Snapshot   types.String `tfsdk:"snapshot"`
}

func dsDockerSnapshotRead(ctx context.Context, client *APIClient, m *dsDockerSnapshotModel) error {
	endpointID := m.EndpointID.ValueInt64()

	snapshotURL := fmt.Sprintf("%s/docker/%d/snapshot", client.Endpoint, endpointID)
	body, err := apiGETRaw(ctx, client, snapshotURL)
	if err != nil {
		return fmt.Errorf("failed to read the snapshot of environment %d: %w", endpointID, err)
	}

	m.Snapshot = types.StringValue(string(body))
	m.ID = idValue(fmt.Sprintf("portainer-docker-snapshot-%d", endpointID))
	return nil
}
