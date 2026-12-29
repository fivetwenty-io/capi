# Enhanced Route Management

Enhanced route management provides advanced capabilities for route sharing and ownership transfer between spaces.

## Commands

```bash
# Share a route with one or more spaces
capi routes share ROUTE_GUID_OR_URL SPACE_GUID [SPACE_GUID...]

# Remove route sharing from a space
capi routes unshare ROUTE_GUID_OR_URL SPACE_GUID

# Transfer route ownership to a different space
capi routes transfer ROUTE_GUID_OR_URL SPACE_GUID

# List spaces that a route is shared with
capi routes list-shared ROUTE_GUID_OR_URL
```

After a transfer, the space that owned the route keeps access to it as a shared space. Run `capi routes unshare` to remove that access.

## Examples

```bash
# Share a route with multiple spaces
capi routes share myapp.example.com space1-guid space2-guid

# Transfer route ownership
capi routes transfer myapp.example.com new-owner-space-guid

# See which spaces have access to a route
capi routes list-shared myapp.example.com

# Remove sharing from a specific space
capi routes unshare myapp.example.com space2-guid
```

## Listing an App's Routes in Go

`Routes().ListForApp` lists the routes that point to an app. With include options, the same request also returns the related domains, spaces, organizations, and route policies:

```go
routes, err := client.Routes().ListForApp(ctx, appGUID, nil,
    capi.RouteIncludeDomain, capi.RouteIncludeSpaceOrganization)
if err != nil {
    return err
}

included, err := capi.RouteIncludedFrom(routes)
if err != nil {
    return err
}

for _, domain := range included.Domains {
    fmt.Println(domain.Name)
}
```

- `include` on this endpoint needs CF API V3 3.241.0 (capi-release 1.256.0). Earlier versions ignore it and return no included resources. With those, use `Routes().List` and `capi.WithRouteAppGUIDs(appGUID)`, which takes the same include options.
- Domains, organizations, and route policies that the user cannot read are left out, so a route's domain or organization can be missing from the result.

## Use Cases

- **Multi-tenancy**: Share routes between development and staging spaces
- **Blue-green deployments**: Transfer route ownership during deployments
- **Access management**: Control which spaces can use specific routes

## Output Formats

All commands support three output formats:

```bash
# Human-readable table (default)
capi routes list-shared myapp.example.com

# JSON for automation and scripting
capi routes list-shared myapp.example.com --output json

# YAML for configuration management
capi routes list-shared myapp.example.com --output yaml
```

## Integration Examples

### Development Workflow

```bash
# Development setup
capi target -o my-org -s development

# Share routes between environments
capi routes share my-app-dev.example.com staging-space-guid
```

## Security Considerations

- **Permissions**: All operations respect Cloud Foundry RBAC permissions
- **Authentication**: All operations require proper CF authentication
- **Audit Trail**: Operations are logged in CF audit events

## Troubleshooting

### Common Issues

**Permission Denied:**
```bash
Error: insufficient permissions to perform operation
Solution: Ensure you have appropriate space/org roles
```

**Resource Not Found:**
```bash  
Error: route 'myapp.example.com' not found
Solution: Check route URL and ensure it exists
```

### Getting Help

```bash
# Get help for any command
capi routes --help  

# Get detailed help for subcommands
capi routes share --help
capi routes transfer --help
```

## API Compatibility

All implemented features are compatible with Cloud Foundry API v3.241.0 and follow the official CF API specification for:

- `/v3/routes/{guid}/relationships/shared_spaces` - Route sharing
- `/v3/apps/{guid}/routes` - Routes of an app

For complete API documentation, see the [Cloud Foundry API v3 specification](https://v3-apidocs.cloudfoundry.org/).