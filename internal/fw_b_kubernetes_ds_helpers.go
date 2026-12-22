package internal

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The read-only Kubernetes data sources (portainer_kubernetes_*), served by
// the plugin framework. They only read: arguments in, API calls, computed
// values out. Each one is a modelDataSource over a typed model; the read
// functions keep the API calls, the values written to state and the IDs
// exactly what v3.0.0 produced (TestKubernetesDataSources_SameStateAsV300):
// computed lists and maps are stored empty rather than null, and optional
// arguments SDKv2 defaulted are stored with that default.

// newK8sDataSource builds the data source portainer_<typeName> over the model
// M. The schema's computed "id" is added here.
func newK8sDataSource[M any](typeName string, s schema.Schema, read func(ctx context.Context, client *APIClient, m *M) error) datasource.DataSource {
	if _, ok := s.Attributes["id"]; !ok {
		s.Attributes["id"] = schema.StringAttribute{Description: "Identifier of the resource.", Computed: true}
	}
	return &modelDataSource[M]{typeName: typeName, schema: func() schema.Schema { return s }, read: read}
}

// k8sDSDefaultFalse stores false for an optional bool SDKv2 defaulted to
// false (k8sDSOptionalBoolDefault) when the configuration leaves it out.
func k8sDSDefaultFalse(v *types.Bool) {
	if v.IsNull() || v.IsUnknown() {
		*v = types.BoolValue(false)
	}
}

// kubernetesListQuery is the label and field selector query string shared
// by the Kubernetes list endpoints ("" when there is nothing to send).
func kubernetesListQuery(labelSelector, fieldSelector types.String, extra map[string]string) string {
	q := url.Values{}
	if v := labelSelector.ValueString(); v != "" {
		q.Set("labelSelector", v)
	}
	if v := fieldSelector.ValueString(); v != "" {
		q.Set("fieldSelector", v)
	}
	for k, v := range extra {
		if v != "" {
			q.Set(k, v)
		}
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

// k8sDSList is a non-nil list the API may leave out: a computed list is
// stored empty, never null.
func k8sDSList[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

// k8sDSStringMapOf is a non-nil map the API may leave out: a computed map is
// stored empty, never null.
func k8sDSStringMapOf(v map[string]string) map[string]string {
	if v == nil {
		return map[string]string{}
	}
	return v
}

// Schema shorthands. Nested object fields of a computed list keep their
// SDKv2 description next to them (k8sDSField.desc): Terraform protocol 5
// has no place for it, as it had none under SDKv2 either.

// k8sDSField is one field of a computed list's object.
type k8sDSField struct {
	name string
	typ  attr.Type
	desc string
}

func k8sDSObject(fields ...k8sDSField) types.ObjectType {
	attrs := make(map[string]attr.Type, len(fields))
	for _, f := range fields {
		_ = f.desc
		attrs[f.name] = f.typ
	}
	return types.ObjectType{AttrTypes: attrs}
}

// k8sDSObjectList is a computed list of objects, an attribute as SDKv2
// served a computed TypeList of *schema.Resource.
func k8sDSObjectList(desc string, fields ...k8sDSField) schema.ListAttribute {
	return schema.ListAttribute{Computed: true, Description: desc, ElementType: k8sDSObject(fields...)}
}

var (
	k8sDSStringList = types.ListType{ElemType: types.StringType}
	k8sDSStringMap  = types.MapType{ElemType: types.StringType}
	k8sDSIntMap     = types.MapType{ElemType: types.Int64Type}
)

func k8sDSComputedString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: desc}
}

func k8sDSComputedInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{Computed: true, Description: desc}
}

func k8sDSComputedFloat(desc string) schema.Float64Attribute {
	return schema.Float64Attribute{Computed: true, Description: desc}
}

func k8sDSComputedBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{Computed: true, Description: desc}
}

func k8sDSComputedStringList(desc string) schema.ListAttribute {
	return schema.ListAttribute{Computed: true, Description: desc, ElementType: types.StringType}
}

func k8sDSComputedStringMap(desc string) schema.MapAttribute {
	return schema.MapAttribute{Computed: true, Description: desc, ElementType: types.StringType}
}

func k8sDSRequiredInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{Required: true, Description: desc}
}

func k8sDSRequiredString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Required: true, Description: desc}
}

func k8sDSOptionalString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Optional: true, Description: desc}
}

// k8sDSOptionalBoolDefault is an optional bool SDKv2 defaulted (to false in
// every data source here); see k8sDSDefaultFalse.
func k8sDSOptionalBoolDefault(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Description: desc}
}
