## Command `azdo reference`

# azdo reference

## `azdo auth <command>`

Authenticate azdo and git with Azure DevOps

### `azdo auth login [flags]`

Authenticate with a Azure DevOps organization

```
-p, --git-protocol string       The protocol to use for git operations: {ssh|https}
    --insecure-storage          Save authentication credentials in plain text instead of credential store
-o, --organization-url string   The URL to the Azure DevOps organization to authenticate with
    --with-token                Read token from standard input
```

### `azdo auth logout [ORG]`

Log out of a Azure DevOps organization

### `azdo auth setup-git [flags]`

Setup git with AzDO CLI

```
-o, --organization string   Configure git credential helper for specific organization
```

### `azdo auth status [organization]`

View authentication status

## `azdo boards <command>`

Work with Azure Boards resources.

Aliases

```
b
```

### `azdo boards area <command>`

Manage area paths used by Azure Boards.

Aliases

```
a
```

#### `azdo boards area project <command>`

Manage area paths scoped to a project.

Aliases

```
prj, p
```

##### `azdo boards area project list [ORG:]PROJECT [flags]`

List area paths defined for a project.

```
    --depth int         Depth of child nodes to include (use 0 to omit child nodes). (default 1)
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --path string       Restrict results to a specific area path (relative paths like "Payments" or "Payments/Sub" are resolved under <project>/Area).
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

#### `azdo boards area team <command>`

Manage area paths scoped to a team.

Aliases

```
t
```

##### `azdo boards area team list [ORG:]PROJECT/TEAM [flags]`

List area paths assigned to a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

### `azdo boards iteration <command>`

Work with iteration/classification nodes.

Aliases

```
it, i
```

#### `azdo boards iteration project <command>`

Project-scoped iteration commands.

Aliases

```
prj, p
```

##### `azdo boards iteration project create [ORG:]PROJECT[/PATH]/NAME [flags]`

Create an iteration (sprint) in a project.

```
    --attributes strings   Custom attribute in key=value form. Repeatable. start-date/finish-date win on key conflict.
    --finish-date string   Iteration finish date (RFC 3339 or YYYY-MM-DD).
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --start-date string    Iteration start date (RFC 3339 or YYYY-MM-DD).
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
c, cr
```

##### `azdo boards iteration project delete [ORG:]PROJECT[/PATH]/NAME [flags]`

Delete an iteration from a project.

```
-q, --jq expression       Filter JSON output using a jq expression
    --json fields[=*]     Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-r, --reclassify-id int   ID of the target node to which work items should be moved before deletion.
-t, --template string     Format JSON output using a Go template; see "azdo help formatting"
-y, --yes                 Skip the confirmation prompt.
```

Aliases

```
d, del, rm
```

##### `azdo boards iteration project list [ORG:]PROJECT[/PATH] [flags]`

List iteration hierarchy for a project.

```
-d, --depth int            Depth to fetch (1-10) (default 3)
    --finish-date string   Apply a comparison filter to iteration finish dates; supports operators like <= and special value "today" (e.g., "<=today")
    --include-dates        Include iteration start and finish dates
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --start-date string    Apply a comparison filter to iteration start dates; supports operators like >= and special value "today" (e.g., ">=today")
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

##### `azdo boards iteration project show [ORG:]PROJECT[/PATH]/NAME [flags]`

Show an iteration in a project.

```
    --depth int          Depth of child nodes to fetch (0-10).
    --include-children   Include child nodes in the template output.
-q, --jq expression      Filter JSON output using a jq expression
    --json fields[=*]    Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string    Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

##### `azdo boards iteration project update [ORG:]PROJECT[/PATH]/NAME [flags]`

Update an iteration in a project.

```
    --attributes strings   Custom attribute in key=value form. Repeatable. Existing attributes not mentioned are preserved.
    --finish-date string   New finish date (RFC 3339 or YYYY-MM-DD). Wins on conflict with --attributes finishDate. Must be on or after start-date when both are set.
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --start-date string    New start date (RFC 3339 or YYYY-MM-DD). Wins on conflict with --attributes startDate.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
u, up
```

### `azdo boards work-item <command>`

Work with Azure Boards work items.

#### `azdo boards work-item create [ORG:]PROJECT [flags]`

Create a work item in a project.

```
    --area string                    Area path of the new work item.
    --assigned-to string             Identity the work item is assigned to.
    --bypass-rules                   Do not enforce the work item type rules on this create.
    --description string             Description content (format set by --description-format; default markdown). Lower priority than --description-file and --description-editor.
    --description-editor             Edit description in $VISUAL/$EDITOR. Highest priority description source.
    --description-file stringArray   Read description from file (repeatable; "-" reads from stdin). Higher priority than --description.
    --description-format string      Format of the description input: "markdown" (default) or "html". (default "markdown")
    --discussion string              Comment to add to the new work item's discussion.
    --expand string                  Expand parameters: None, Relations, Fields, Links, All.
    --fields stringArray             Set a field by reference name (repeatable; Ref.Name=value).
    --iteration string               Iteration path of the new work item.
-q, --jq expression                  Filter JSON output using a jq expression
    --json fields[=*]                Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --link stringArray               Add a link to the new work item (repeatable; rel,url).
    --open                           Open the created work item in the default browser.
    --parent int                     ID of the parent work item; adds a System.LinkTypes.Hierarchy-Reverse link.
    --priority int                   Priority of the new work item (numeric value defined by the work item process).
    --reason string                  Reason for the state of the new work item.
    --severity string                Severity of the new work item (value defined by the work item process, e.g. 1 - Critical).
    --state string                   Initial state of the new work item.
    --suppress-notifications         Do not fire any notifications for this create.
    --tag stringArray                Tag to add (repeatable); values are joined with '; '.
-t, --template string                Format JSON output using a Go template; see "azdo help formatting"
    --title string                   Title of the new work item.
    --type string                    Work item type to create (e.g. Bug, Task, User Story).
    --validate-only                  Only validate the create without saving the work item.
