package internal

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Resource identity (Terraform 1.12+) of the framework resources whose import
// ID is composite ("<credential id>:<cluster name>", "<group>:team:<id>",
// ...). As with the bag-backed Docker resources (fw_d_docker_identity.go), the
// identity has one attribute per part of the import ID, each required for
// import; an import by identity builds the import ID from it and runs the
// resource's usual importer, so both imports leave the same state.

// fwPartsIdentity is the composite identity of a framework resource.
type fwPartsIdentity struct {
	*dkIdentityDef
	// fromState reads the identity values from a state (int64 for numbers,
	// string otherwise); ok is false when a part is missing.
	fromState func(ctx context.Context, st tfsdk.State, diags *diag.Diagnostics) (values map[string]any, ok bool)
}

// setFromState stores the identity of st. Read calls it with the prior state
// before anything else (state written by v3.0.0 has no identity, and the
// framework rejects a Read that leaves it null); Create and Update with the
// state they leave.
func (def *fwPartsIdentity) setFromState(ctx context.Context, st tfsdk.State, identity *tfsdk.ResourceIdentity, diags *diag.Diagnostics) {
	if identity == nil || st.Raw.IsNull() {
		return
	}
	values, ok := def.fromState(ctx, st, diags)
	if !ok {
		return
	}
	def.set(ctx, values, identity, diags)
}

// importState imports by the import ID or, from an import block with
// `identity`, by the import ID the identity stands for; importID is the
// resource's importer of an import ID.
func (def *fwPartsIdentity) importState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, importID func(context.Context, resource.ImportStateRequest, *resource.ImportStateResponse)) {
	if req.ID == "" && req.Identity != nil && !req.Identity.Raw.IsNull() {
		values := def.read(ctx, req.Identity, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		id, err := def.importID(ctx, nil, values)
		if err != nil {
			resp.Diagnostics.AddError("Invalid resource identity", err.Error())
			return
		}
		req.ID = id
	}
	importID(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		def.setFromState(ctx, resp.State, resp.Identity, &resp.Diagnostics)
	}
}

// fwStateString reads a string attribute of a state ("" when null).
func fwStateString(ctx context.Context, st tfsdk.State, name string, diags *diag.Diagnostics) string {
	var v types.String
	diags.Append(st.GetAttribute(ctx, path.Root(name), &v)...)
	return v.ValueString()
}

// fwStateInt64 reads a number attribute of a state (0 when null).
func fwStateInt64(ctx context.Context, st tfsdk.State, name string, diags *diag.Diagnostics) int64 {
	var v types.Int64
	diags.Append(st.GetAttribute(ctx, path.Root(name), &v)...)
	return v.ValueInt64()
}

// fwIDPartsIdentity is a composite identity read from the parts of the id
// attribute: parts splits it (nil when it does not parse).
func fwIDPartsIdentity(attrs []dkIdentityAttr, format string, parts func(id string) map[string]any) *fwPartsIdentity {
	return &fwPartsIdentity{
		dkIdentityDef: &dkIdentityDef{
			attrs: attrs,
			importID: func(_ context.Context, _ *APIClient, v map[string]any) (string, error) {
				args := make([]any, 0, len(attrs))
				for _, a := range attrs {
					args = append(args, v[a.name])
				}
				return fmt.Sprintf(format, args...), nil
			},
		},
		fromState: func(ctx context.Context, st tfsdk.State, diags *diag.Diagnostics) (map[string]any, bool) {
			values := parts(fwStateString(ctx, st, "id", diags))
			return values, values != nil
		},
	}
}

// fwAccessPrincipalAttrs are the identity attributes naming the team or user
// of an access entry.
var fwAccessPrincipalAttrs = []dkIdentityAttr{
	{name: "principal_type", description: "Kind of principal granted access: team or user."},
	{name: "principal_id", number: true, description: "Numeric ID of the team or user, the resource's team_id or user_id."},
}

// fwParseInt64s parses every string of raw as a number.
func fwParseInt64s(raw ...string) ([]int64, bool) {
	out := make([]int64, 0, len(raw))
	for _, s := range raw {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// omniClusterIdentity is { credential_id, name }, imported as
// "<credential id>:<cluster name>".
var omniClusterIdentity = fwIDPartsIdentity([]dkIdentityAttr{
	{name: "credential_id", number: true, description: "ID of the Omni cloud credential, the resource's credential_id."},
	{name: "name", description: "Name of the Omni cluster, the resource's name."},
}, "%d:%s", func(id string) map[string]any {
	credentialID, name, err := omniClusterParts(id)
	if err != nil || name == "" {
		return nil
	}
	return map[string]any{"credential_id": int64(credentialID), "name": name}
})

// endpointGroupAccessIdentity is { endpoint_group_id, principal_type,
// principal_id }, imported as "<endpoint_group_id>:<team|user>:<id>".
var endpointGroupAccessIdentity = fwIDPartsIdentity(append([]dkIdentityAttr{
	{name: "endpoint_group_id", number: true, description: "Numeric ID of the environment (endpoint) group, the resource's endpoint_group_id."},
}, fwAccessPrincipalAttrs...), "%d:%s:%d", func(id string) map[string]any {
	parts, err := importIDPartsCompat(id, "/", 3, "")
	if err != nil {
		return nil
	}
	ids, ok := fwParseInt64s(parts[0], parts[2])
	if !ok || (parts[1] != "team" && parts[1] != "user") {
		return nil
	}
	return map[string]any{"endpoint_group_id": ids[0], "principal_type": parts[1], "principal_id": ids[1]}
})

// registryAccessIdentity is { registry_id, endpoint_id, principal_type,
// principal_id }, imported as "<registry_id>:<endpoint_id>:<team|user>:<id>".
var registryAccessIdentity = fwIDPartsIdentity(append([]dkIdentityAttr{
	{name: "registry_id", number: true, description: "Numeric ID of the registry, the resource's registry_id."},
	{name: "endpoint_id", number: true, description: dkEndpointIdentityDescription},
}, fwAccessPrincipalAttrs...), "%d:%d:%s:%d", func(id string) map[string]any {
	parts, err := importIDPartsCompat(id, "/", 4, "")
	if err != nil {
		return nil
	}
	ids, ok := fwParseInt64s(parts[0], parts[1], parts[3])
	if !ok || (parts[2] != "team" && parts[2] != "user") {
		return nil
	}
	return map[string]any{"registry_id": ids[0], "endpoint_id": ids[1], "principal_type": parts[2], "principal_id": ids[2]}
})

// helmUserRepositoryIdentity is { user_id, id }, imported as
// "<user_id>:<id>". The repository ID alone, the import ID before v3.2.0,
// leaves Read without the user whose repositories it has to list.
var helmUserRepositoryIdentity = &fwPartsIdentity{
	dkIdentityDef: &dkIdentityDef{
		attrs: []dkIdentityAttr{
			{name: "user_id", number: true, description: "Numeric ID of the user owning the repository, the resource's user_id."},
			{name: "id", description: "Numeric ID of the Helm repository, the resource's id attribute."},
		},
		importID: func(_ context.Context, _ *APIClient, v map[string]any) (string, error) {
			return fmt.Sprintf("%d:%s", v["user_id"], v["id"]), nil
		},
	},
	fromState: func(ctx context.Context, st tfsdk.State, diags *diag.Diagnostics) (map[string]any, bool) {
		id, userID := fwStateString(ctx, st, "id", diags), fwStateInt64(ctx, st, "user_id", diags)
		if id == "" || userID == 0 {
			return nil, false
		}
		return map[string]any{"user_id": userID, "id": id}, true
	},
}
