package listtype

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/workitemtracking"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/tmeckel/azdo-cli/internal/iostreams"
	"github.com/tmeckel/azdo-cli/internal/mocks"
	"github.com/tmeckel/azdo-cli/internal/printer"
	"github.com/tmeckel/azdo-cli/internal/types"
)

type dependencies struct {
	cmd        *mocks.MockCmdContext
	clientFact *mocks.MockClientFactory
	wit        *mocks.MockWorkItemTrackingClient
	config     *mocks.MockConfig
	auth       *mocks.MockAuthConfig
	stdout     *bytes.Buffer
}

func newDependencies(t *testing.T, organization string) *dependencies {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	ios, _, out, _ := iostreams.Test()

	deps := &dependencies{
		cmd:        mocks.NewMockCmdContext(ctrl),
		clientFact: mocks.NewMockClientFactory(ctrl),
		wit:        mocks.NewMockWorkItemTrackingClient(ctrl),
		config:     mocks.NewMockConfig(ctrl),
		auth:       mocks.NewMockAuthConfig(ctrl),
		stdout:     out,
	}

	deps.cmd.EXPECT().IOStreams().Return(ios, nil).AnyTimes()
	deps.cmd.EXPECT().Context().Return(context.Background()).AnyTimes()
	deps.cmd.EXPECT().ClientFactory().Return(deps.clientFact).AnyTimes()
	deps.cmd.EXPECT().Config().Return(deps.config, nil).AnyTimes()
	deps.config.EXPECT().Authentication().Return(deps.auth).AnyTimes()
	deps.cmd.EXPECT().Printer("list").Return(mustListPrinter(t, out), nil).AnyTimes()
	if organization != "" {
		deps.clientFact.EXPECT().WorkItemTracking(gomock.Any(), organization).Return(deps.wit, nil).AnyTimes()
	}

	return deps
}

func (d *dependencies) setupDefaultOrg(org string) {
	d.auth.EXPECT().GetDefaultOrganization().Return(org, nil).AnyTimes()
}

func (d *dependencies) stubGetRelationTypes(relTypes []workitemtracking.WorkItemRelationType) {
	d.wit.EXPECT().GetRelationTypes(gomock.Any(), workitemtracking.GetRelationTypesArgs{}).Return(&relTypes, nil).AnyTimes()
}

func mustListPrinter(t *testing.T, w io.Writer) printer.Printer {
	t.Helper()
	tp, err := printer.NewListPrinter(w)
	require.NoError(t, err)
	return tp
}

type captureExporter struct {
	data any
}

func (c *captureExporter) Fields() []string { return nil }
func (c *captureExporter) Write(_ *iostreams.IOStreams, data any) error {
	c.data = data
	return nil
}

func relTypeWithAttrs(name, refName string, attrs map[string]any) workitemtracking.WorkItemRelationType {
	return workitemtracking.WorkItemRelationType{
		Name:          types.ToPtr(name),
		ReferenceName: types.ToPtr(refName),
		Attributes:    &attrs,
	}
}

func extractFieldValues(out, label string) []string {
	prefix := label + ":"
	var values []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, prefix) {
			values = append(values, strings.TrimSpace(strings.TrimPrefix(line, prefix)))
		}
	}
	return values
}

func TestNewCmd_listType(t *testing.T) {
	t.Parallel()

	cmd := NewCmd(nil)
	assert.Equal(t, "list-type [ORG:]PROJECT", cmd.Use)
	assert.Equal(t, []string{"lt", "list-types"}, cmd.Aliases)
	assert.NotNil(t, cmd.RunE)
	require.NoError(t, cmd.Args(cmd, []string{"Fabrikam"}))
	require.NoError(t, cmd.Args(cmd, []string{"myorg:Fabrikam"}))
	assert.Error(t, cmd.Args(cmd, []string{"Fabrikam", "Extra"}))
	assert.EqualError(t, cmd.Args(cmd, []string{}), "project argument required")

	for _, name := range []string{"max-items", "json", "jq", "template"} {
		assert.NotNil(t, cmd.Flags().Lookup(name), "flag %q must exist", name)
	}
}