```

Aliases

```
c, cr
```

#### `azdo boards work-item delete [ORG:]PROJECT/ID [flags]`

Delete a work item.

```
    --destroy           Permanently delete the work item (bypasses Recycle Bin).
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-y, --yes               Skip the confirmation prompt.
```

Aliases

```
d, del, rm
```

#### `azdo boards work-item list [ORG:]PROJECT [flags]`

List work items belonging to a project.

```
    --area strings             Filter by area path (repeatable); prefix with Under: to include subtree (e.g., Under:Web/Payments)
-a, --assigned-to strings      Filter by assigned-to identity (repeatable); supports emails, descriptors, and @me
    --authored-by strings      Alias for --created-by
    --changed-after string     Lower bound on System.ChangedDate (RFC3339, YYYY-MM-DD, or 'today')
-c, --classification strings   Filter by severity classification (repeatable); values defined by the work item process (e.g. 1 - Critical)
    --created-after string     Lower bound on System.CreatedDate (RFC3339, YYYY-MM-DD, or 'today')
    --created-by strings       Filter by creator identity (repeatable); supports email, descriptor, @me
    --iteration strings        Filter by iteration path (repeatable); prefix with Under: to include subtree (e.g., Under:Release 2025/Sprint 1)
-q, --jq expression            Filter JSON output using a jq expression
    --json fields[=*]          Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-L, --limit int                Maximum number of results to return (>=1) (default 50)
-p, --priority ints            Filter by priority (repeatable); values defined by the work item process
    --sort strings             Sort by field with optional direction (repeatable): changed[:asc|:desc], created[:asc|:desc], id[:asc|:desc], state[:asc|:desc], title[:asc|:desc], assigned-to[:asc|:desc], type[:asc|:desc], tags[:asc|:desc]
    --state strings            Filter by exact workflow state name (repeatable; combines with --status)
-s, --status strings           Filter by state category: open, closed, resolved, all (repeatable) (default [open])
    --tag stringArray          Filter by tag (repeatable); items must contain all specified tags
-t, --template string          Format JSON output using a Go template; see "azdo help formatting"
-T, --type strings             Filter by work item type (repeatable)
```

Aliases

```
ls, l
```

#### `azdo boards work-item relation <command>`

Work with Azure Boards work item relations.

##### `azdo boards work-item relation add [ORG:]PROJECT/ID [flags]`

Add a relation(s) to a work item.

```
-q, --jq expression            Filter JSON output using a jq expression
    --json fields[=*]          Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --relation-type string     Relation type (friendly name, e.g. parent, child, related).
-T, --target-id stringArray    Target work item ID (repeatable; comma-separated; each entry is [PROJECT/]ID; ID-only targets resolve in the current project).
-u, --target-url stringArray   Target artifact URL (repeatable; comma-separated values accepted).
-t, --template string          Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
a
```

##### `azdo boards work-item relation list-type [ORG:]PROJECT [flags]`

List work item relation types.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int     Maximum number of relation types to display.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
lt, list-types
```

##### `azdo boards work-item relation remove [ORG:]PROJECT/ID [flags]`

Remove a relation(s) from a work item.

```
-q, --jq expression           Filter JSON output using a jq expression
    --json fields[=*]         Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --relation-type string    Relation type (friendly name, e.g. parent, child, related).
    --target-id stringArray   Target work item ID (repeatable; comma-separated values accepted).
-t, --template string         Format JSON output using a Go template; see "azdo help formatting"
-y, --yes                     Skip the confirmation prompt.
```

Aliases

```
r, rm
```

##### `azdo boards work-item relation show [ORG:]PROJECT/ID [flags]`

List the relations of a work item.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
s
```

#### `azdo boards work-item show [ORG:]PROJECT/ID [flags]`

Show work item details

```
    --comments          Fetch and render the work item's comment thread
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --relations         Render the work item's relations block
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

#### `azdo boards work-item update [ORG:]PROJECT/ID [flags]`

Update a work item.

```
    --area string                    New area path of the work item.
    --assigned-to string             Identity the work item is assigned to.
    --bypass-rules                   Do not enforce the work item type rules on this update.
    --description string             New description content (format set by --description-format; default markdown). Lower priority than --description-file and --description-editor.
    --description-editor             Edit description in $VISUAL/$EDITOR. Highest priority description source.
    --description-file stringArray   Read description from file (repeatable; "-" reads from stdin). Higher priority than --description.
    --description-format string      Format of the description input: "markdown" (default) or "html". (default "markdown")
    --discussion string              Comment to add to the work item discussion.
    --expand string                  Expand parameters: None, Relations, Fields, Links, All.
    --fields stringArray             Set a field by reference name (repeatable; Ref.Name=value).
    --iteration string               New iteration path of the work item.
-q, --jq expression                  Filter JSON output using a jq expression
    --json fields[=*]                Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --open                           Open the updated work item in the default browser.
    --reason string                  Reason for the change of state.
    --state string                   New state of the work item.
    --suppress-notifications         Do not fire any notifications for this change.
-t, --template string                Format JSON output using a Go template; see "azdo help formatting"
    --title string                   New title of the work item.
    --validate-only                  Only validate the changes without saving the work item.
```

Aliases

```
u
```

## `azdo co`

Alias for "pr checkout"

## `azdo config <command>`

Manage configuration for azdo

### `azdo config get <key> [flags]`

Print the value of a given configuration key

```
-o, --organization string   Get per-organization setting
```

### `azdo config list [flags]`

Print a list of configuration keys and values

```
    --all                   Show config options which are not configured
-o, --organization string   Get per-organization configuration
```

Aliases

```
ls
```

### `azdo config set <key> <value> [flags]`

Update configuration with a value for the given key

```
-o, --organization string   Set per-organization setting
-r, --remove                Remove config item for an organization, so that the default value will be in effect again
```

