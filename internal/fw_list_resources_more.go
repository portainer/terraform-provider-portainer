package internal

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// List resources (`terraform query`, Terraform 1.14+) of the remaining
// collection resources: cloud credentials, policies, alert rules, add-ons,
// D2K environments, KubeSolo bundles, Edge update schedules, git credentials,
// team memberships, Helm repositories and the access entries of environment
// groups and registries. The { id } ones read the full resource as after an
// import (fwIDListResource); the ones with a composite identity import it and
// read (dkListResource, see fw_list_identity_more.go).

// fwListAPIError adds the error of a failed listing, explained for a server
// that lacks the endpoint (an older or Community Edition one).
func fwListAPIError(ctx context.Context, client *APIClient, diags *diag.Diagnostics, err error, what, typ string, req serverRequirement) {
	err = explainUnsupported(ctx, client, err, typ, req)
	diags.AddError("Failed to list "+what, fmt.Sprintf("failed to list %s: %s", what, err))
}

var newCloudCredentialsListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_cloud_credentials",
	description: "Lists Portainer cloud provider credentials. The secret values are never part of the results.",
	newResource: newCloudCredentialsResource,
	filters: map[string]listschema.Attribute{
		"name":           listschema.StringAttribute{Optional: true, Description: "Only list the credentials with exactly this name."},
		"cloud_provider": listschema.StringAttribute{Optional: true, Description: "Only list the credentials of this cloud provider (e.g. aws, gcp, digitalocean)."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "name", diags)
		provider := fwListFilter(ctx, config, "cloud_provider", diags)
		var creds []struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`
			Provider string `json:"provider"`
		}
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/cloud/credentials", nil, &creds); err != nil {
			fwListAPIError(ctx, client, diags, err, "cloud credentials", "portainer_cloud_credentials", requiresBE)
			return nil
		}
		var out []fwIDListItem
		for _, c := range creds {
			if (name == "" || c.Name == name) && (provider == "" || c.Provider == provider) {
				out = append(out, fwIDListItem{id: strconv.Itoa(c.ID), name: c.Name})
			}
		}
		return out
	},
})

var newPolicyListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_policy",
	description: "Lists Portainer policies.",
	newResource: newPolicyResource,
	filters: map[string]listschema.Attribute{
		"name":        listschema.StringAttribute{Optional: true, Description: "Only list the policy with exactly this name."},
		"policy_type": listschema.StringAttribute{Optional: true, Description: "Only list the policies of this type (e.g. rbac-k8s, security-docker)."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "name", diags)
		typ := fwListFilter(ctx, config, "policy_type", diags)
		var listing struct {
			Policies []struct {
				ID   int    `json:"Id"`
				Name string `json:"Name"`
				Type string `json:"Type"`
			} `json:"policies"`
		}
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/policies", nil, &listing); err != nil {
			fwListAPIError(ctx, client, diags, err, "policies", "portainer_policy", requiresBE)
			return nil
		}
		var out []fwIDListItem
		for _, p := range listing.Policies {
			if (name == "" || p.Name == name) && (typ == "" || p.Type == typ) {
				out = append(out, fwIDListItem{id: strconv.Itoa(p.ID), name: p.Name})
			}
		}
		return out
	},
})

var newAlertingRuleListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_alerting_rule",
	description: "Lists Portainer alert rules, Portainer's predefined rules included. A listed rule imports with created = false: destroying the resource leaves the rule in Portainer.",
	newResource: newAlertingRuleResource,
	filters: map[string]listschema.Attribute{
		"name":     listschema.StringAttribute{Optional: true, Description: "Only list the rules with exactly this name."},
		"category": listschema.StringAttribute{Optional: true, Description: "Only list the rules of this category."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "name", diags)
		category := fwListFilter(ctx, config, "category", diags)
		var rules []AlertingRule
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/observability/alerting/rules", nil, &rules); err != nil {
			fwListAPIError(ctx, client, diags, err, "alert rules", "portainer_alerting_rule", requiresBE)
			return nil
		}
		sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })
		var out []fwIDListItem
		for _, rule := range rules {
			if (name == "" || rule.Name == name) && (category == "" || rule.Category == category) {
				out = append(out, fwIDListItem{id: strconv.Itoa(rule.ID), name: rule.Name})
			}
		}
		return out
	},
})

var newAddonListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_addon",
	description: "Lists the installed Portainer add-ons (an add-on of the catalog that was never installed is not listed).",
	newResource: newAddonResource,
	filters: map[string]listschema.Attribute{
		"display_name": listschema.StringAttribute{Optional: true, Description: "Only list the add-on with exactly this display name."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		display := fwListFilter(ctx, config, "display_name", diags)
		var listing struct {
			Addons []addonListItem `json:"addons"`
		}
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/addons", nil, &listing); err != nil {
			diags.AddError("Failed to list add-ons", fmt.Sprintf("failed to list the addons: %s", explainAddonsUnavailable(ctx, client, err)))
			return nil
		}
		var out []fwIDListItem
		for _, a := range listing.Addons {
			// Read, too, treats an add-on without a lifecycle status as
			// not installed.
			if a.LifecycleStatus == "" || (display != "" && a.DisplayName != display) {
				continue
			}
			// The destroy flags start at their defaults, as on an import.
			out = append(out, fwIDListItem{id: a.ID, name: a.DisplayName, seed: map[string]any{
				"force_uninstall": false, "prune_config_on_uninstall": false,
			}})
		}
		return out
	},
})

var newD2KEnvironmentListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_d2k_environment",
	description: "Lists the D2K (Docker on Kubernetes) environments of Portainer.",
	newResource: newD2KEnvironmentResource,
	filters: map[string]listschema.Attribute{
		"environment_name":      listschema.StringAttribute{Optional: true, Description: "Only list the D2K environment with exactly this environment name."},
		"parent_environment_id": listschema.Int64Attribute{Optional: true, Description: "Only list the D2K environments installed in this Kubernetes environment."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "environment_name", diags)
		parent := fwListFilterInt64(ctx, config, "parent_environment_id", diags)
		var envs []d2kEndpoint
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/endpoints", nil, &envs); err != nil {
			diags.AddError("Failed to list D2K environments", fmt.Sprintf("failed to list environments: %s", err))
			return nil
		}
		var out []fwIDListItem
		for _, e := range envs {
			if e.D2K == nil || (name != "" && e.Name != name) || (parent != 0 && int64(e.D2K.ParentEnvironmentID) != parent) {
				continue
			}
			out = append(out, fwIDListItem{id: strconv.Itoa(e.ID), name: e.Name})
		}
		return out
	},
})

var newKubeSoloOfflineBundleListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_kubesolo_offline_bundle",
	description: "Lists the KubeSolo offline bundles uploaded to Portainer. A result has no file_path: set it in the configuration, and the first apply after an import uploads that file again.",
	newResource: newKubeSoloOfflineBundleResource,
	filters: map[string]listschema.Attribute{
		"arch": listschema.StringAttribute{Optional: true, Description: "Only list the bundles of this CPU architecture (e.g. amd64, arm64)."},
		"libc": listschema.StringAttribute{Optional: true, Description: "Only list the bundles built for this C library (e.g. glibc, musl)."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		arch := fwListFilter(ctx, config, "arch", diags)
		libc := fwListFilter(ctx, config, "libc", diags)
		bundles, err := listKubeSoloOfflineBundles(ctx, client)
		if err != nil {
			fwListAPIError(ctx, client, diags, err, "KubeSolo offline bundles", "portainer_kubesolo_offline_bundle", requiresBE30)
			return nil
		}
		var out []fwIDListItem
		for _, b := range bundles {
			if (arch == "" || b.Arch == arch) && (libc == "" || b.Libc == libc) {
				out = append(out, fwIDListItem{id: b.Name, name: b.Name})
			}
		}
		return out
	},
})

var newEdgeUpdateSchedulesListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_edge_update_schedules",
	description: "Lists Portainer Edge agent update schedules.",
	newResource: newEdgeUpdateSchedulesResource,
	filters:     fwListNameFilter("Edge update schedules"),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "name", diags)
		var schedules []EdgeUpdateScheduleResponse
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/edge_update_schedules", nil, &schedules); err != nil {
			fwListAPIError(ctx, client, diags, err, "Edge update schedules", "portainer_edge_update_schedules", requiresBE)
			return nil
		}
		var out []fwIDListItem
		for _, s := range schedules {
			if name == "" || s.Name == name {
				out = append(out, fwIDListItem{id: strconv.Itoa(s.ID), name: s.Name})
			}
		}
		return out
	},
})

// sharedGitCredentialListReader reads a listed credential the way the first
// read after an import does: it adopts the credential's url_pattern.
type sharedGitCredentialListReader struct{ sharedGitCredentialResource }

func (r *sharedGitCredentialListReader) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sharedGitCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.read(ctx, &state, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.State.RemoveResource(ctx)
		}
		return
	}
	if state.URLPattern.IsNull() && state.importedPattern != "" {
		state.URLPattern = types.StringValue(state.importedPattern)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var newSharedGitCredentialListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_shared_git_credential",
	description: "Lists Portainer shared git credentials. Passwords are never part of the results.",
	newResource: func() resource.Resource { return &sharedGitCredentialListReader{} },
	filters:     fwListNameFilter("shared git credentials"),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		name := fwListFilter(ctx, config, "name", diags)
		var creds []gitCredentialAPI
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/cloud/gitcredentials", nil, &creds); err != nil {
			fwListAPIError(ctx, client, diags, err, "shared git credentials", "portainer_shared_git_credential", requiresBE)
			return nil
		}
		var out []fwIDListItem
		for _, c := range creds {
			if name == "" || c.Name == name {
				out = append(out, fwIDListItem{id: strconv.Itoa(c.ID), name: c.Name})
			}
		}
		return out
	},
})

var newTeamMembershipListResource = fwNewIDList(fwIDListResource{
	typeSuffix:  "_team_membership",
	description: "Lists Portainer team memberships.",
	newResource: newTeamMembershipResource,
	filters: map[string]listschema.Attribute{
		"team_id": listschema.Int64Attribute{Optional: true, Description: "Only list the memberships of this team."},
		"user_id": listschema.Int64Attribute{Optional: true, Description: "Only list the memberships of this user."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		teamID := fwListFilterInt64(ctx, config, "team_id", diags)
		userID := fwListFilterInt64(ctx, config, "user_id", diags)
		memberships, err := listTeamMemberships(ctx, client)
		if err != nil {
			diags.AddError("Failed to list team memberships", err.Error())
			return nil
		}
		var out []fwIDListItem
		for _, m := range memberships {
			if (teamID == 0 || m.TeamID == teamID) && (userID == 0 || m.UserID == userID) {
				out = append(out, fwIDListItem{id: fwID(m.ID), name: fmt.Sprintf("team %d, user %d", m.TeamID, m.UserID)})
			}
		}
		return out
	},
})

var newHelmUserRepositoryListResource = dkNewList(dkListResource{
	typeSuffix:  "_helm_user_repository",
	description: "Lists the Helm repositories of a Portainer user.",
	newResource: newHelmUserRepositoryResource,
	identity:    helmUserRepositoryIdentity.dkIdentityDef,
	filters: map[string]listschema.Attribute{
		"user_id": listschema.Int64Attribute{Required: true, Description: "ID of the Portainer user whose Helm repositories are listed."},
		"url":     listschema.StringAttribute{Optional: true, Description: "Only list the repository with exactly this URL."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []dkListItem {
		userID := fwListFilterInt64(ctx, config, "user_id", diags)
		repoURL := fwListFilter(ctx, config, "url", diags)
		if diags.HasError() {
			return nil
		}
		var listing struct {
			UserRepositories []struct {
				ID  int    `json:"Id"`
				URL string `json:"URL"`
			} `json:"UserRepositories"`
		}
		if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/users/%d/helm/repositories", client.Endpoint, userID), nil, &listing); err != nil {
			diags.AddError("Failed to list Helm repositories", fmt.Sprintf("failed to list the Helm repositories of user %d: %s", userID, err))
			return nil
		}
		var out []dkListItem
		for _, repo := range listing.UserRepositories {
			if repoURL == "" || repo.URL == repoURL {
				out = append(out, dkListItem{name: repo.URL, identity: map[string]any{"user_id": userID, "id": strconv.Itoa(repo.ID)}})
			}
		}
		return out
	},
})

// fwAccessListItems turns the user and team access policies of one object
// into list items, users first, each in numeric order. identity gives the
// identity of a principal ("user" or "team", ID).
func fwAccessListItems(users, teams map[string]struct{}, label string, identity func(principalType string, principalID int64) map[string]any) []dkListItem {
	var out []dkListItem
	for _, kind := range []struct {
		typ string
		ids map[string]struct{}
	}{{"user", users}, {"team", teams}} {
		ids := make([]int64, 0, len(kind.ids))
		for k := range kind.ids {
			if n, err := strconv.ParseInt(k, 10, 64); err == nil {
				ids = append(ids, n)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			out = append(out, dkListItem{name: fmt.Sprintf("%s: %s %d", label, kind.typ, id), identity: identity(kind.typ, id)})
		}
	}
	return out
}

func fwKeySet[V any](m map[string]V) map[string]struct{} {
	out := make(map[string]struct{}, len(m))
	for k := range m {
		out[k] = struct{}{}
	}
	return out
}

var newEndpointGroupAccessListResource = dkNewList(dkListResource{
	typeSuffix:  "_endpoint_group_access",
	description: "Lists the team and user access entries of Portainer environment (endpoint) groups.",
	newResource: newEndpointGroupAccessResource,
	identity:    endpointGroupAccessIdentity.dkIdentityDef,
	filters: map[string]listschema.Attribute{
		"endpoint_group_id": listschema.Int64Attribute{Optional: true, Description: "Only list the access entries of this environment group."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []dkListItem {
		groupID := fwListFilterInt64(ctx, config, "endpoint_group_id", diags)
		if diags.HasError() {
			return nil
		}
		var groups []struct {
			ID                 int64                     `json:"Id"`
			Name               string                    `json:"Name"`
			UserAccessPolicies map[string]map[string]any `json:"UserAccessPolicies"`
			TeamAccessPolicies map[string]map[string]any `json:"TeamAccessPolicies"`
		}
		if err := doJSON(ctx, client, http.MethodGet, client.Endpoint+"/endpoint_groups", nil, &groups); err != nil {
			diags.AddError("Failed to list environment group access", fmt.Sprintf("failed to list endpoint groups: %s", err))
			return nil
		}
		var out []dkListItem
		for _, g := range groups {
			if groupID != 0 && g.ID != groupID {
				continue
			}
			gid := g.ID
			out = append(out, fwAccessListItems(fwKeySet(g.UserAccessPolicies), fwKeySet(g.TeamAccessPolicies), g.Name, func(typ string, id int64) map[string]any {
				return map[string]any{"endpoint_group_id": gid, "principal_type": typ, "principal_id": id}
			})...)
		}
		return out
	},
})

var newRegistryAccessListResource = dkNewList(dkListResource{
	typeSuffix:  "_registry_access",
	description: "Lists the team and user access entries of Portainer registries, per environment.",
	newResource: newRegistryAccessResource,
	identity:    registryAccessIdentity.dkIdentityDef,
	filters: map[string]listschema.Attribute{
		"registry_id": listschema.Int64Attribute{Optional: true, Description: "Only list the access entries of this registry."},
		"endpoint_id": listschema.Int64Attribute{Optional: true, Description: "Only list the access entries on this environment (endpoint)."},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []dkListItem {
		registryID := fwListFilterInt64(ctx, config, "registry_id", diags)
		endpointID := fwListFilterInt64(ctx, config, "endpoint_id", diags)
		if diags.HasError() {
			return nil
		}
		registries, err := listRegistries(ctx, client)
		if err != nil {
			diags.AddError("Failed to list registry access", err.Error())
			return nil
		}
		sort.Slice(registries, func(i, j int) bool { return registries[i].ID < registries[j].ID })
		var out []dkListItem
		for _, reg := range registries {
			if registryID != 0 && reg.ID != registryID {
				continue
			}
			envs := make([]int64, 0, len(reg.RegistryAccesses))
			for k := range reg.RegistryAccesses {
				if n, err := strconv.ParseInt(k, 10, 64); err == nil && (endpointID == 0 || n == endpointID) {
					envs = append(envs, n)
				}
			}
			sort.Slice(envs, func(i, j int) bool { return envs[i] < envs[j] })
			for _, env := range envs {
				policies := reg.RegistryAccesses[strconv.FormatInt(env, 10)]
				rid, eid := reg.ID, env
				label := fmt.Sprintf("%s on environment %d", reg.Name, env)
				out = append(out, fwAccessListItems(fwKeySet(policies.UserAccessPolicies), fwKeySet(policies.TeamAccessPolicies), label, func(typ string, id int64) map[string]any {
					return map[string]any{"registry_id": rid, "endpoint_id": eid, "principal_type": typ, "principal_id": id}
				})...)
			}
		}
		return out
	},
})