func Test_runListType_projectScopeDefaultOrg(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "defaultorg")
	deps.setupDefaultOrg("defaultorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		relTypeWithAttrs("Parent", "System.LinkTypes.Hierarchy-Reverse", map[string]any{
			"enabled": true,
			"usage":   "workItemLink",
		}),
	})

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.NoError(t, err)
	assert.Equal(t, []string{"Parent"}, extractFieldValues(deps.stdout.String(), "NAME"))
}

func Test_runListType_explicitOrganizationProject(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		relTypeWithAttrs("Child", "System.LinkTypes.Hierarchy-Forward", map[string]any{
			"enabled": true,
			"usage":   "workItemLink",
		}),
	})

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "myorg:Fabrikam"})
	require.NoError(t, err)
	assert.Equal(t, []string{"Child"}, extractFieldValues(deps.stdout.String(), "NAME"))
}

func Test_runListType_invalidScopes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		scopeArg string
	}{
		{name: "empty scope", scopeArg: ""},
		{name: "legacy slash form", scopeArg: "myorg/Fabrikam"},
		{name: "org only without project", scopeArg: "myorg:"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps := newDependencies(t, "")
			deps.setupDefaultOrg("defaultorg")

			err := runListType(deps.cmd, &listTypeOptions{scopeArg: tt.scopeArg})
			require.Error(t, err)
		})
	}
}

func Test_runListType_basic(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		relTypeWithAttrs("Related", "System.LinkTypes.Related", map[string]any{"enabled": true, "usage": "workItemLink"}),
		relTypeWithAttrs("artifact", "System.ArtifactLink", map[string]any{"enabled": true, "usage": "resourceLink"}),
		relTypeWithAttrs("Child", "System.LinkTypes.Hierarchy-Forward", map[string]any{"enabled": true, "usage": "workItemLink"}),
	})

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.NoError(t, err)

	out := deps.stdout.String()
	for _, hdr := range []string{"NAME", "REFERENCE NAME", "ENABLED", "USAGE"} {
		assert.Contains(t, out, hdr)
	}
	assert.Equal(t, []string{"artifact", "Child", "Related"}, extractFieldValues(out, "NAME"))
	assert.Equal(t, []string{
		"System.ArtifactLink",
		"System.LinkTypes.Hierarchy-Forward",
		"System.LinkTypes.Related",
	}, extractFieldValues(out, "REFERENCE NAME"))
}

func Test_runListType_maxItems(t *testing.T) {
	t.Parallel()

	relTypes := make([]workitemtracking.WorkItemRelationType, 0, 10)
	for i := 9; i >= 0; i-- {
		name := fmt.Sprintf("type-%02d", i)
		relTypes = append(relTypes, relTypeWithAttrs(name, "ref."+name, map[string]any{"enabled": true}))
	}

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes(relTypes)

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam", maxItems: 3})
	require.NoError(t, err)
	assert.Equal(t, []string{"type-00", "type-01", "type-02"}, extractFieldValues(deps.stdout.String(), "NAME"))
}

func Test_runListType_maxItemsZeroOrNegative(t *testing.T) {
	t.Parallel()

	for _, maxItems := range []int{0, -1} {
		t.Run(fmt.Sprintf("maxItems=%d", maxItems), func(t *testing.T) {
			t.Parallel()

			deps := newDependencies(t, "myorg")
			deps.setupDefaultOrg("myorg")
			deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
				relTypeWithAttrs("b", "ref.b", nil),
				relTypeWithAttrs("a", "ref.a", nil),
				relTypeWithAttrs("c", "ref.c", nil),
			})

			err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam", maxItems: maxItems})
			require.NoError(t, err)
			assert.Equal(t, []string{"a", "b", "c"}, extractFieldValues(deps.stdout.String(), "NAME"))
		})
	}
}

