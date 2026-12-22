package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = (*dockerContainerRecreateResource)(nil)
	_ resource.ResourceWithConfigure = (*dockerContainerRecreateResource)(nil)
)

// dockerContainerRecreateResource recreates a Docker container with the
// same configuration, optionally pulling its image first - what the Recreate
// button in the Portainer UI does. Portainer moves the container's resource
// control and webhook to the new container. A recreate is a one-shot
// operation with nothing to read back, so the resource records that it ran
// and `triggers` asks for another one.
func newDockerContainerRecreateResource() resource.Resource {
	return &dockerContainerRecreateResource{}
}

type dockerContainerRecreateResource struct{ client *APIClient }

type dockerContainerRecreateModel struct {
	ID             types.String `tfsdk:"id"`
	EnvironmentID  types.Int64  `tfsdk:"environment_id"`
	Container      types.String `tfsdk:"container"`
	PullImage      types.Bool   `tfsdk:"pull_image"`
	NodeName       types.String `tfsdk:"node_name"`
	Triggers       types.Map    `tfsdk:"triggers"`
	NewContainerID types.String `tfsdk:"new_container_id"`
}

func (r *dockerContainerRecreateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_docker_container_recreate"
}

func (r *dockerContainerRecreateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"environment_id": schema.Int64Attribute{
				Required:      true,
				Description:   "Environment (endpoint) identifier of the Docker environment the container runs in.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"container": schema.StringAttribute{
				Required:      true,
				Description:   "Container to recreate: its full ID, short ID or name. A name keeps working after the recreate; an ID does not, since the new container gets a new one.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"pull_image": schema.BoolAttribute{
				Optional:      true,
				Description:   "Pull the container's image before recreating it, so a moving tag such as `latest` picks up a new image. Defaults to false.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"node_name": schema.StringAttribute{
				Optional:      true,
				Description:   "Docker Swarm environments managed through the Portainer Agent: hostname of the node the container runs on. Leave it out for a standalone Docker environment.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"triggers": schema.MapAttribute{
				Optional:      true,
				ElementType:   types.StringType,
				Description:   "Arbitrary values that recreate the container again when they change. A recreate is a one-shot operation, so without a trigger the resource runs once and then stays put.",
				PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()},
			},
			"new_container_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the container the recreate created.",
			},
		},
	}
}

func (r *dockerContainerRecreateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *dockerContainerRecreateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dockerContainerRecreateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dockerContainerRecreateRun(ctx, r.client, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// dockerContainerRecreateRun recreates the container; it is the operation of
// both the resource and the portainer_docker_container_recreate action.
func dockerContainerRecreateRun(ctx context.Context, client *APIClient, plan *dockerContainerRecreateModel, diags *diag.Diagnostics) {
	envID := plan.EnvironmentID.ValueInt64()
	container := plan.Container.ValueString()

	var headers map[string]string
	if node := plan.NodeName.ValueString(); node != "" {
		headers = map[string]string{"X-PortainerAgent-Target": node}
	}

	// Portainer renames the old container to "<name>-old" before it
	// disconnects its networks by the identifier in the URL, so Portainer
	// 3.0 and 3.1 fail with "endpoint <name> not found" when given a name.
	// The container ID stays valid through the rename.
	var inspected struct {
		ID string `json:"Id"`
	}
	inspectURL := fmt.Sprintf("%s/endpoints/%d/docker/containers/%s/json", client.Endpoint, envID, url.PathEscape(container))
	if err := doJSONWithHeaders(ctx, client, http.MethodGet, inspectURL, nil, &inspected, headers); err != nil {
		diags.AddError("Failed to recreate the container", fmt.Sprintf("failed to find container %s in environment %d: %s", container, envID, err))
		return
	}
	containerID := inspected.ID
	if containerID == "" {
		containerID = container
	}

	recreateURL := fmt.Sprintf("%s/docker/%d/containers/%s/recreate", client.Endpoint, envID, url.PathEscape(containerID))
	payload := map[string]interface{}{"PullImage": plan.PullImage.ValueBool()}
	var created struct {
		ID string `json:"Id"`
	}
	if err := doJSONWithHeaders(ctx, client, http.MethodPost, recreateURL, payload, &created, headers); err != nil {
		diags.AddError("Failed to recreate the container", fmt.Sprintf("failed to recreate container %s in environment %d: %s", container, envID, err))
		return
	}
	plan.NewContainerID = types.StringValue(created.ID)
	plan.ID = types.StringValue(fmt.Sprintf("%d/%s/recreate-%d", envID, container, makeTimestamp()))
}

// Read keeps the state: there is nothing to read back after a recreate.
func (r *dockerContainerRecreateResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {
}

// Update is never called: every argument requires replacement.
func (r *dockerContainerRecreateResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Container recreates cannot be updated", "Every argument of portainer_docker_container_recreate forces a new resource.")
}

// Delete only forgets the recreate: the new container stays.
func (r *dockerContainerRecreateResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
