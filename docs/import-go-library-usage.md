# How to Import and Use the CAPI Client

## Installation

### Install as a Library

```bash
go get github.com/fivetwenty-io/capi/v3@v3.241.1
```

### Install the CLI Tool

```bash
go install github.com/fivetwenty-io/capi/v3/cmd/capi@v3.241.1
```

After installation, the `capi` command will be available in your `$GOPATH/bin` or `$HOME/go/bin`.

## Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/fivetwenty-io/capi/v3/pkg/capi"
    "github.com/fivetwenty-io/capi/v3/pkg/cfclient"
)

func main() {
    // Configure the client
    config := &capi.Config{
        APIEndpoint: "https://api.cf.example.com",
        
        // Authentication options (choose one):
        // Option 1: Access token
        AccessToken: "your-access-token",
        
        // Option 2: Username/Password
        // Username: "user@example.com",
        // Password: "password",
        
        // Option 3: Client credentials
        // ClientID:     "your-client-id",
        // ClientSecret: "your-client-secret",
    }
    
    ctx := context.Background()

    // Create the client
    client, err := cfclient.New(ctx, config)
    if err != nil {
        log.Fatal(err)
    }

    // List organizations
    orgsResp, err := client.Organizations().List(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d organizations\n", len(orgsResp.Resources))
    
    // List spaces
    spacesResp, err := client.Spaces().List(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d spaces\n", len(spacesResp.Resources))
    
    // Get an app by GUID
    app, err := client.Apps().Get(ctx, "app-guid")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("App: %s\n", app.Name)
}
```

## Advanced Features

### Pagination

```go
// Use query parameters for pagination
params := capi.NewQueryParams()
params.PerPage = 50
params.OrderBy = "name"

orgsResp, err := client.Organizations().List(ctx, params)
```

### Filtering

```go
params := capi.NewQueryParams()
params.WithFilter("organization_guids", "org-guid")
spacesResp, err := client.Spaces().List(ctx, params)
```

## Versioning

Each release of this module (fw-capi) targets one CF API V3 version. The Cloud Controller in a capi-release serves that API. The major and minor numbers of fw-capi match the CF API version; its patch number is for client-only changes. capi-release has its own numbering. One fw-capi release can cover several CF API versions, so a gap in its numbers is not a missed version.

Last evaluated: CF API V3 3.241.0 on 2026-12-29

| CF API V3 | Contained in capi-release | fw-capi |
|---|---|---|
| 3.241.0 | 1.256.0 (2026-12-29) | 3.241.0 and 3.241.1 (2026-12-29) |
| 3.239.0–3.240.0 | 1.254.0–1.255.0 (2026-12-04 to 2026-12-17) | 3.240.0, 3.240.1 and 3.240.2 (2026-12-24), 3.240.3 (2026-12-29) |
| 3.237.0–3.238.0 | 1.252.0–1.253.0 (2026-11-12 to 2026-12-01) | 3.238.0 (2026-12-01), 3.238.1 (2026-12-09), 3.238.2 (2026-12-24) |
| 3.230.0–3.236.0 | 1.245.0–1.251.0 (2026-09-04 to 2026-10-30) | 3.236.0 (2026-10-30), 3.236.1 (2026-11-11), 3.236.2 (2026-11-19) |
| 3.226.0–3.229.0 | 1.241.0–1.244.0 (2026-07-31 to 2026-09-03) | 3.229.0 and 3.229.1 (2026-09-03), 3.229.2 (2026-09-15) |
| 3.223.0–3.225.0 | 1.238.0–1.240.0 (2026-06-24 to 2026-07-16) | 3.225.0 (2026-07-16), 3.225.1 (2026-07-20) |

See [CF API V3 versions](cf-api-versions.md) for older releases.

capi-release 1.255.0 (CF API V3 3.240.0) is the last one with the
`cc.temporary_enable_v2` property, which lets an operator turn CF API V2 back
on. capi-release 1.256.0 (CF API V3 3.241.0) removes the property, and V2 stays
off. This client uses only V3, so it works with V2 on or off.

Current version: **v3.241.1** (implements CF API v3.241.0)

To import a specific version:
```bash
go get github.com/fivetwenty-io/capi/v3@v3.241.1
```

For the latest version:
```bash
go get github.com/fivetwenty-io/capi/v3@latest
```

## Package Structure

- `pkg/capi` - Core types and interfaces
- `pkg/cfclient` - Client factory and implementation