## `azdo graph <command>`

Manage Azure DevOps Graph resources (users, groups)

### `azdo graph user <command>`

Manage users in Azure DevOps

#### `azdo graph user list [PROJECT] [flags]`

List users and groups in Azure DevOps

```
-F, --filter string         Filter users by prefix (max 100 results)
-q, --jq expression         Filter JSON output using a jq expression
    --json fields[=*]       Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-L, --limit int             Maximum number of users to return (pagination client-side) (default 20)
-o, --organization string   Organization name. If not specified, defaults to the default organization
-t, --template string       Format JSON output using a Go template; see "azdo help formatting"
-T, --type strings          Subject types filter (comma-separated). If not specified defaults to 'aad'
```

Aliases

```
ls
```

## `azdo pipelines`

Manage Azure DevOps pipelines

Aliases

```
p
```

### `azdo pipelines agent`

Manage Azure DevOps pipeline agents

Aliases

```
agents, a
```

#### `azdo pipelines agent show [ORG:]/POOL/AGENT [flags]`

Show details of a pipeline agent

```
    --include-capabilities   Include system and user capabilities in the output
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

### `azdo pipelines build`

Manage classic builds

#### `azdo pipelines build list [ORG:]PROJECT [flags]`

List classic build results in a project.

```
    --branch string          Limit to builds for this branch. Bare names get refs/heads/ prepended.
    --build-number string    Limit to builds that match this build number. Append * for prefix search.
    --definition-id ints     Limit to builds for these definition IDs (repeatable)
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int          Maximum number of builds to return across all pages (client-side; 0 = unlimited)
    --reason string          Limit to builds with this reason: {all|batchedci|buildcompletion|checkinshelveset|individualci|manual|none|pullrequest|resourcetrigger|schedule|scheduleforced|triggered|usercreated|validateshelveset}
    --requested-for string   Limit to builds requested for this user or group; supports @me
    --result string          Limit to builds with this result: {canceled|failed|none|partiallysucceeded|succeeded}
    --status string          Limit to builds with this status: {all|cancelling|completed|inprogress|none|notstarted|postponed}
    --tag strings            Limit to builds that have all of the specified tags (repeatable)
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
    --top int                Maximum number of builds to return per page (server-side; 0 = server default)
```

Aliases

```
ls, l
```

### `azdo pipelines delete [ORG:]PROJECT/PIPELINE [flags]`

Delete a pipeline definition

```
-y, --yes   Skip the confirmation prompt.
```

Aliases

```
d, del, rm
```

### `azdo pipelines folder`

Manage Azure DevOps pipeline folders

Aliases

```
folders
```

#### `azdo pipelines folder create [ORG:]PROJECT/PATH [flags]`

Create a folder.

```
    --description string   Description of the folder.
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
c, cr
```

#### `azdo pipelines folder delete [ORG:]PROJECT/PATH [flags]`

Delete a folder.

```
-y, --yes   Skip the confirmation prompt.
```

Aliases

```
d, del, rm
```

#### `azdo pipelines folder list [ORG:]PROJECT [flags]`

List folders.

```
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int        Maximum number of folders to return (client-side; 0 = unlimited)
    --path string          Limit the listing to folders at or under this path.
    --query-order string   Sort folders by path: {asc|desc}
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

#### `azdo pipelines folder update [ORG:]PROJECT/PATH [flags]`

Update a folder.

```
-q, --jq expression            Filter JSON output using a jq expression
    --json fields[=*]          Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --new-description string   New description for the folder.
    --new-path string          New full path for the folder.
-t, --template string          Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
u
```

### `azdo pipelines list [ORG:]PROJECT [flags]`

List pipeline definitions

```
    --folder-path string       Filter by folder path (e.g. "user1/production")
-q, --jq expression            Filter JSON output using a jq expression
    --json fields[=*]          Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int            Optional client-side cap on results
    --name string              Filter by pipeline name (prefix or exact)
    --query-order string       Order of definitions: {none|definitionNameAscending|definitionNameDescending|lastModifiedAscending|lastModifiedDescending}
    --repository string        Filter by repository name or ID
    --repository-type string   Repository type filter: {tfsgit|github}
-t, --template string          Format JSON output using a Go template; see "azdo help formatting"
    --top int                  Maximum number of definitions to return
```

Aliases

```
ls, l
```

### `azdo pipelines pool`

Manage agent pools

Aliases

```
pools
```

#### `azdo pipelines pool list [ORG] [flags]`

List agent pools

```
-q, --jq expression      Filter JSON output using a jq expression
    --json fields[=*]    Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int      Optional client-side cap on results
    --name string        Filter pools by name
    --pool-type string   Filter pools by type: {automation|deployment}
-t, --template string    Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

#### `azdo pipelines pool show [ORG:]/POOL [flags]`

Show details of an agent pool

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

### `azdo pipelines queue`

Manage Azure DevOps agent queues

#### `azdo pipelines queue list [ORG:]PROJECT [flags]`

List agent queues

```
    --action-filter string   Filter queues by caller permissions: {manage|none|use}
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int          Optional client-side cap on results
    --name string            Filter queues by name
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

#### `azdo pipelines queue show [ORG:]PROJECT/QUEUE [flags]`

Show details of an agent queue

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

### `azdo pipelines run [ORG:]PROJECT/PIPELINE [flags]`

Queue a pipeline run

```
    --branch string        Branch or ref to build (bare names get refs/heads/ prepended)
    --commit-id string     Source commit SHA to build
    --folder-path string   Folder path filter used when resolving a pipeline name
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
    --variable strings     Queue-time variable in name=value format (repeatable)
```

### `azdo pipelines runs`

Manage pipeline runs

#### `azdo pipelines runs list [ORG:]PROJECT [flags]`

List runs of pipelines in a project.

