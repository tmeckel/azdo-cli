## Command `azdo boards work-item relation list-type`

```
azdo boards work-item relation list-type [ORG:]PROJECT [flags]
```

List the relation (link) types supported in the Azure DevOps
organization. Each entry includes a friendly name and its
reference name; use the friendly name with 'add' and 'remove'.


### Options


* `-q`, `--jq` `expression`

	Filter JSON output using a jq expression

* `--json` `fields`

	Output JSON with the specified fields. Prefix a field with &#39;-&#39; to exclude it.

* `--max-items` `int` (default `0`)

	Maximum number of relation types to display.

* `-t`, `--template` `string`

	Format JSON output using a Go template; see &#34;azdo help formatting&#34;


### ALIASES

- `lt`
- `list-types`

### JSON Fields

`_links`, `attributes`, `enabled`, `isDirectory`, `name`, `referenceName`, `resourceSubType`, `url`, `usage`

### Examples

```bash
# List work item relation types for a project in the default organization
azdo boards work-item relation list-type Fabrikam

# List work item relation types for a project in an explicit organization
azdo boards work-item relation list-type myorg:Fabrikam

# Export relation types as JSON
azdo boards work-item relation list-type Fabrikam --json name,referenceName,enabled,usage
```

### See also

* [azdo boards work-item relation](./azdo_boards_work-item_relation.md)
