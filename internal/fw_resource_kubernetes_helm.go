package internal

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*kubernetesHelmResource)(nil)
	_ resource.ResourceWithConfigure   = (*kubernetesHelmResource)(nil)
	_ resource.ResourceWithImportState = (*kubernetesHelmResource)(nil)
)

func newKubernetesHelmResource() resource.Resource {
	return &kubernetesHelmResource{}
}

type kubernetesHelmResource struct{ k8sfwBase }

type kubernetesHelmModel struct {
	ID            types.String   `tfsdk:"id"`
	EnvironmentID types.Int64    `tfsdk:"environment_id"`
	Chart         types.String   `tfsdk:"chart"`
	Name          types.String   `tfsdk:"name"`
	Namespace     types.String   `tfsdk:"namespace"`
	Repo          types.String   `tfsdk:"repo"`
	Values        types.String   `tfsdk:"values"`
	Version       types.String   `tfsdk:"version"`
	Atomic        types.Bool     `tfsdk:"atomic"`
	RegistryID    types.Int64    `tfsdk:"registry_id"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func (r *kubernetesHelmResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_helm"
}

func (r *kubernetesHelmResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Identifier of the release, `<environment_id>:<namespace>:<name>`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"environment_id": schema.Int64Attribute{
				Required:      true,
				Description:   "Identifier of the Portainer Kubernetes environment where the Helm chart is installed.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"chart": schema.StringAttribute{
				Required:      true,
				Description:   "Name of the Helm chart to install.",
				PlanModifiers: replace,
			},
			"name": schema.StringAttribute{
				Required:      true,
				Description:   "Helm release name used to install the chart.",
				PlanModifiers: replace,
			},
			"namespace": schema.StringAttribute{
				Required:      true,
				Description:   "Kubernetes namespace in which the Helm release is created.",
				PlanModifiers: replace,
			},
			"repo": schema.StringAttribute{
				Required:      true,
				Description:   "URL of the Helm chart repository hosting the chart.",
				PlanModifiers: replace,
			},
			"values": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(""),
				Description:   "Optional Helm values document (YAML) used to customise the release.",
				PlanModifiers: []planmodifier.String{k8sfwKeepNull{}, stringplanmodifier.RequiresReplace()},
			},
			"version": schema.StringAttribute{
				Optional: true,
				Description: "Version of the chart to install, an exact version (`1.2.3`) or a Helm version constraint (`~1.2`). " +
					"Left out, the latest version is installed. Changing it upgrades the release in place. " +
					"An exact version is compared with the release's chart version on refresh, so an upgrade or rollback made outside Terraform shows as a change.",
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"atomic": schema.BoolAttribute{
				Optional: true,
				Description: "Whether Portainer installs or upgrades the release atomically: a failed install or upgrade is rolled back instead of leaving a failed release. " +
					"Only used when the chart is installed or upgraded, so changing it alone calls no API.",
			},
			"registry_id": schema.Int64Attribute{
				Optional: true,
				Description: "Identifier of the Portainer registry (`portainer_registry`) hosting the chart as an OCI artifact; Portainer pulls the chart with that registry's credentials. " +
					"Business Edition 2.45 or later. Changing it forces a new release.",
				Validators:    []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Update: true, Delete: true}),
		},
	}
}

func (r *kubernetesHelmResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan kubernetesHelmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, d := plan.Timeouts.Create(ctx, 15*time.Minute)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id := plan.EnvironmentID.ValueInt64()
	url := fmt.Sprintf("%s/endpoints/%d/kubernetes/helm", r.client.Endpoint, id)
	if err := doJSON(ctx, r.client, http.MethodPost, url, kubernetesHelmPayload(plan), nil); err != nil {
		resp.Diagnostics.AddError("Failed to install the Helm chart", fmt.Errorf("failed to install helm chart: %w", err).Error())
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%d:%s:%s", id, plan.Namespace.ValueString(), plan.Name.ValueString()))
	found, err := r.read(ctx, &plan, false)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read the Helm release", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Failed to read the Helm release", fmt.Sprintf("helm release %s not found after the install", plan.Name.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	kubernetesHelmIdentity.setID(ctx, plan.ID.ValueString(), resp.Identity, &resp.Diagnostics)
}

// kubernetesHelmPayload is the helm.installChartPayload of m. version, atomic
// and registryId are sent only when configured, so a configuration without
// them sends the request it sent before they existed.
func kubernetesHelmPayload(m kubernetesHelmModel) map[string]interface{} {
	body := map[string]interface{}{
		"chart":     m.Chart.ValueString(),
		"name":      m.Name.ValueString(),
		"namespace": m.Namespace.ValueString(),
		"repo":      m.Repo.ValueString(),
		"values":    m.Values.ValueString(),
	}
	if !m.Version.IsNull() && !m.Version.IsUnknown() {
		body["version"] = m.Version.ValueString()
	}
	if !m.Atomic.IsNull() && !m.Atomic.IsUnknown() {
		body["atomic"] = m.Atomic.ValueBool()
	}
	if !m.RegistryID.IsNull() && !m.RegistryID.IsUnknown() {
		body["registryId"] = int(m.RegistryID.ValueInt64())
	}
	return body
}

// kubernetesHelmExactVersion matches an exact chart version, as opposed to a
// version constraint such as "~1.2" or ">= 1.0".
var kubernetesHelmExactVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.+-]*)?$`)