```
    --branch string          Filter by source branch. Bare names get refs/heads/ prepended.
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int          Maximum number of runs to return client-side (0 = unlimited).
    --pipeline-id ints       Filter by pipeline IDs (repeatable).
    --query-order string     Order the results: {finishtimeascending|finishtimedescending|queuetimeascending|queuetimedescending|starttimeascending|starttimedescending}
    --reason string          Filter by reason: {all|batchedci|buildcompletion|checkinshelveset|individualci|manual|none|pullrequest|resourcetrigger|schedule|scheduleforced|triggered|usercreated|validateshelveset}
    --requested-for string   Filter by the user who queued the run. Accepts @me to mean the authenticated user.
    --result string          Filter by result: {canceled|failed|none|partiallysucceeded|succeeded}
    --status string          Filter by status: {all|cancelling|completed|inprogress|none|notstarted|postponed}
    --tag strings            Filter by tags (all supplied tags must match).
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
    --top int                Maximum number of runs to request per server page (0 = server default).
```

Aliases

```
l, ls
```

#### `azdo pipelines runs show [ORG:]PROJECT RUN_ID [flags]`

Show details of a pipeline run

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

### `azdo pipelines show [ORG:]PROJECT/PIPELINE [flags]`

Show details of a pipeline definition

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

### `azdo pipelines variable-group`

Manage Azure DevOps variable groups

Aliases

```
variablegroup, variable-groups, variablegroups, vg
```

#### `azdo pipelines variable-group create [ORG:]PROJECT/NAME [flags]`

Create a variable group

```
-A, --authorize                          Authorize the variable group for all pipelines in the project after creation
-d, --description string                 Optional description for the variable group
-q, --jq expression                      Filter JSON output using a jq expression
    --json fields[=*]                    Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --keyvault-name string               Azure Key Vault name backing the variable group
    --keyvault-secret strings            Map a pipeline variable to a Key Vault secret (variable=secretName); repeat for multiple entries
    --keyvault-service-endpoint string   Service endpoint ID (UUID) or name, that grants access to the Azure Key Vault
    --project-reference strings          Additional project names or IDs to share the group with (repeat or comma-separate)
    --provider-data-json string          Raw JSON payload for providerData (advanced; cannot be combined with Key Vault options)
    --secret strings                     Seed secret variables using key[=value]; value falls back to AZDO_PIPELINES_SECRET_<NAME> or an interactive prompt
-t, --template string                    Format JSON output using a Go template; see "azdo help formatting"
    --type string                        Variable group type: {Vsts|AzureKeyVault} (default "Vsts")
-v, --variable strings                   Seed non-secret variables using key=value[;readOnly=true|false]
```

#### `azdo pipelines variable-group delete [ORG:]PROJECT/GROUP [flags]`

Delete a variable group from a project

```
    --all                         Remove the variable group from every assigned project
-q, --jq expression               Filter JSON output using a jq expression
    --json fields[=*]             Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --project-reference strings   Additional project names or IDs to remove the group from (repeatable, comma-separated)
-t, --template string             Format JSON output using a Go template; see "azdo help formatting"
-y, --yes                         Skip the confirmation prompt.
```

Aliases

```
rm, del, d
```

#### `azdo pipelines variable-group list [ORG:]PROJECT [flags]`

List variable groups

```
    --action string     Action filter string (e.g., 'manage', 'use'): {none|manage|use}
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int     Optional client-side cap on results; stop fetching once reached
    --order string      Order of variable groups (asc, desc): {desc|asc} (default "desc")
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
    --top int           Server-side page size hint (positive integer)
```

Aliases

```
ls, l
```

#### `azdo pipelines variable-group show [ORG:]PROJECT/VARIABLE_GROUP_ID_OR_NAME [flags]`

Show variable group details

```
    --include-project-references   Include variableGroupProjectReferences details
    --include-provider-data        Include providerData payloads
    --include-variables            Include variable values (secrets remain redacted)
-q, --jq expression                Filter JSON output using a jq expression
    --json fields[=*]              Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string              Format JSON output using a Go template; see "azdo help formatting"
```

#### `azdo pipelines variable-group update [ORG:]PROJECT/VARIABLE_GROUP_ID_OR_NAME [flags]`

Update variable group metadata and permissions

```
    --authorize                       Grant (true) or remove (false) access permission to all pipelines
    --clear-project-references        Overwrite existing project references with the provided set; when provided without any --project-reference, removes all references
    --clear-provider-data             Clear providerData (mutually exclusive with --provider-data-json)
    --description string              New description (empty string clears it)
-q, --jq expression                   Filter JSON output using a jq expression
    --json fields[=*]                 Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string                     New display name
    --project-reference stringArray   Project reference to share with (repeatable)
    --provider-data-json string       Raw JSON payload for providerData
-t, --template string                 Format JSON output using a Go template; see "azdo help formatting"
    --type string                     Variable group type (e.g., Vsts, AzureKeyVault)
```

#### `azdo pipelines variable-group variable`

Manage variables in a variable group

Aliases

```
var
```

##### `azdo pipelines variable-group variable create [ORG:]PROJECT/VARIABLE_GROUP_ID_OR_NAME --name VARIABLE_NAME [flags]`

Create a variable in a variable group

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string       Variable name to add (case-insensitive)
    --prompt-value      Prompt securely for a secret value (only valid with --secret)
    --read-only         Set the variable read-only
    --secret            Mark the variable as secret (write-only)
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
    --value string      Literal value for the variable
```

##### `azdo pipelines variable-group variable delete [ORG:]PROJECT/VARIABLE_GROUP_ID_OR_NAME --name VARIABLE_NAME [flags]`

Delete a variable from a variable group

```
--name string   Name of the variable to delete (case-insensitive)
--yes           Skip the confirmation prompt
```

##### `azdo pipelines variable-group variable list [ORG:]PROJECT/VARIABLEGROUP [flags]`

List variables in a variable group

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

##### `azdo pipelines variable-group variable update [ORG:]PROJECT/VARIABLE_GROUP_ID_OR_NAME --name VARIABLE_NAME [flags]`

Update a variable in a variable group

```
    --clear-value        Clear the stored value for a non-secret variable (destructive)
    --from-json string   Apply updates from JSON (file path, '-', or inline JSON)