func Test_runListType_JSON(t *testing.T) {
	t.Parallel()

	links := map[string]any{"self": map[string]any{"href": "https://example.com/rel"}}
	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		{
			Name:          types.ToPtr("Related"),
			ReferenceName: types.ToPtr("System.LinkTypes.Related"),
			Url:           types.ToPtr("https://example.com/related"),
			Links:         links,
			Attributes: &map[string]any{
				"enabled":         true,
				"usage":           "workItemLink",
				"isDirectory":     false,
				"resourceSubType": "custom",
				"extra":           42,
			},
		},
		relTypeWithAttrs("Artifact", "System.ArtifactLink", map[string]any{"enabled": false, "usage": "resourceLink"}),
		relTypeWithAttrs("Child", "System.LinkTypes.Hierarchy-Forward", map[string]any{"enabled": true}),
	})

	exporter := &captureExporter{}
	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam", exporter: exporter})
	require.NoError(t, err)

	views, ok := exporter.data.([]relationTypeView)
	require.True(t, ok)
	require.Len(t, views, 3)

	// JSON output preserves unsorted SDK order.
	assert.Equal(t, "Related", types.GetValue(views[0].Name, ""))
	assert.Equal(t, "Artifact", types.GetValue(views[1].Name, ""))
	assert.Equal(t, "Child", types.GetValue(views[2].Name, ""))

	assert.Equal(t, "System.LinkTypes.Related", types.GetValue(views[0].ReferenceName, ""))
	assert.Equal(t, "true", types.GetValue(views[0].Enabled, ""))
	assert.Equal(t, "workItemLink", types.GetValue(views[0].Usage, ""))
	assert.Equal(t, "false", types.GetValue(views[0].IsDirectory, ""))
	assert.Equal(t, "custom", types.GetValue(views[0].ResourceSubType, ""))
	assert.Equal(t, "https://example.com/related", types.GetValue(views[0].Url, ""))
	assert.Equal(t, links, views[0].Links)
	require.NotNil(t, views[0].Attributes)
	assert.Equal(t, 42, (*views[0].Attributes)["extra"])
}

func Test_runListType_JSON_omitsAbsentAttributes(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		relTypeWithAttrs("OnlyEnabled", "ref.only", map[string]any{"enabled": true}),
	})

	exporter := &captureExporter{}
	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam", exporter: exporter})
	require.NoError(t, err)

	views, ok := exporter.data.([]relationTypeView)
	require.True(t, ok)
	require.Len(t, views, 1)
	assert.Equal(t, "true", types.GetValue(views[0].Enabled, ""))
	assert.Nil(t, views[0].Usage)
	assert.Nil(t, views[0].IsDirectory)
	assert.Nil(t, views[0].ResourceSubType)
}

func Test_runListType_tableAttributes(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		relTypeWithAttrs("Alpha", "ref.alpha", map[string]any{"enabled": true, "usage": "workItemLink"}),
		relTypeWithAttrs("Beta", "ref.beta", map[string]any{"enabled": false, "usage": "resourceLink"}),
	})

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.NoError(t, err)

	out := deps.stdout.String()
	assert.Equal(t, []string{"true", "false"}, extractFieldValues(out, "ENABLED"))
	assert.Equal(t, []string{"workItemLink", "resourceLink"}, extractFieldValues(out, "USAGE"))
}

func Test_runListType_APIError(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.wit.EXPECT().GetRelationTypes(gomock.Any(), workitemtracking.GetRelationTypesArgs{}).Return(nil, errors.New("boom"))

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get relation types")
	assert.Contains(t, err.Error(), "boom")
}

func Test_runListType_nilAttributes(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.stubGetRelationTypes([]workitemtracking.WorkItemRelationType{
		{
			Name:          types.ToPtr("NoAttrs"),
			ReferenceName: types.ToPtr("ref.noattrs"),
			Attributes:    nil,
		},
	})

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.NoError(t, err)

	out := deps.stdout.String()
	assert.Equal(t, []string{"NoAttrs"}, extractFieldValues(out, "NAME"))
	assert.Equal(t, []string{""}, extractFieldValues(out, "ENABLED"))
	assert.Equal(t, []string{""}, extractFieldValues(out, "USAGE"))
}

func Test_runListType_nilResponse(t *testing.T) {
	t.Parallel()

	deps := newDependencies(t, "myorg")
	deps.setupDefaultOrg("myorg")
	deps.wit.EXPECT().GetRelationTypes(gomock.Any(), workitemtracking.GetRelationTypesArgs{}).Return(nil, nil)

	err := runListType(deps.cmd, &listTypeOptions{scopeArg: "Fabrikam"})
	require.NoError(t, err)
	assert.Empty(t, deps.stdout.String())
}
