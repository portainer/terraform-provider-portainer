package internal

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newDockerDashboardDataSource = newModelDataSource("docker_dashboard", dsDockerDashboardSchema, dsDockerDashboardRead)

func dsDockerDashboardSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":                   schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"containers_healthy":   schema.Int64Attribute{Computed: true, Description: "Number of containers whose healthcheck reports healthy."},
			"containers_running":   schema.Int64Attribute{Computed: true, Description: "Number of running containers."},
			"containers_stopped":   schema.Int64Attribute{Computed: true, Description: "Number of stopped containers."},
			"containers_total":     schema.Int64Attribute{Computed: true, Description: "Total number of containers in the environment."},
			"containers_unhealthy": schema.Int64Attribute{Computed: true, Description: "Number of containers whose healthcheck reports unhealthy. Containers without a healthcheck count towards neither."},
			"environment_id":       schema.Int64Attribute{Required: true, Description: "Environment (endpoint) identifier of the Docker environment to describe."},
			"images_size":          schema.Int64Attribute{Computed: true, Description: "Total size of those images in bytes."},
			"images_total":         schema.Int64Attribute{Computed: true, Description: "Number of images stored on the host."},
			"networks":             schema.Int64Attribute{Computed: true, Description: "Number of networks in the environment."},
			"services":             schema.Int64Attribute{Computed: true, Description: "Number of Swarm services, zero on a standalone Docker host."},
			"stacks":               schema.Int64Attribute{Computed: true, Description: "Number of stacks in the environment."},
			"volumes":              schema.Int64Attribute{Computed: true, Description: "Number of volumes in the environment."},
		},
	}
}

type dsDockerDashboardModel struct {
	ID                  types.String `tfsdk:"id"`
	ContainersHealthy   types.Int64  `tfsdk:"containers_healthy"`
	ContainersRunning   types.Int64  `tfsdk:"containers_running"`
	ContainersStopped   types.Int64  `tfsdk:"containers_stopped"`
	ContainersTotal     types.Int64  `tfsdk:"containers_total"`
	ContainersUnhealthy types.Int64  `tfsdk:"containers_unhealthy"`
	EnvironmentID       types.Int64  `tfsdk:"environment_id"`
	ImagesSize          types.Int64  `tfsdk:"images_size"`
	ImagesTotal         types.Int64  `tfsdk:"images_total"`
	Networks            types.Int64  `tfsdk:"networks"`
	Services            types.Int64  `tfsdk:"services"`
	Stacks              types.Int64  `tfsdk:"stacks"`
	Volumes             types.Int64  `tfsdk:"volumes"`
}

func dsDockerDashboardRead(ctx context.Context, client *APIClient, m *dsDockerDashboardModel) error {
	envID := m.EnvironmentID.ValueInt64()

	var dash struct {
		Containers struct {
			Total     int `json:"total"`
			Running   int `json:"running"`
			Stopped   int `json:"stopped"`
			Healthy   int `json:"healthy"`
			Unhealthy int `json:"unhealthy"`
		} `json:"containers"`
		Images struct {
			Total int `json:"total"`
			Size  int `json:"size"`
		} `json:"images"`
		Volumes  int `json:"volumes"`
		Networks int `json:"networks"`
		Services int `json:"services"`
		Stacks   int `json:"stacks"`
	}
	if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/docker/%d/dashboard", client.Endpoint, envID), nil, &dash); err != nil {
		return fmt.Errorf("failed to read the Docker dashboard of environment %d: %w", envID, err)
	}

	m.ContainersTotal = types.Int64Value(int64(dash.Containers.Total))
	m.ContainersRunning = types.Int64Value(int64(dash.Containers.Running))
	m.ContainersStopped = types.Int64Value(int64(dash.Containers.Stopped))
	m.ContainersHealthy = types.Int64Value(int64(dash.Containers.Healthy))
	m.ContainersUnhealthy = types.Int64Value(int64(dash.Containers.Unhealthy))
	m.ImagesTotal = types.Int64Value(int64(dash.Images.Total))
	m.ImagesSize = types.Int64Value(int64(dash.Images.Size))
	m.Volumes = types.Int64Value(int64(dash.Volumes))
	m.Networks = types.Int64Value(int64(dash.Networks))
	m.Services = types.Int64Value(int64(dash.Services))
	m.Stacks = types.Int64Value(int64(dash.Stacks))
	m.ID = idValue(strconv.FormatInt(envID, 10) + "/dashboard")
	return nil
}