-q, --jq expression      Filter JSON output using a jq expression
    --json fields[=*]    Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string        Variable name to update (case-insensitive)
    --new-name string    Rename the variable (case-insensitive)
    --prompt-value       Prompt securely for a secret value (write-only)
    --read-only          Set variable read-only (tri-state: only when explicitly set)
    --secret             Set variable as secret (tri-state: only when explicitly set)
-t, --template string    Format JSON output using a Go template; see "azdo help formatting"
    --value string       Replace the variable value
    --yes                Skip confirmation prompts for destructive operations
```

## `azdo pr <command> [flags]`

Manage pull requests

```
--help   Show help for command
```

### `azdo pr checkout <number> [flags]`

Check out a pull request in git

```
-b, --branch string        Local branch name to use (default [the name of the head branch])
    --detach               Checkout PR with a detached HEAD
-f, --force                Reset the existing local branch to the latest state of the pull request
    --recurse-submodules   Update all submodules after checkout
```

### `azdo pr close <number> | <branch> | <url> [flags]`

Close a pull request

```
-c, --comment string   Leave a closing comment
-d, --delete-branch    Delete the local and remote branch after close
```

### `azdo pr comment [<number> | <branch> | <url>] [flags]`

Comment a pull request

```
-c, --comment string   Comment to add to the pull request. Use '-' to read from stdin.
-t, --thread int       ID of the thread to reply to.
```

### `azdo pr create [flags]`

Create a pull request

```
-B, --base branch                 The branch into which you want your code merged
-D, --description string          Description for the pull request
-F, --description-file file       Read description text from file (use "-" to read from standard input)
-d, --draft                       Mark pull request as a draft
    --dry-run                     Print details instead of creating the PR. May still push git changes.
-f, --fill                        Use commit info for title and body
    --fill-first                  Use first commit info for title and body
    --fill-verbose                Use commits msg+body for description
-H, --head branch                 The branch that contains commits for your pull request (default [current branch])
-o, --optional-reviewer strings   Optional reviewers (comma-separated)
    --recover string              Recover input from a failed run of create
-r, --required-reviewer strings   Required reviewers (comma-separated)
-t, --title string                Title for the pull request
    --use-template                Use a pull request template for the description of the new pull request. The command will fail if no template is found
```

Aliases

```
new
```

### `azdo pr diff [<number> | <branch> | <url>] [flags]`

View changes in a pull request

```
--color string   Use color in diff output: {always|never|auto} (default "auto")
--name-only      Display only names of changed files
```

### `azdo pr edit [<number> | <branch> | <url>] [flags]`

Edit a pull request

```
    --add-label strings               Add labels (comma-separated)
    --add-optional-reviewer strings   Add or demote optional reviewers (comma-separated)
    --add-required-reviewer strings   Add or promote required reviewers (comma-separated)
-B, --base string                     Change the base branch for this pull request
-b, --body string                     Set the new body.
-F, --body-file string                Read body text from file (use "-" to read from standard input)
    --remove-label strings            Remove labels (comma-separated, use * to remove all)
    --remove-reviewer strings         Remove reviewers (comma-separated, use * to remove all)
-t, --title string                    Set the new title.
```

### `azdo pr list [[ORG:]PROJECT/REPOSITORY] [flags]`

List pull requests in a repository or a project

```
-a, --author string       Filter by author
-B, --base string         Filter by base branch
-d, --draft               Filter by draft state
-H, --head string         Filter by head branch
-q, --jq expression       Filter JSON output using a jq expression
    --json fields[=*]     Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-l, --label strings       Filter by label
-L, --limit int           Maximum number of items to fetch (default 30)
-m, --mergestate string   Filter by merge state: {succeeded|conflicts}
-r, --reviewer string     Filter by reviewer
-s, --state string        Filter by state: {abandoned|active|all|completed} (default "active")
-t, --template string     Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls
```

### `azdo pr merge <number> | <branch> | <url> [flags]`

Merge a pull request

```
-d, --delete-source-branch    Delete the source branch after merging
    --merge-strategy string   Merge strategy to use: {noFastForward|squash|rebase|rebaseMerge} (default "NoFastForward")
-m, --message string          Message to include when completing the pull request
    --transition-work-items   Transition linked work item statuses upon merging (default true)
```

### `azdo pr reopen <number> | <branch> | <url> [flags]`

Reopen a pull request

```
-c, --comment string   Add a reopening comment
```

### `azdo pr view [<number> | <branch> | <url>] [flags]`

View a pull request

```
    --comment-sort string   Sort comments by creation time; defaults to 'desc' (newest first): {desc|asc} (default "desc")
    --comment-type string   Filter comments by type; defaults to 'text': {text|system|all} (default "text")
-c, --comments              View pull request comments
-C, --commits               View pull request commits
-q, --jq expression         Filter JSON output using a jq expression
    --json fields[=*]       Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string       Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
show, status
```

### `azdo pr vote [<number> | <branch> | <url>] [flags]`

Vote on a pull request

```
--vote string   Vote value to set: {approve|approve-with-suggestions|reject|reset|wait-for-author} (default "approve")
```

## `azdo project <command> [flags]`

Work with Azure DevOps Projects.

Aliases

```
p
```

### `azdo project create [ORG:]PROJECT [flags]`

Create a new Azure DevOps Project

```
-d, --description string      Description for the new project
-q, --jq expression           Filter JSON output using a jq expression
    --json fields[=*]         Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-wait int            Maximum wait time in seconds (default 3600)
    --no-wait                 Do not wait for the project to be created
