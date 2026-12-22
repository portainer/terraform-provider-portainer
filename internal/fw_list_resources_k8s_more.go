package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Resource identity and list resources (`terraform query`) of the
// Kubernetes resources that are not defined by a manifest: namespaces, Helm
// releases, Ingresses, Gateways and HTTPRoutes, persistent volumes, scoped
// kubeconfigs, and the per-environment and per-namespace settings (pod
// security rule, ingress controllers).
//
// The identity of each is the parts of its import ID, in the same order and
// under the names of the matching arguments ({ environment_id, namespace,
// name } for "<environment_id>:<namespace>:<name>"). An import by identity
// joins them into the import ID and runs the usual importer, so it yields
// the same state as an import by ID.
//
// The pod security rule and the ingress controllers of an environment or a
// namespace are settings every environment or namespace has exactly one of:
// they get an identity but no list resource.

// k8sPartsIdentity is the identity of a resource whose ID is ":"-separated
// parts, one identity attribute per part, in order.
type k8sPartsIdentity struct{ def dkIdentityDef }

func newK8sPartsIdentity(attrs ...dkIdentityAttr) *k8sPartsIdentity {
	return &k8sPartsIdentity{def: dkIdentityDef{attrs: attrs}}
}

func (k *k8sPartsIdentity) schema(resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = k.def.schema()
}

// parse splits a resource ID into the identity values: int64 for numbers,
// string otherwise. ok is false when the ID does not have that form.
func (k *k8sPartsIdentity) parse(id string) (map[string]any, bool) {
	parts := strings.SplitN(id, ":", len(k.def.attrs))
	if len(parts) != len(k.def.attrs) {
		return nil, false
	}
	values := make(map[string]any, len(parts))
	for i, a := range k.def.attrs {
		if parts[i] == "" {
			return nil, false
		}
		if !a.number {
			values[a.name] = parts[i]
			continue
		}
		n, err := strconv.ParseInt(parts[i], 10, 64)
		if err != nil {
			return nil, false
		}
		values[a.name] = n
	}
	return values, true
}

// setID stores the identity of resource ID id. An ID that does not parse
// leaves it alone (Read and the importer report that ID).
func (k *k8sPartsIdentity) setID(ctx context.Context, id string, identity *tfsdk.ResourceIdentity, diags *diag.Diagnostics) {
	if identity == nil {
		return
	}
	values, ok := k.parse(id)
	if !ok {
		return
	}
	k.def.set(ctx, values, identity, diags)
}

// setFromState stores the identity of the id attribute of st. Read calls it
// with the prior state before anything else: state written before v3.2.0
// has no identity, and the framework rejects a Read that leaves it null.
func (k *k8sPartsIdentity) setFromState(ctx context.Context, st tfsdk.State, identity *tfsdk.ResourceIdentity, diags *diag.Diagnostics) {
	if identity == nil || st.Raw.IsNull() {
		return
	}
	var id types.String
	diags.Append(st.GetAttribute(ctx, path.Root("id"), &id)...)
	k.setID(ctx, id.ValueString(), identity, diags)
}

// importID is the import ID of an import: the ID string, or the parts of
// the identity of an import block with `identity` joined into one.
func (k *k8sPartsIdentity) importID(ctx context.Context, req resource.ImportStateRequest, diags *diag.Diagnostics) string {
	if req.ID != "" || req.Identity == nil {
		return req.ID
	}
	values := k.def.read(ctx, req.Identity, diags)
	parts := make([]string, len(k.def.attrs))
	for i, a := range k.def.attrs {
		parts[i] = fmt.Sprint(values[a.name])
	}
	return strings.Join(parts, ":")
}

const k8sEnvironmentIdentityDescription = "Identifier of the Portainer Kubernetes environment, the resource's environment_id."

var k8sEnvironmentIdentityAttr = dkIdentityAttr{name: "environment_id", number: true, description: k8sEnvironmentIdentityDescription}

func k8sNamespaceIdentityAttr(what string) dkIdentityAttr {
	return dkIdentityAttr{name: "namespace", description: "Kubernetes namespace of the " + what + ", the resource's namespace."}
}

func k8sNameIdentityAttr(what string) dkIdentityAttr {
	return dkIdentityAttr{name: "name", description: "Name of the " + what + ", the resource's name."}
}

