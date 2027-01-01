package listtype

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/workitemtracking"
	"github.com/spf13/cobra"

	"github.com/tmeckel/azdo-cli/internal/cmd/util"
	"github.com/tmeckel/azdo-cli/internal/types"
)

type listTypeOptions struct {
	scopeArg string
	maxItems int
	exporter util.Exporter
}

type relationTypeView struct {
	Name            *string         `json:"name,omitempty"`
	ReferenceName   *string         `json:"referenceName,omitempty"`
	Enabled         *string         `json:"enabled,omitempty"`
	Usage           *string         `json:"usage,omitempty"`
	IsDirectory     *string         `json:"isDirectory,omitempty"`
	ResourceSubType *string         `json:"resourceSubType,omitempty"`
	Attributes      *map[string]any `json:"attributes,omitempty"`
	Url             *string         `json:"url,omitempty"`
	Links           any             `json:"_links,omitempty"`
}

func NewCmd(ctx util.CmdContext) *cobra.Command {
	opts := &listTypeOptions{}

	cmd := &cobra.Command{
		Use:     "list-type [ORG:]PROJECT",
		Aliases: []string{"lt", "list-types"},
		Short:   "List work item relation types.",
		Long: heredoc.Doc(`
			List the relation (link) types supported in the Azure DevOps
			organization. Each entry includes a friendly name and its
			reference name; use the friendly name with 'add' and 'remove'.
		`),
		Example: heredoc.Doc(`
			# List work item relation types for a project in the default organization
			azdo boards work-item relation list-type Fabrikam

			# List work item relation types for a project in an explicit organization
			azdo boards work-item relation list-type myorg:Fabrikam

			# Export relation types as JSON
			azdo boards work-item relation list-type Fabrikam --json name,referenceName,enabled,usage
		`),
		Args: util.ExactArgs(1, "project argument required"),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.scopeArg = args[0]
			return runListType(ctx, opts)
		},
	}

	cmd.Flags().IntVar(&opts.maxItems, "max-items", 0, "Maximum number of relation types to display.")
	util.AddJSONFlags(cmd, &opts.exporter, []string{
		"name",
		"referenceName",
		"enabled",
		"usage",
		"isDirectory",
		"resourceSubType",
		"attributes",
		"url",
		"_links",
	})

	return cmd
}

func runListType(cmdCtx util.CmdContext, opts *listTypeOptions) error {
	ios, err := cmdCtx.IOStreams()
	if err != nil {
		return err
	}
	ios.StartProgressIndicator()
	defer ios.StopProgressIndicator()

	scope, err := util.ParseProjectScope(cmdCtx, opts.scopeArg)
	if err != nil {
		return util.FlagErrorWrap(err)
	}

	wit, err := cmdCtx.ClientFactory().WorkItemTracking(cmdCtx.Context(), scope.Organization)
	if err != nil {
		return fmt.Errorf("failed to create work item tracking client: %w", err)
	}

	relTypes, err := wit.GetRelationTypes(cmdCtx.Context(), workitemtracking.GetRelationTypesArgs{})
	if err != nil {
		return fmt.Errorf("failed to get relation types: %w", err)
	}

	var items []workitemtracking.WorkItemRelationType
	if relTypes != nil {
		items = *relTypes
	}

	ios.StopProgressIndicator()

	if opts.exporter != nil {
		if opts.maxItems > 0 && len(items) > opts.maxItems {
			items = items[:opts.maxItems]
		}
		views := types.MapSlice(items, mapRelationType)
		return opts.exporter.Write(ios, views)
	}

	sorted := slices.Clone(items)
	sort.SliceStable(sorted, func(i, j int) bool {
		return strings.ToLower(types.GetValue(sorted[i].Name, "")) <
			strings.ToLower(types.GetValue(sorted[j].Name, ""))
	})

	if opts.maxItems > 0 && len(sorted) > opts.maxItems {
		sorted = sorted[:opts.maxItems]
	}

	tp, err := cmdCtx.Printer("list")
	if err != nil {
		return err
	}
	tp.AddColumns("NAME", "REFERENCE NAME", "ENABLED", "USAGE")
	for _, rt := range sorted {
		tp.AddField(types.GetValue(rt.Name, ""))
		tp.AddField(types.GetValue(rt.ReferenceName, ""))
		tp.AddField(types.GetValue(relationAttrString(rt.Attributes, "enabled"), ""))
		tp.AddField(types.GetValue(relationAttrString(rt.Attributes, "usage"), ""))
		tp.EndRow()
	}
	return tp.Render()
}

func mapRelationType(rt workitemtracking.WorkItemRelationType) relationTypeView {
	v := relationTypeView{
		Name:            rt.Name,
		ReferenceName:   rt.ReferenceName,
		Enabled:         relationAttrString(rt.Attributes, "enabled"),
		Usage:           relationAttrString(rt.Attributes, "usage"),
		IsDirectory:     relationAttrString(rt.Attributes, "isDirectory"),
		ResourceSubType: relationAttrString(rt.Attributes, "resourceSubType"),
		Url:             rt.Url,
		Links:           rt.Links,
	}
	if rt.Attributes != nil {
		attrs := make(map[string]any, len(*rt.Attributes))
		for k, val := range *rt.Attributes {
			attrs[k] = val
		}
		v.Attributes = &attrs
	}
	return v
}

func relationAttrString(attrs *map[string]any, key string) *string {
	if attrs == nil {
		return nil
	}
	a, ok := (*attrs)[key]
	if !ok {
		return nil
	}
	return attrString(a)
}

func attrString(a any) *string {
	switch val := a.(type) {
	case bool:
		return types.ToPtr(strconv.FormatBool(val))
	case string:
		return &val
	case int:
		return types.ToPtr(strconv.Itoa(val))
	case float64:
		return types.ToPtr(strconv.FormatFloat(val, 'f', -1, 64))
	default:
		return nil
	}
}