-p, --process string          Process to use (e.g., Scrum, Agile, CMMI) (default "Agile")
-s, --source-control string   Source control type (git or tfvc) (default "git")
-t, --template string         Format JSON output using a Go template; see "azdo help formatting"
    --visibility string       Project visibility (private or public) (default "private")
```

Aliases

```
cr, c, new, n, add, a
```

### `azdo project delete [ORG:]PROJECT [flags]`

Delete a project

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-wait int      Maximum wait time in seconds (default 3600)
    --no-wait           Do not wait for the project deletion to complete
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-y, --yes               Skip confirmation prompt
```

Aliases

```
d
```

### `azdo project list [ORG] [flags]`

List the projects for an organization

```
    --format string   Output format: {json} (default "table")
-l, --limit int       Maximum number of projects to fetch (default 30)
    --state string    Project state filter: {deleting|new|wellFormed|createPending|all|unchanged|deleted}
```

Aliases

```
ls, l
```

### `azdo project show [ORG:]PROJECT [flags]`

Show details of an Azure DevOps Project

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
s
```

## `azdo repo <command>`

Manage repositories

Aliases

```
r
```

### `azdo repo clone [ORG:]PROJECT/REPOSITORY [<directory>] [-- <gitflags>...]`

Clone a repository locally

```
    --no-credential-helper          Don't configure azdo as credential helper for the cloned repository
    --recurse-submodules            Update all submodules after checkout
-u, --upstream-remote-name string   Upstream remote name when cloning a fork (default "upstream")
```

Aliases

```
c
```

### `azdo repo create [ORG:]<PROJECT>/<NAME> [flags]`

Create a new repository in a project

```
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --parent string          [ORG:]PROJECT/REPO to fork from (same organization)
    --source-branch string   Only fork the specified branch (defaults to all branches)
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
cr
```

### `azdo repo delete [ORG:]PROJECT/REPOSITORY [flags]`

Delete a Git repository in a team project

```
-y, --yes   Do not prompt for confirmation
```

Aliases

```
d
```

### `azdo repo edit [ORG:]PROJECT/REPOSITORY [flags]`

Edit or update an existing Git repository in a team project

```
    --default-branch string   Set the default branch for the repository
    --disable                 Disable the repository
    --enable                  Enable the repository
-q, --jq expression           Filter JSON output using a jq expression
    --json fields[=*]         Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string             Rename the repository
-t, --template string         Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
e, update
```

### `azdo repo list [ORG:]PROJECT [flags]`

List repositories of a project inside an organization

```
    --format string       Output format: {json} (default "table")
    --include-hidden      Include hidden repositories
-L, --limit int           Maximum number of repositories to list (default 30)
    --visibility string   Filter by repository visibility: {public|private}
```

Aliases

```
ls, l
```

### `azdo repo restore [ORG:]PROJECT/REPOSITORY`

Restore a deleted repository

Aliases

```
ls
```

### `azdo repo set-default [<repository>] [flags]`

Configure default repository for this directory

```
-u, --unset   unset the current default repository
-v, --view    view the current default repository
```

### `azdo repo show [ORG:]PROJECT/REPO_ID_OR_NAME [flags]`

Show repository details

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
view, status
```

## `azdo security <command> [flags]`

Work with Azure DevOps security.

Aliases

```
s, sec
```

### `azdo security group`

Manage security groups

Aliases

```
g, grp
```

#### `azdo security group create [ORG:][PROJECT] [flags]`

Create a security group

```
    --description string   Description of the new security group.
    --email string         Create a security group using an existing AAD group's email address.
    --groups strings       A comma-separated list of group descriptors to add the new group to.
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string          Name of the new security group.
    --origin-id string     Create a security group using an existing AAD group's origin ID.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
add, new, c
```

#### `azdo security group delete ORG:[PROJECT/]GROUP [flags]`

Delete an Azure DevOps security group

```
    --descriptor string   Descriptor of the group to delete (required if multiple groups match)
-y, --yes                 Do not prompt for confirmation
```

Aliases

```
d, del, rm
```

#### `azdo security group list [ORG:][PROJECT] [flags]`

List security groups

```
-f, --filter string           Case-insensitive regex to filter groups by name (e.g. 'dev.*team'). Invalid patterns will result in an error
-q, --jq expression           Filter JSON output using a jq expression
    --json fields[=*]         Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --subject-types strings   List of subject types to include (comma-separated). Values must not be empty or contain only whitespace.
-t, --template string         Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

#### `azdo security group membership`

Manage security group memberships

Aliases

```
m
```

##### `azdo security group membership add [ORG:][PROJECT/]GROUP [flags]`

Add a member to an Azure DevOps security group.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-m, --member strings    List of (comma-separated) Email, descriptor, or principal name of the user or group to add.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
a, create, cr
```

##### `azdo security group membership list [ORG:][PROJECT/]GROUP [flags]`

List the members of an Azure DevOps security group.

```
-q, --jq expression         Filter JSON output using a jq expression
    --json fields[=*]       Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-r, --relationship string   Relationship type: members or memberof: {members|memberof} (default "members")
-t, --template string       Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

##### `azdo security group membership remove [ORG:][PROJECT/]GROUP [flags]`

Remove a member from an Azure DevOps security group.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-m, --member strings    List of (comma-separated) Email, descriptor, or principal name of the user or group to remove.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-y, --yes               Do not prompt for confirmation.
```

Aliases

```
d, r, rm, delete, del
```

#### `azdo security group show ORG:[PROJECT/]GROUP [flags]`

Show details of an Azure DevOps security group

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
s
```

#### `azdo security group update ORG:[PROJECT/]GROUP [flags]`

Update an Azure DevOps security group

```
    --description string   New description for the security group.
    --descriptor string    Descriptor of the security group (required if multiple groups match the name).
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string          New display name for the security group.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
u
```

### `azdo security permission`

Manage Azure DevOps security permissions.

Aliases

```
p, perm, permissions
```

#### `azdo security permission delete [ORG:][/]SUBJECT | [ORG:]PROJECT/SUBJECT [flags]`

Delete permissions for a user or group.

```
-n, --namespace-id string   ID of the security namespace to modify (required).
    --token string          Security token to delete (required).