var (
	kubernetesNamespaceIdentity = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNameIdentityAttr("Kubernetes namespace"))
	kubernetesHelmIdentity      = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNamespaceIdentityAttr("Helm release"), k8sNameIdentityAttr("Helm release"))
	kubernetesIngressIdentity   = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNamespaceIdentityAttr("Ingress"), k8sNameIdentityAttr("Ingress"))
	kubernetesGatewayIdentity   = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNamespaceIdentityAttr("Gateway"), k8sNameIdentityAttr("Gateway"))
	kubernetesHTTPRouteIdentity = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNamespaceIdentityAttr("HTTPRoute"), k8sNameIdentityAttr("HTTPRoute"))
	kubernetesPVIdentity        = newK8sPartsIdentity(k8sEnvironmentIdentityAttr, k8sNameIdentityAttr("PersistentVolume"))

	kubernetesScopedKubeconfigIdentity = newK8sPartsIdentity(k8sEnvironmentIdentityAttr,
		dkIdentityAttr{name: "scoped_kubeconfig_id", number: true, description: "Portainer identifier of the scoped kubeconfig, the resource's scoped_kubeconfig_id."})
	kubernetesPodSecurityRuleIdentity = newK8sPartsIdentity(
		dkIdentityAttr{name: "endpoint_id", number: true, description: "Identifier of the Portainer Kubernetes environment the rule applies to, the resource's endpoint_id and id."})
	kubernetesIngressControllersIdentity = newK8sPartsIdentity(
		dkIdentityAttr{name: "environment_id", number: true, description: "Identifier of the Portainer Kubernetes environment, the resource's environment_id and id."})
	kubernetesNamespaceIngressControllersIdentity = newK8sPartsIdentity(k8sEnvironmentIdentityAttr,
		dkIdentityAttr{name: "namespace", description: "Kubernetes namespace whose ingress controllers are configured, the resource's namespace."})
)

// IdentitySchema of the resources.

func (r *kubernetesNamespaceResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesNamespaceIdentity.schema(resp)
}

func (r *kubernetesHelmResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesHelmIdentity.schema(resp)
}

func (r *kubernetesIngressResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesIngressIdentity.schema(resp)
}

func (r *kubernetesGatewayResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesGatewayIdentity.schema(resp)
}

func (r *kubernetesGatewayHTTPRouteResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesHTTPRouteIdentity.schema(resp)
}

func (r *kubernetesPersistentVolumeResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesPVIdentity.schema(resp)
}

func (r *kubernetesScopedKubeconfigResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesScopedKubeconfigIdentity.schema(resp)
}

func (r *kubernetesPodSecurityRuleResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesPodSecurityRuleIdentity.schema(resp)
}

func (r *kubernetesIngressControllersResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesIngressControllersIdentity.schema(resp)
}

func (r *kubernetesNamespaceIngressControllersResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	kubernetesNamespaceIngressControllersIdentity.schema(resp)
}

var (
	_ resource.ResourceWithIdentity = (*kubernetesNamespaceResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesHelmResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesIngressResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesGatewayResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesGatewayHTTPRouteResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesPersistentVolumeResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesScopedKubeconfigResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesPodSecurityRuleResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesIngressControllersResource)(nil)
	_ resource.ResourceWithIdentity = (*kubernetesNamespaceIngressControllersResource)(nil)
)

// k8sListPrivate is the private state the Read of a list result sees: that
// of a state just imported (no framework mark, the import mark set). What
// the Read stores in it is dropped, as a list result carries no private
// state.
type k8sListPrivate struct{}

func (k8sListPrivate) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	if key == k8sImportedKey {
		return []byte(`true`), nil
	}
	return nil, nil
}

func (k8sListPrivate) SetKey(context.Context, string, []byte) diag.Diagnostics { return nil }

// k8sPrivateReadResource is a resource whose Read takes the private state of
// the request and the response as arguments (readPrivate).
type k8sPrivateReadResource interface {
	resource.ResourceWithConfigure
	readPrivate(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse, prior k8sfwPrivateReader, private k8sfwPrivateWriter)
}

// k8sListReader reads a listed object as the Read that completes an import
// does, without the private state a list result cannot carry.
type k8sListReader struct{ k8sPrivateReadResource }

func (r k8sListReader) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.readPrivate(ctx, req, resp, k8sListPrivate{}, k8sListPrivate{})
}