// read confirms the release exists and restores the identity fields from the
// ID, reporting false when it is gone. On a refresh, an exact version takes
// the chart version of the deployed release.
//
// chart/repo/values are intentionally not refreshed — the release detail API
// returns a server-normalised chartReference (chartPath/repoURL) that may not
// byte-match the user's authored config, and chart/repo force a new release:
// any mismatch would trigger a destroy+recreate instead of a benign diff.
// After `terraform import`, chart/repo/values must be set in config to match
// the live release or the next apply recreates it.
func (r *kubernetesHelmResource) read(ctx context.Context, m *kubernetesHelmModel, refresh bool) (bool, error) {
	id := m.ID.ValueString()
	idParts := strings.SplitN(id, ":", 3)
	if len(idParts) != 3 {
		return false, fmt.Errorf("invalid ID format, expected 'envID:namespace:release': %s", id)
	}
	var envID int
	_, _ = fmt.Sscanf(idParts[0], "%d", &envID)
	namespace := idParts[1]
	release := idParts[2]
	if envID == 0 || release == "" {
		return false, fmt.Errorf("invalid ID format, expected 'envID:namespace:release': %s", id)
	}

	url := fmt.Sprintf("%s/endpoints/%d/kubernetes/helm/%s?namespace=%s", r.client.Endpoint, envID, release, namespace)
	var detail struct {
		Chart struct {
			Metadata struct {
				Version string `json:"version"`
			} `json:"metadata"`
		} `json:"chart"`
	}
	if err := doJSON(ctx, r.client, http.MethodGet, url, nil, &detail); err != nil {
		if isAPINotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to read helm release %s: %w", release, err)
	}
	if v := detail.Chart.Metadata.Version; refresh && v != "" && !m.Version.IsNull() &&
		kubernetesHelmExactVersion.MatchString(m.Version.ValueString()) &&
		strings.TrimPrefix(m.Version.ValueString(), "v") != strings.TrimPrefix(v, "v") {
		m.Version = types.StringValue(v)
	}

	m.EnvironmentID = types.Int64Value(int64(envID))
	m.Namespace = types.StringValue(namespace)
	m.Name = types.StringValue(release)
	return true, nil
}

func (r *kubernetesHelmResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	kubernetesHelmIdentity.setFromState(ctx, req.State, resp.Identity, &resp.Diagnostics)
	var state kubernetesHelmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.read(ctx, &state, true)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read the Helm release", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update upgrades the release in place when version changed: Portainer's
// install endpoint upgrades an existing release (helm upgrade --install).
// atomic and the timeouts only matter for the next install or upgrade; every
// other argument forces a new release.
func (r *kubernetesHelmResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state kubernetesHelmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Version.Equal(state.Version) {
		timeout, d := plan.Timeouts.Update(ctx, 15*time.Minute)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		url := fmt.Sprintf("%s/endpoints/%d/kubernetes/helm", r.client.Endpoint, plan.EnvironmentID.ValueInt64())
		if err := doJSON(ctx, r.client, http.MethodPost, url, kubernetesHelmPayload(plan), nil); err != nil {
			resp.Diagnostics.AddError("Failed to upgrade the Helm release", fmt.Errorf("failed to upgrade helm release %s: %w", plan.Name.ValueString(), err).Error())
			return
		}
	}
	k8sfwKeepState(ctx, req, resp)
}

func (r *kubernetesHelmResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state kubernetesHelmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, d := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id := state.ID.ValueString()
	idParts := strings.SplitN(id, ":", 3)
	if len(idParts) != 3 {
		resp.Diagnostics.AddError("Invalid resource ID", fmt.Sprintf("invalid ID format, expected 'envID:namespace:release': %s", id))
		return
	}
	envID, namespace, release := idParts[0], idParts[1], idParts[2]

	url := fmt.Sprintf("%s/endpoints/%s/kubernetes/helm/%s?namespace=%s", r.client.Endpoint, envID, release, namespace)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete the Helm release", err.Error())
		return
	}
	if err := setAuthHeader(httpReq, r.client); err != nil {
		resp.Diagnostics.AddError("Failed to delete the Helm release", err.Error())
		return
	}

	httpResp, err := r.client.HTTPClient.Do(httpReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete the Helm release", err.Error())
		return
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusNoContent {
		data, _ := io.ReadAll(httpResp.Body)
		resp.Diagnostics.AddError("Failed to delete the Helm release", fmt.Sprintf("failed to delete helm release: %s", string(data)))
	}
}

// ImportState takes "<environment_id>:<namespace>:<name>", or the identity
// { environment_id, namespace, name }.
func (r *kubernetesHelmResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	req.ID = kubernetesHelmIdentity.importID(ctx, req, &resp.Diagnostics)
	k8sfwImportDefaults(ctx, k8sfwSchemaOf(ctx, r), &resp.State, &resp.Diagnostics)
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