-y, --yes                   Do not prompt for confirmation.
```

Aliases

```
d, del, rm
```

#### `azdo security permission list [ORG:][/]SUBJECT | [ORG:]PROJECT/SUBJECT [flags]`

List security ACEs for a namespace, optionally filtered by subject.

```
-q, --jq expression         Filter JSON output using a jq expression
    --json fields[=*]       Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-n, --namespace-id string   ID of the security namespace to query (required).
    --recurse               Include child ACEs for the specified token when supported.
-t, --template string       Format JSON output using a Go template; see "azdo help formatting"
    --token string          Security token to filter the results.
```

Aliases

```
ls, l
```

#### `azdo security permission namespace`

Inspect security permission namespaces.

Aliases

```
n, ns
```

##### `azdo security permission namespace list [ORG] [flags]`

List security permission namespaces.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --local-only        Only include namespaces defined locally within the organization.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
ls, l
```

##### `azdo security permission namespace show [ORG:]/NAMESPACE [flags]`

Show details for a security permission namespace.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
s
```

#### `azdo security permission reset [ORG:][/]SUBJECT | [ORG:]PROJECT/SUBJECT [flags]`

Reset explicit permission bits for a user or group.

```
-q, --jq expression            Filter JSON output using a jq expression
    --json fields[=*]          Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-n, --namespace-id string      ID of the security namespace to modify (required).
    --permission-bit strings   Permission bit or comma-separated bits to reset (required).
-t, --template string          Format JSON output using a Go template; see "azdo help formatting"
    --token string             Security token for the resource (required).
-y, --yes                      Do not prompt for confirmation.
```

Aliases

```
r
```

#### `azdo security permission show [ORG:][/]SUBJECT | [ORG:]PROJECT/SUBJECT [flags]`

Show permissions for a user or group.

```
-q, --jq expression         Filter JSON output using a jq expression
    --json fields[=*]       Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-n, --namespace-id string   ID of the security namespace to query (required).
-t, --template string       Format JSON output using a Go template; see "azdo help formatting"
    --token string          Security token to query (required).
```

Aliases

```
s
```

#### `azdo security permission update [ORG:][/]SUBJECT | [ORG:]PROJECT/SUBJECT [flags]`

Update or create permissions for a user or group.

```
    --allow-bit strings     Permission bit or comma-separated bits to allow.
    --deny-bit strings      Permission bit or comma-separated bits to deny.
    --merge                 Merge incoming ACEs with existing entries or replace the permissions. If provided without value true is implied.
-n, --namespace-id string   ID of the security namespace to modify (required).
    --token string          Security token for the resource (required).
-y, --yes                   Do not prompt for confirmation.
```

Aliases

```
create, u, new
```

## `azdo service-endpoint <command> [flags]`

Work with Azure DevOps service connections.

Aliases

```
service-endpoints, serviceendpoints, se
```

### `azdo service-endpoint create [ORG:]PROJECT --from-file <path> [flags]`

Create service connections

```
-e, --encoding string    File encoding (utf-8, ascii, utf-16be, utf-16le). (default "utf-8")
-f, --from-file string   Path to the JSON service endpoint definition or '-' for stdin.
-q, --jq expression      Filter JSON output using a jq expression
    --json fields[=*]    Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string    Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
import
```

#### `azdo service-endpoint create azurerm [ORG:]PROJECT --name <name> --authentication-scheme <scheme> [flags]`

Create an Azure Resource Manager service connection

```
    --authentication-scheme string        Authentication scheme: {ServicePrincipal|ManagedServiceIdentity|WorkloadIdentityFederation} (default "ServicePrincipal")
    --certificate-path string             Path to service principal certificate file (PEM format)
    --description string                  Description for the service endpoint
    --environment string                  Azure environment: {AzureCloud|AzureChinaCloud|AzureUSGovernment|AzureGermanCloud|AzureStack} (default "AzureCloud")
    --grant-permission-to-all-pipelines   Grant access permission to all pipelines to use the service connection
-q, --jq expression                       Filter JSON output using a jq expression
    --json fields[=*]                     Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --management-group-id string          Azure management group ID
    --management-group-name string        Azure management group name
    --name string                         Name of the service endpoint
    --resource-group string               Name of the resource group (for subscription-level scope)
    --server-url string                   Azure Stack Resource Manager base URL. Required if --environment is AzureStack.
    --service-principal-id string         Service principal/application ID (e.g., GUID)
    --service-principal-key string        Service principal key (secret value)
    --subscription-id string              Azure subscription ID (e.g., GUID)
    --subscription-name string            Azure subscription name
-t, --template string                     Format JSON output using a Go template; see "azdo help formatting"
    --tenant-id string                    Azure tenant ID (e.g., GUID)
    --timeout duration                    Maximum time to wait when --wait or --validate-connection is enabled (default 2m0s)
    --validate-connection                 Run TestConnection after creation (opt-in)
    --validate-schema                     Validate auth scheme/params against endpoint type metadata (opt-in)
    --wait                                Wait until the endpoint reports ready/failed
```

Aliases

```
cr, c, new, n, add, a
```

#### `azdo service-endpoint create github [ORG:]PROJECT --name NAME [--url URL] [--token TOKEN] [flags]`

Create a GitHub service endpoint

```
    --configuration-id string             Configuration for connecting to the endpoint (use an OAuth/installation configuration). Mutually exclusive with --token.
    --description string                  Description for the service endpoint
    --grant-permission-to-all-pipelines   Grant access permission to all pipelines to use the service connection