// k8sIDListResource is the list resource of a resource with a
// k8sPartsIdentity: items lists the objects (applying the filters of the
// list configuration) with their resource ID; the full resource, when asked
// for, comes from the resource's Read after the values the importer sets
// (seed, and the schema defaults with importDefaults).
type k8sIDListResource struct {
	typeSuffix     string
	description    string
	identity       *k8sPartsIdentity
	newReader      func() resource.Resource
	importDefaults bool
	filters        map[string]listschema.Attribute
	items          func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem

	client *APIClient
}

var (
	_ list.ListResource              = (*k8sIDListResource)(nil)
	_ list.ListResourceWithConfigure = (*k8sIDListResource)(nil)
)

func newK8sIDList(def k8sIDListResource) func() list.ListResource {
	return func() list.ListResource {
		r := def
		return &r
	}
}

func (r *k8sIDListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.typeSuffix
}

func (r *k8sIDListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{Description: r.description, Attributes: r.filters}
}

func (r *k8sIDListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *k8sIDListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var diags diag.Diagnostics
	if r.client == nil {
		diags.AddError("Provider not configured", "The list resource needs a configured portainer provider.")
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}
	items := r.items(ctx, r.client, req.Config, &diags)
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	var (
		res      resource.Resource
		defaults map[string]any
	)
	if req.IncludeResource {
		res = r.newReader()
		if c, ok := res.(resource.ResourceWithConfigure); ok {
			var cresp resource.ConfigureResponse
			c.Configure(ctx, resource.ConfigureRequest{ProviderData: r.client}, &cresp)
			if cresp.Diagnostics.HasError() {
				stream.Results = list.ListResultsStreamDiagnostics(cresp.Diagnostics)
				return
			}
		}
		if r.importDefaults {
			defaults = k8sImportDefaultValues(ctx, res)
		}
	}

	stream.Results = func(push func(list.ListResult) bool) {
		for _, item := range items {
			result := req.NewListResult(ctx)
			result.DisplayName = item.name
			r.identity.setID(ctx, item.id, result.Identity, &result.Diagnostics)
			if res != nil && !result.Diagnostics.HasError() {
				seed := make(map[string]any, len(defaults)+len(item.seed))
				for k, v := range defaults {
					seed[k] = v
				}
				for k, v := range item.seed {
					seed[k] = v
				}
				item.seed = seed
				if !fwListReadResource(ctx, res, item, &result) {
					continue // gone between the listing and the read
				}
			}
			if !push(result) {
				return
			}
		}
	}
}

// k8sImportDefaultValues are the schema defaults k8sfwImportDefaults stores
// on import, by attribute name.
func k8sImportDefaultValues(ctx context.Context, res resource.Resource) map[string]any {
	out := map[string]any{}
	for name, a := range k8sfwSchemaOf(ctx, res).Attributes {
		if v := k8sfwDefault(ctx, a); v != nil {
			out[name] = v
		}
	}
	return out
}

// k8sListEnvironmentFilter is the required environment of a list.
func k8sListEnvironmentFilter() listschema.Int64Attribute {
	return listschema.Int64Attribute{
		Required:    true,
		Description: "Identifier of the Portainer Kubernetes environment to list the objects of.",
	}
}

// k8sListNamespaceFilter is the optional namespace of a list.
func k8sListNamespaceFilter() listschema.StringAttribute {
	return listschema.StringAttribute{
		Optional:    true,
		Description: "Only list the objects of this namespace. Unset lists every namespace.",
	}
}

func k8sNamespacedListFilters() map[string]listschema.Attribute {
	return map[string]listschema.Attribute{
		"environment_id": k8sListEnvironmentFilter(),
		"namespace":      k8sListNamespaceFilter(),
	}
}

// k8sListNamespaced is one namespaced object a list found.
type k8sListNamespaced struct{ namespace, name string }

