package internal

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerImageDataSource = newModelDataSource("docker_image", dsDockerImageSchema, dsDockerImageRead)

func dsDockerImageSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"endpoint_id": schema.Int64Attribute{Required: true, Description: "Identifier of the Portainer endpoint where the Docker image resides."},
			"name":        schema.StringAttribute{Required: true, Description: "The name of the image (e.g. nginx:latest or nginx)"},
		},
	}
}

// dsDockerLookupModel is the model of the data sources that look a Docker
// object up by name and only report its ID (docker_config, docker_secret,
// docker_image).
type dsDockerLookupModel struct {
	ID         types.String `tfsdk:"id"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
	Name       types.String `tfsdk:"name"`
}

func dsDockerImageRead(ctx context.Context, client *APIClient, m *dsDockerLookupModel) error {
	endpointID := m.EndpointID.ValueInt64()
	name := m.Name.ValueString()

	// Ensure name has a tag if it doesn't
	searchName := name
	if !strings.Contains(name, ":") {
		searchName = name + ":latest"
	}

	path := fmt.Sprintf("/endpoints/%d/docker/images/json", endpointID)
	var images []struct {
		ID       string   `json:"Id"`
		RepoTags []string `json:"RepoTags"`
	}
	if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+path, nil, &images); err != nil {
		return fmt.Errorf("failed to list docker images: %w", err)
	}

	for _, img := range images {
		for _, tag := range img.RepoTags {
			if tag == searchName || tag == name {
				m.ID = idValue(img.ID)
				return nil
			}
		}
	}

	return fmt.Errorf("docker image %s not found in endpoint %d", name, endpointID)
}
