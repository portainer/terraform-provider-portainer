package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var newStackConversionDataSource = newModelDataSource("stack_conversion", dsStackConversionSchema, dsStackConversionRead)

func dsStackConversionSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Description: "Identifier of the resource.", Computed: true},
			"files":         schema.MapAttribute{ElementType: types.StringType, Computed: true, Description: "The converted files, keyed by file name."},
			"namespace":     schema.StringAttribute{Optional: true, Description: "Namespace to generate the Kubernetes resources into."},
			"stack_id":      schema.Int64Attribute{Required: true, Description: "Identifier of the Compose stack to convert."},
			"target_format": schema.StringAttribute{Required: true, Description: "What to convert to: `kubernetes` for manifests or `helm` for a Helm chart.", Validators: []validator.String{dkStringInSlice("kubernetes", "helm")}},
		},
	}
}

type dsStackConversionModel struct {
	ID           types.String      `tfsdk:"id"`
	Files        map[string]string `tfsdk:"files"`
	Namespace    types.String      `tfsdk:"namespace"`
	StackID      types.Int64       `tfsdk:"stack_id"`
	TargetFormat types.String      `tfsdk:"target_format"`
}

func dsStackConversionRead(ctx context.Context, client *APIClient, m *dsStackConversionModel) error {
	stackID := m.StackID.ValueInt64()
	targetFormat := m.TargetFormat.ValueString()

	payload := map[string]interface{}{"targetFormat": targetFormat}
	if v := m.Namespace.ValueString(); v != "" {
		payload["namespace"] = v
	}

	var response struct {
		Files map[string]string `json:"files"`
	}
	convertURL := fmt.Sprintf("%s/stacks/%d/convert", client.Endpoint, stackID)
	if err := doJSON(ctx, client, http.MethodPost, convertURL, payload, &response); err != nil {
		return fmt.Errorf("failed to convert stack %d to %s: %w", stackID, targetFormat, err)
	}

	m.Files = response.Files
	if m.Files == nil {
		m.Files = map[string]string{}
	}
	m.ID = idValue(fmt.Sprintf("portainer-stack-conversion-%d-%s", stackID, targetFormat))
	return nil
}