// k8sNamespacedItems turns the objects of environment envID into list items
// with the ID "<environment_id>:<namespace>:<name>", sorted by ID.
func k8sNamespacedItems(envID int, objs []k8sListNamespaced, seed map[string]any) []fwIDListItem {
	out := make([]fwIDListItem, 0, len(objs))
	for _, o := range objs {
		if o.namespace == "" || o.name == "" {
			continue
		}
		out = append(out, fwIDListItem{
			id:   fmt.Sprintf("%d:%s:%s", envID, o.namespace, o.name),
			name: o.namespace + "/" + o.name,
			seed: seed,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// k8sPortainerNamespace is a namespace in GET /kubernetes/{id}/namespaces.
type k8sPortainerNamespace struct {
	Name     string `json:"Name"`
	IsSystem bool   `json:"IsSystem"`
}

func k8sListNamespaces(ctx context.Context, client *APIClient, envID int) ([]k8sPortainerNamespace, error) {
	var namespaces []k8sPortainerNamespace
	if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/namespaces", client.Endpoint, envID), nil, &namespaces); err != nil {
		return nil, fmt.Errorf("failed to list the namespaces of environment %d: %w", envID, err)
	}
	return namespaces, nil
}

var newKubernetesNamespaceListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_namespace",
	description: "Lists the Kubernetes namespaces of a Portainer environment. System namespaces (kube-system, ...) are left out unless include_system is set. " +
		"With include_resource a result holds what an import reads: annotations and the Business Edition quotas are not read back.",
	identity: kubernetesNamespaceIdentity,
	newReader: func() resource.Resource {
		return k8sListReader{newKubernetesNamespaceResource().(*kubernetesNamespaceResource)}
	},
	importDefaults: true,
	filters: map[string]listschema.Attribute{
		"environment_id": k8sListEnvironmentFilter(),
		"name": listschema.StringAttribute{
			Optional:    true,
			Description: "Only list the namespace with exactly this name.",
		},
		"include_system": listschema.BoolAttribute{
			Optional:    true,
			Description: "Also list the namespaces Portainer reports as system namespaces. Defaults to `false`.",
		},
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		name := fwListFilter(ctx, config, "name", diags)
		var includeSystem types.Bool
		diags.Append(config.GetAttribute(ctx, path.Root("include_system"), &includeSystem)...)
		if diags.HasError() {
			return nil
		}
		namespaces, err := k8sListNamespaces(ctx, client, envID)
		if err != nil {
			diags.AddError("Failed to list namespaces", err.Error())
			return nil
		}
		var out []fwIDListItem
		for _, ns := range namespaces {
			if ns.Name == "" || (name != "" && ns.Name != name) || (ns.IsSystem && !includeSystem.ValueBool()) {
				continue
			}
			out = append(out, fwIDListItem{id: fmt.Sprintf("%d:%s", envID, ns.Name), name: ns.Name})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
		return out
	},
})

// helmListRelease is a release in GET /endpoints/{id}/kubernetes/helm.
type helmListRelease struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

var newKubernetesHelmListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_helm",
	description: "Lists the Helm releases of a Portainer Kubernetes environment. " +
		"With include_resource a result holds what an import reads: chart, repo and values are not read back and must be configured.",
	identity:       kubernetesHelmIdentity,
	newReader:      newKubernetesHelmResource,
	importDefaults: true,
	filters:        k8sNamespacedListFilters(),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		namespace := fwListFilter(ctx, config, "namespace", diags)
		if diags.HasError() {
			return nil
		}
		u := fmt.Sprintf("%s/endpoints/%d/kubernetes/helm", client.Endpoint, envID)
		if namespace != "" {
			u += "?namespace=" + url.QueryEscape(namespace)
		}
		var releases []helmListRelease
		if err := doJSON(ctx, client, http.MethodGet, u, nil, &releases); err != nil {
			diags.AddError("Failed to list Helm releases", fmt.Sprintf("failed to list the Helm releases of environment %d: %s", envID, err))
			return nil
		}
		objs := make([]k8sListNamespaced, 0, len(releases))
		for _, rel := range releases {
			if namespace == "" || rel.Namespace == namespace {
				objs = append(objs, k8sListNamespaced{rel.Namespace, rel.Name})
			}
		}
		return k8sNamespacedItems(envID, objs, nil)
	},
})

var newKubernetesIngressesListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_ingresses",
	description: "Lists the Kubernetes Ingresses of a Portainer environment, through Portainer's Kubernetes API proxy. " +
		"With include_resource a result holds what an import reads from the Ingress.",
	identity: kubernetesIngressIdentity,
	newReader: func() resource.Resource {
		return k8sListReader{newKubernetesIngressResource().(*kubernetesIngressResource)}
	},
	filters: k8sNamespacedListFilters(),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		namespace := fwListFilter(ctx, config, "namespace", diags)
		if diags.HasError() {
			return nil
		}
		u := fmt.Sprintf("%s/endpoints/%d/kubernetes/apis/networking.k8s.io/v1/ingresses", client.Endpoint, envID)
		if namespace != "" {
			u = fmt.Sprintf("%s/endpoints/%d/kubernetes/apis/networking.k8s.io/v1/namespaces/%s/ingresses", client.Endpoint, envID, url.PathEscape(namespace))
		}
		var resp k8sManifestListResponse
		if err := doJSON(ctx, client, http.MethodGet, u, nil, &resp); err != nil {
			diags.AddError("Failed to list Ingresses", fmt.Sprintf("failed to list the Ingresses of environment %d: %s", envID, err))
			return nil
		}
		objs := make([]k8sListNamespaced, 0, len(resp.Items))
		for _, obj := range resp.Items {
			meta, _ := obj["metadata"].(map[string]interface{})
			ns, _ := meta["namespace"].(string)
			name, _ := meta["name"].(string)
			if k8sControlled(meta) || (namespace != "" && ns != namespace) {
				continue
			}
			objs = append(objs, k8sListNamespaced{ns, name})
		}
		return k8sNamespacedItems(envID, objs, nil)
	},
})

var newKubernetesGatewayListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_gateway",
	description: "Lists the Gateway API Gateways of a Portainer Kubernetes environment (Business Edition 3.0+). " +
		"With include_resource a result holds what an import reads, every annotation and label but Portainer's own included.",
	identity: kubernetesGatewayIdentity,
	newReader: func() resource.Resource {
		return k8sListReader{newKubernetesGatewayResource().(*kubernetesGatewayResource)}
	},
	filters: k8sNamespacedListFilters(),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		namespace := fwListFilter(ctx, config, "namespace", diags)
		if diags.HasError() {
			return nil
		}
		u := fmt.Sprintf("%s/kubernetes/%d/gateways", client.Endpoint, envID)
		if namespace != "" {
			u = gatewaysURL(client, envID, url.PathEscape(namespace))
		}
		var gateways []k8sGateway
		if err := doJSON(ctx, client, http.MethodGet, u, nil, &gateways); err != nil {
			err = explainUnsupported(ctx, client, err, "portainer_kubernetes_gateway", requiresBE30)
			diags.AddError("Failed to list Gateways", fmt.Sprintf("failed to list the Gateways of environment %d: %s", envID, err))
			return nil
		}
		objs := make([]k8sListNamespaced, 0, len(gateways))
		for _, gw := range gateways {
			if namespace == "" || gw.Namespace == namespace {
				objs = append(objs, k8sListNamespaced{gw.Namespace, gw.Name})
			}
		}
		return k8sNamespacedItems(envID, objs, nil)
	},
})

var newKubernetesGatewayHTTPRouteListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_gateway_http_route",
	description: "Lists the Gateway API HTTPRoutes of a Portainer Kubernetes environment (Business Edition 3.0+). " +
		"Without namespace every namespace of the environment is listed, one request per namespace. " +
		"With include_resource a result holds what an import reads.",
	identity: kubernetesHTTPRouteIdentity,
	newReader: func() resource.Resource {
		return k8sListReader{newKubernetesGatewayHTTPRouteResource().(*kubernetesGatewayHTTPRouteResource)}
	},
	filters: k8sNamespacedListFilters(),
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		namespace := fwListFilter(ctx, config, "namespace", diags)
		if diags.HasError() {
			return nil
		}
		namespaces := []string{namespace}
		if namespace == "" {
			all, err := k8sListNamespaces(ctx, client, envID)
			if err != nil {
				diags.AddError("Failed to list HTTPRoutes", err.Error())
				return nil
			}
			namespaces = namespaces[:0]
			for _, ns := range all {
				namespaces = append(namespaces, ns.Name)
			}
		}
		var objs []k8sListNamespaced
		for _, ns := range namespaces {
			var routes []k8sGatewayHTTPRoute
			if err := doJSON(ctx, client, http.MethodGet, gatewayHTTPRoutesURL(client, envID, url.PathEscape(ns)), nil, &routes); err != nil {
				err = explainUnsupported(ctx, client, err, "portainer_kubernetes_gateway_http_route", requiresBE30)
				diags.AddError("Failed to list HTTPRoutes", fmt.Sprintf("failed to list the HTTPRoutes of namespace %s in environment %d: %s", ns, envID, err))
				return nil
			}
			for _, rt := range routes {
				if rt.Namespace == "" {
					rt.Namespace = ns
				}
				if rt.Namespace == ns {
					objs = append(objs, k8sListNamespaced{rt.Namespace, rt.Name})
				}
			}
		}
		return k8sNamespacedItems(envID, objs, nil)
	},
})

