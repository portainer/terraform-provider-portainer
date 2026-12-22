package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func newKubernetesPodLogsDataSource() datasource.DataSource {
	return newK8sDataSource("kubernetes_pod_logs", schema.Schema{
		Attributes: map[string]schema.Attribute{
			"environment_id": k8sDSRequiredInt("Environment (endpoint) identifier of the Kubernetes environment the pod runs in."),
			"namespace":      k8sDSRequiredString("Namespace the pod lives in."),
			"pod_name":       k8sDSRequiredString("Name of the pod to read logs from."),
			"container":      k8sDSOptionalString("Container to read logs from. Required when the pod runs more than one container."),
			"tail_lines": schema.Int64Attribute{
				Optional:    true,
				Validators:  []validator.Int64{int64validator.AtLeast(1)},
				Description: "Number of lines to return from the end of the log. Leave unset to return the whole available log, which can be large.",
			},
			"since_seconds": schema.Int64Attribute{
				Optional:    true,
				Validators:  []validator.Int64{int64validator.AtLeast(1)},
				Description: "Only return log lines newer than this many seconds.",
			},
			"timestamps": k8sDSOptionalBoolDefault("Whether to prefix every line with an RFC3339 timestamp."),
			"previous":   k8sDSOptionalBoolDefault("Whether to read the log of the previous terminated instance of the container, which is how a crash-looping container's last output is retrieved."),
			// Computed attributes
			"logs":       k8sDSComputedString("Log output returned by the pod, as plain text."),
			"line_count": k8sDSComputedInt("Number of non-empty lines in `logs`."),
		},
	}, kubernetesPodLogsRead)
}

type kubernetesPodLogsDSModel struct {
	ID            types.String `tfsdk:"id"`
	EnvironmentID types.Int64  `tfsdk:"environment_id"`
	Namespace     types.String `tfsdk:"namespace"`
	PodName       types.String `tfsdk:"pod_name"`
	Container     types.String `tfsdk:"container"`
	TailLines     types.Int64  `tfsdk:"tail_lines"`
	SinceSeconds  types.Int64  `tfsdk:"since_seconds"`
	Timestamps    types.Bool   `tfsdk:"timestamps"`
	Previous      types.Bool   `tfsdk:"previous"`
	Logs          types.String `tfsdk:"logs"`
	LineCount     types.Int64  `tfsdk:"line_count"`
}

func kubernetesPodLogsRead(ctx context.Context, client *APIClient, m *kubernetesPodLogsDSModel) error {
	k8sDSDefaultFalse(&m.Timestamps)
	k8sDSDefaultFalse(&m.Previous)
	envID := m.EnvironmentID.ValueInt64()
	namespace := m.Namespace.ValueString()
	podName := m.PodName.ValueString()

	// The `follow` parameter is deliberately not exposed: it keeps the response
	// open until the client disconnects, which would hang a plan or apply.
	q := url.Values{}
	if v := m.Container.ValueString(); v != "" {
		q.Set("container", v)
	}
	if v := m.TailLines.ValueInt64(); v != 0 {
		q.Set("tailLines", strconv.FormatInt(v, 10))
	}
	if v := m.SinceSeconds.ValueInt64(); v != 0 {
		q.Set("sinceSeconds", strconv.FormatInt(v, 10))
	}
	if m.Timestamps.ValueBool() {
		q.Set("timestamps", "true")
	}
	if m.Previous.ValueBool() {
		q.Set("previous", "true")
	}

	logURL := fmt.Sprintf("%s/kubernetes/%d/namespaces/%s/pods/%s/log", client.Endpoint, envID, namespace, podName)
	if len(q) > 0 {
		logURL += "?" + q.Encode()
	}

	// The endpoint answers text/plain, so this goes through the raw byte helper
	// rather than doJSON.
	body, status, err := apiGETWithCodeCtx(ctx, logURL, client.APIKey, client)
	if err != nil {
		return fmt.Errorf("failed to read logs of pod %q in namespace %q: %w", podName, namespace, err)
	}
	if status >= http.StatusBadRequest {
		return fmt.Errorf("failed to read logs of pod %q in namespace %q: status %d: %s", podName, namespace, status, strings.TrimSpace(string(body)))
	}

	logs := string(body)
	lineCount := 0
	for _, line := range strings.Split(logs, "\n") {
		if strings.TrimSpace(line) != "" {
			lineCount++
		}
	}

	m.Logs = types.StringValue(logs)
	m.LineCount = types.Int64Value(int64(lineCount))
	m.ID = types.StringValue(fmt.Sprintf("%d/%s/%s/log", envID, namespace, podName))
	return nil
}
