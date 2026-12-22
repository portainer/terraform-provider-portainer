package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerSnapshotContainersDataSource = newModelDataSource("docker_snapshot_containers", dsDockerSnapshotContainersSchema, dsDockerSnapshotContainersRead)

func dsDockerSnapshotContainersSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"containers":    schema.ListAttribute{ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{"command": types.StringType, "created": types.Int64Type, "id": types.StringType, "image": types.StringType, "image_id": types.StringType, "labels": types.MapType{ElemType: types.StringType}, "names": types.ListType{ElemType: types.StringType}, "ports": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{"ip": types.StringType, "private_port": types.Int64Type, "public_port": types.Int64Type, "type": types.StringType}}}, "state": types.StringType, "status": types.StringType}}, Computed: true, Description: "The containers in the latest snapshot. This is what Portainer last saw, not a live query, so it can lag behind the environment."},
			"edge_stack_id": schema.Int64Attribute{Optional: true, Description: "Only list the containers belonging to this edge stack."},
			"endpoint_id":   schema.Int64Attribute{Required: true, Description: "Identifier of the Docker environment whose snapshot is read."},
		},
	}
}

type dsDockerSnapshotContainersModel struct {
	ID          types.String                     `tfsdk:"id"`
	Containers  []dsDockerSnapshotContainerEntry `tfsdk:"containers"`
	EdgeStackID types.Int64                      `tfsdk:"edge_stack_id"`
	EndpointID  types.Int64                      `tfsdk:"endpoint_id"`
}

// dsDockerSnapshotContainerEntry is one entry of containers.
type dsDockerSnapshotContainerEntry struct {
	Command string                      `tfsdk:"command"`
	Created int64                       `tfsdk:"created"`
	ID      string                      `tfsdk:"id"`
	Image   string                      `tfsdk:"image"`
	ImageID string                      `tfsdk:"image_id"`
	Labels  map[string]string           `tfsdk:"labels"`
	Names   []string                    `tfsdk:"names"`
	Ports   []dsDockerSnapshotPortEntry `tfsdk:"ports"`
	State   string                      `tfsdk:"state"`
	Status  string                      `tfsdk:"status"`
}

type dsDockerSnapshotPortEntry struct {
	IP          string `tfsdk:"ip"`
	PrivatePort int    `tfsdk:"private_port"`
	PublicPort  int    `tfsdk:"public_port"`
	Type        string `tfsdk:"type"`
}

func dsDockerSnapshotContainersRead(ctx context.Context, client *APIClient, m *dsDockerSnapshotContainersModel) error {
	endpointID := m.EndpointID.ValueInt64()

	listURL := fmt.Sprintf("%s/docker/%d/snapshot/containers", client.Endpoint, endpointID)
	if v := m.EdgeStackID.ValueInt64(); v != 0 {
		listURL += fmt.Sprintf("?edgeStackId=%d", v)
	}

	body, err := apiGETRaw(ctx, client, listURL)
	if err != nil {
		return fmt.Errorf("failed to read the snapshot containers of environment %d: %w", endpointID, err)
	}

	// Portainer's specification types this response as a single container even
	// though the endpoint lists them, so both shapes are accepted rather than
	// trusting the document over the endpoint's name.
	var containers []dockerSnapshotContainer
	if err := json.Unmarshal(body, &containers); err != nil {
		var single dockerSnapshotContainer
		if err := json.Unmarshal(body, &single); err != nil {
			return fmt.Errorf("failed to parse the snapshot containers of environment %d: %w", endpointID, err)
		}
		containers = []dockerSnapshotContainer{single}
	}

	entries := make([]dsDockerSnapshotContainerEntry, 0, len(containers))
	for _, container := range containers {
		entries = append(entries, container.toEntry())
	}

	m.Containers = entries
	m.ID = idValue(fmt.Sprintf("portainer-docker-snapshot-containers-%d", endpointID))
	return nil
}

// dockerSnapshotContainer is the container shape both snapshot endpoints
// return. Only the fields worth acting on are decoded; the rest stays in the
// raw response each data source also exposes.
type dockerSnapshotContainer struct {
	ID      string            `json:"Id"`
	Names   []string          `json:"Names"`
	Image   string            `json:"Image"`
	ImageID string            `json:"ImageID"`
	Command string            `json:"Command"`
	Created int64             `json:"Created"`
	State   string            `json:"State"`
	Status  string            `json:"Status"`
	Labels  map[string]string `json:"Labels"`
	Ports   []struct {
		IP          string `json:"IP"`
		PrivatePort int    `json:"PrivatePort"`
		PublicPort  int    `json:"PublicPort"`
		Type        string `json:"Type"`
	} `json:"Ports"`
}

// toEntry is the container as an entry of containers: lists and maps the
// snapshot leaves out are stored empty, never null.
func (c dockerSnapshotContainer) toEntry() dsDockerSnapshotContainerEntry {
	ports := make([]dsDockerSnapshotPortEntry, 0, len(c.Ports))
	for _, port := range c.Ports {
		ports = append(ports, dsDockerSnapshotPortEntry{
			IP: port.IP, PrivatePort: port.PrivatePort,
			PublicPort: port.PublicPort, Type: port.Type,
		})
	}
	return dsDockerSnapshotContainerEntry{
		ID: c.ID, Names: k8sDSList(c.Names), Image: c.Image, ImageID: c.ImageID,
		Command: c.Command, Created: c.Created, State: c.State,
		Status: c.Status, Labels: k8sDSStringMapOf(c.Labels), Ports: ports,
	}
}