var newKubernetesPersistentVolumeListResource = newK8sIDList(k8sIDListResource{
	typeSuffix:  "_kubernetes_persistent_volume",
	description: "Lists the PersistentVolumes of a Portainer Kubernetes environment. With include_resource a result holds what an import reads.",
	identity:    kubernetesPVIdentity,
	newReader:   newKubernetesPersistentVolumeResource,
	filters: map[string]listschema.Attribute{
		"environment_id": k8sListEnvironmentFilter(),
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		if diags.HasError() {
			return nil
		}
		var volumes []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		}
		if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/persistent_volumes", client.Endpoint, envID), nil, &volumes); err != nil {
			diags.AddError("Failed to list persistent volumes", fmt.Sprintf("failed to list the persistent volumes of environment %d: %s", envID, err))
			return nil
		}
		out := make([]fwIDListItem, 0, len(volumes))
		for _, pv := range volumes {
			name := pv.Metadata.Name
			if name == "" {
				continue
			}
			// As the importer sets them; Read takes them, not the ID.
			seed := map[string]any{"environment_id": int64(envID), "name": name}
			out = append(out, fwIDListItem{id: fmt.Sprintf("%d:%s", envID, name), name: name, seed: seed})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
		return out
	},
})

var newKubernetesScopedKubeconfigListResource = newK8sIDList(k8sIDListResource{
	typeSuffix: "_kubernetes_scoped_kubeconfig",
	description: "Lists the active scoped kubeconfigs of a Portainer Kubernetes environment (Business Edition). A user sees the ones they issued; an administrator sees every one. " +
		"The credential itself is returned only when it is issued: a result's kubeconfig is empty, as after an import.",
	identity: kubernetesScopedKubeconfigIdentity,
	newReader: func() resource.Resource {
		return k8sListReader{newKubernetesScopedKubeconfigResource().(*kubernetesScopedKubeconfigResource)}
	},
	filters: map[string]listschema.Attribute{
		"environment_id": k8sListEnvironmentFilter(),
	},
	items: func(ctx context.Context, client *APIClient, config tfsdk.Config, diags *diag.Diagnostics) []fwIDListItem {
		envID := int(fwListFilterInt64(ctx, config, "environment_id", diags))
		if diags.HasError() {
			return nil
		}
		var items []scopedKubeconfigStatus
		if err := doJSON(ctx, client, http.MethodGet, fmt.Sprintf("%s/kubernetes/%d/scoped_kubeconfig", client.Endpoint, envID), nil, &items); err != nil {
			err = explainUnsupported(ctx, client, err, "portainer_kubernetes_scoped_kubeconfig", requiresBE30)
			diags.AddError("Failed to list scoped kubeconfigs", fmt.Sprintf("failed to list the scoped kubeconfigs of environment %d: %s", envID, err))
			return nil
		}
		out := make([]fwIDListItem, 0, len(items))
		for _, kc := range items {
			// An expired or revoked kubeconfig no longer works; Read drops it.
			if !kc.Active || kc.ID == 0 {
				continue
			}
			display := fmt.Sprintf("scoped kubeconfig %d", kc.ID)
			if kc.Description != "" {
				display += " (" + kc.Description + ")"
			}
			// What the importer sets besides the ID.
			namespaces := types.ListNull(types.StringType)
			if len(kc.Namespaces) > 0 {
				namespaces = scopedKubeconfigStrings(ctx, kc.Namespaces)
			}
			seed := map[string]any{
				"environment_id": int64(envID),
				"namespaces":     attr.Value(namespaces),
				"expiry_seconds": int64(kc.ExpiresAt - kc.CreatedAt),
			}
			out = append(out, fwIDListItem{id: fmt.Sprintf("%d:%d", envID, kc.ID), name: display, seed: seed})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
		return out
	},
})
