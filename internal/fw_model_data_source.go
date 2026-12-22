package internal

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// modelDataSource is a read-only data source whose state is the typed model
// M (a struct with `tfsdk` tags covering every attribute of the schema): Read
// loads M from the configuration, hands it to read to fill in the computed
// attributes, and stores it. A returned error is reported with its whole
// text as the summary, as SDKv2's diag.FromErr did.
type modelDataSource[M any] struct {
	typeName string // without the provider prefix: "kubernetes_nodes"
	schema   func() schema.Schema
	read     func(ctx context.Context, client *APIClient, m *M) error
	// timeout bounds Read when set (SDKv2 gave every read 20 minutes).
	timeout time.Duration
	client  *APIClient
}

var _ datasource.DataSourceWithConfigure = (*modelDataSource[struct{}])(nil)

func (s *modelDataSource[M]) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + s.typeName
}

func (s *modelDataSource[M]) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = s.schema()
}

func (s *modelDataSource[M]) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	s.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (s *modelDataSource[M]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m M
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if s.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}
	if err := s.read(ctx, s.client, &m); err != nil {
		resp.Diagnostics.AddError(err.Error(), "")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// newModelDataSource returns the constructor of the data source
// portainer_<typeName> over the model M, with SDKv2's 20 minute read
// timeout (the Docker and stack data sources).
func newModelDataSource[M any](typeName string, s func(context.Context) schema.Schema, read func(ctx context.Context, client *APIClient, m *M) error) func() datasource.DataSource {
	return func() datasource.DataSource {
		return &modelDataSource[M]{
			typeName: typeName,
			schema:   func() schema.Schema { return s(context.Background()) },
			read:     read,
			timeout:  dkDefaultTimeout,
		}
	}
}

// idValue is a data source ID: null when empty, as SDKv2 stored no ID.
func idValue(id string) types.String {
	if id == "" {
		return types.StringNull()
	}
	return types.StringValue(id)
}