-q, --jq expression                       Filter JSON output using a jq expression
    --json fields[=*]                     Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string                         Name of the service endpoint
-t, --template string                     Format JSON output using a Go template; see "azdo help formatting"
    --timeout duration                    Maximum time to wait when --wait or --validate-connection is enabled (default 2m0s)
    --token string                        Visit https://github.com/settings/tokens to create personal access tokens. Recommended scopes: repo, user, admin:repo_hook. If omitted, you will be prompted for a token when interactive.
    --url string                          GitHub URL (defaults to https://github.com)
    --validate-connection                 Run TestConnection after creation (opt-in)
    --validate-schema                     Validate auth scheme/params against endpoint type metadata (opt-in)
    --wait                                Wait until the endpoint reports ready/failed
```

### `azdo service-endpoint delete [ORG:]PROJECT/ID_OR_NAME [flags]`

Delete a service endpoint from a project.

```
    --additional-project stringArray   Additional project scope [ORG:]PROJECT when the endpoint is shared. (Repeatable, comma-separated)
    --deep                             Also delete the backing Azure AD application for supported endpoints.
-y, --yes                              Skip the confirmation prompt.
```

Aliases

```
rm, del, d
```

### `azdo service-endpoint export [ORG:]PROJECT/ID_OR_NAME [flags]`

Export a service endpoint definition as JSON.

```
-o, --output-file string   Path to write the exported JSON. Defaults to stdout.
    --with-secrets         Include sensitive authorization values in the export.
```

Aliases

```
e, ex
```

### `azdo service-endpoint list [ORG:]PROJECT [flags]`

List service endpoints in a project.

```
    --action-filter string   Filter endpoints by caller permissions (manage, use, view, none).
    --auth-scheme strings    Filter by authorization scheme. Repeat to specify multiple values or separate multiple values by comma ','.
    --endpoint-id strings    Filter by endpoint ID (UUID). Repeat to specify multiple values or separate multiple values by comma ','.
    --include-details        Request additional authorization metadata when available.
    --include-failed         Include endpoints that are in a failed state.
-q, --jq expression          Filter JSON output using a jq expression
    --json fields[=*]        Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name strings           Filter by endpoint display name. Repeat to specify multiple values or separate multiple values by comma ','.
    --output-format string   Select non-JSON output format: {table|ids} (default "table")
    --owner string           Filter by service endpoint owner (e.g., Library, AgentCloud).
-t, --template string        Format JSON output using a Go template; see "azdo help formatting"
    --type string            Filter by service endpoint type (e.g., AzureRM, GitHub, Generic).
```

Aliases

```
ls, l
```

### `azdo service-endpoint show [ORG:]PROJECT/ID_OR_NAME [flags]`

Show details of a service endpoint.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

### `azdo service-endpoint update [ORG:]PROJECT/ID_OR_NAME [flags]`

Update a service endpoint.

```
    --description string   New description for the service endpoint.
    --enable-for-all       Grant (true) or revoke (false) access for all pipelines.
-e, --encoding string      File encoding (utf-8, ascii, utf-16be, utf-16le). (default "utf-8")
-f, --from-file string     Path to a JSON service endpoint definition or '-' for stdin. Mutually exclusive with --name/--description/--url.
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string          New friendly name for the service endpoint.
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
    --url string           New service endpoint URL.
```

## `azdo team <command>`

Manage Azure DevOps teams.

Aliases

```
t
```

### `azdo team create [ORG:]PROJECT [flags]`

Create a new team in a project.

```
    --description string   Description of the new team
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string          Name of the new team (required)
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
c, cr, new, n, add, a
```

### `azdo team delete [ORG:]PROJECT/TEAM [flags]`

Delete a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-y, --yes               Skip confirmation prompt
```

Aliases

```
d, del, rm
```

### `azdo team list [ORG:]PROJECT [flags]`

List teams in a project.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int     Maximum number of teams to return across all pages (client-side; 0 = unlimited)
    --mine              Return only teams the current user is a member of
    --skip int          Number of teams to skip (server-side)
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
    --top int           Maximum number of teams to return per page (server-side; 0 = server default)
```

Aliases

```
ls, l
```

### `azdo team member <command>`

Manage members of a team.

#### `azdo team member add [ORG:]PROJECT/TEAM [flags]`

Add one or more members to a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-u, --user strings      Members to add. Accepts a descriptor, email, principal name, SID, or identity ID. Pass the flag multiple times to add several members.
```

Aliases

```
a
```

#### `azdo team member list [ORG:]PROJECT/TEAM [flags]`

List members of a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --max-items int     Maximum number of members to return across all pages (client-side; 0 = unlimited)
    --skip int          Number of members to skip (server-side)
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
    --top int           Maximum number of members to return per page (server-side; 0 = server default)
```

Aliases

```
members, ls, l
```

#### `azdo team member remove [ORG:]PROJECT/TEAM [flags]`

Remove one or more members from a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
-u, --user strings      Members to remove. Accepts a descriptor, email, principal name, SID, or identity ID. Pass the flag multiple times to remove several members.
-y, --yes               Skip the confirmation prompt.
```

Aliases

```
r, rm, del, d
```

### `azdo team show [ORG:]PROJECT/TEAM [flags]`

Show details of a team.

```
-q, --jq expression     Filter JSON output using a jq expression
    --json fields[=*]   Output JSON with the specified fields. Prefix a field with '-' to exclude it.
-t, --template string   Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
s
```

### `azdo team update [ORG:]PROJECT/TEAM [flags]`

Update a team's name and/or description.

```
    --description string   New description of the team
-q, --jq expression        Filter JSON output using a jq expression
    --json fields[=*]      Output JSON with the specified fields. Prefix a field with '-' to exclude it.
    --name string          New name of the team
-t, --template string      Format JSON output using a Go template; see "azdo help formatting"
```

Aliases

```
u
```



### See also

* [azdo](./azdo.md)
