# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [3.241.1] - 2026-12-29

> **Versions:** fw-capi 3.241.1 · targets CF API V3 3.241.0 · contained in
> capi-release 1.256.0

Applying a manifest with `Manifests()` and `capi manifests` works, failed jobs
and failed log reads say what went wrong, and two new settings limit how
requests are retried. Both settings are off by default, so existing callers see
no change in how requests are retried.

### Added

- `Config.SkipWriteRetries` stops POST and PATCH requests from being sent
  again after a 5xx or a connection error. The default is unchanged: these
  requests are retried, so a create that CF finished before the failure can
  be sent twice, and end in a duplicate or a "name taken" error. Set it to
  get the first error instead. Rate-limited requests (429) are still retried.
- `capi.ErrJobFailed` and `capi.JobFailedError` let a program tell a failed job
  from other errors of `Jobs().PollUntilComplete`, and read CF's error codes
  and titles from the error. The message text is unchanged.
- `Config.MaxRateLimitWait` limits how long the client waits when CF refuses a
  request with a 429 and names the wait in `Retry-After`. When CF asks for
  longer, the caller gets the 429 error at once. The default is unchanged: the
  client waits as long as CF asks, which `RetryWaitMax` does not limit.
- `Apps().ClearBuildpackCacheJob` clears an app's buildpack cache and returns
  the job, so a program can wait for it. `Apps().ClearBuildpackCache` is
  unchanged. A program with its own implementation of `capi.AppsClient`, such
  as a test fake, must add the method.

### Fixed

- `Manifests().ApplyManifest` and `capi manifests apply` work. The manifest
  was sent base64-encoded, which CF refuses, and the job link CF returns, an
  absolute URL, could not be read. `Spaces().ApplyManifest` was not affected.
- `Manifests().CreateManifestDiff` and `capi manifests diff` send the manifest
  as YAML too.
- `capi manifests apply --wait` reports the result instead of crashing when
  the job completes.
- `Jobs().Get` and `Jobs().PollUntilComplete` accept the job that
  `ServiceBrokers().Update` returns when CF finishes the update at once. CF has
  no such job, so waiting for it failed with a 404.
- `Apps().GetRecentLogs` and `capi apps logs` say why Log Cache could not be
  read, such as a 401 or a refused connection. Every failed read ended in the
  same unrelated error, "parsing log cache response: json: cannot unmarshal
  array", and `errors.Is` could not match it.

## [3.241.0] - 2026-12-29

> **Versions:** fw-capi 3.241.0 · targets CF API V3 3.241.0 · contained in
> capi-release 1.256.0

`GET /v3/apps/:guid/routes` now takes `include`, so one request returns an
app's routes with their domains, spaces, organizations, and route policies.
`Routes().ListForApp` has had the options since 3.238.2, and this is the first
CF API version that answers them. It is also the first version where CF API V2
cannot be turned on. The Go API is unchanged from 3.240.3.

### Added

- The route guide shows how to list an app's routes with included resources.

### Changed

- `Routes().ListForApp` documents that `include` needs CF API V3 3.241.0. A
  test now covers all four include values.
- The feature guides state compatibility with CF API v3.241.0.
- Server behavior changes in 3.241.0 that callers may see:
  - CF API V2 is off for good. capi-release 1.256.0 removes the
    `cc.temporary_enable_v2` property, and the links from `GetRoot` never
    contain `cloud_controller_v2`. This client makes no V2 requests. For a
    foundation that still needs V2, stay on capi-release 1.255.0; fw-capi
    3.240.3 targets its CF API version.
  - Included domains and organizations that the user cannot read are left out
    of route responses: the route list, a single route, and an app's routes.
    A route's domain or organization can be missing from the included
    resources.

## [3.240.3] - 2026-12-29

> **Versions:** fw-capi 3.240.3 · targets CF API V3 3.240.0 · contained in
> capi-release 1.255.0

The release for the last CF API version that can still serve V2.
capi-release 1.255.0 is the last one with the `cc.temporary_enable_v2`
property; capi-release 1.256.0 (CF API V3 3.241.0) removes it. The
`capi stacks update` command now works. The Go API is unchanged from 3.240.2.

### Added

- `capi stacks update` has `--description`, `--state`, and `--state-reason`
  flags. Setting the description needs CF API V3 3.237.0.
- `docs/cf-api-versions.md` lists which CF API V3 version each release
  targets and which capi-release contains it. The import guide shows the
  last six months.
- The changelog has a section for 3.225.1, which was missing.
- Tests cover custom stacks (experimental, CF API V3 3.237.0): a `docker://`
  stack with registry credentials, on an app and in a manifest. The
  `Lifecycle` documentation describes them.

### Fixed

- `capi stacks update` sent an empty update and reported success without
  changing anything. It now returns an error when no flag is given.

## [3.240.2] - 2026-12-24

App actions and process scaling return the resource the API sends, and the
app events command shows real events. The CF API version this release
targets is unchanged at 3.240.0.

### Changed

- **Breaking:** `Apps().Start`, `Stop`, and `Restart` return the updated
  `*App`, and `Processes().Scale` returns the updated `*Process`. They used
  to return a `*Job` that was always nil, because the API starts no job for
  these requests. Code that polled the job must stop doing so, and must not
  pass the GUID of the returned app or process to `Jobs()`. To follow the
  instances as they start or stop, read `Processes().GetStats` or
  `GetStatsForApp`.
- `capi apps events` shows the audit events of the app, newest first. It
  used to print made-up samples. `--max 0` shows every event, and the JSON
  and YAML output is now a list of audit events.
- `capi audit-events list` has a `--target-guids` flag in place of
  `--target-types` and `--actor-types`. The API rejects those two filters,
  so using them always failed.

### Fixed

- `capi apps start`, `stop`, `restart`, and `scale` no longer crash after
  the request succeeds.
- `capi apps scale` prints the scale the API reports.
- The Go examples in the README and the import guide compile again, and
  the README no longer describes a client cache setting that does not
  exist.

## [3.240.1] - 2026-12-24

Adds the CF API endpoints the client was missing and corrects request and
response types that did not match what the API sends or accepts. Many of
these corrections change the Go API, and each one is marked
**Breaking:**. The CF API version this release targets is unchanged at
3.240.0.

### Added

- App-scoped process methods: `Processes().ListForApp`, `GetForApp`,
  `UpdateForApp`, `ScaleForApp`, `GetStatsForApp`, and
  `TerminateInstanceForApp`. They address a process by its app and type,
  so callers no longer need to look up the process GUID first.
- `Sidecars().CreateForApp` and `ListForApp` are new, with matching
  `capi sidecars` commands for creating a sidecar and listing an app's
  sidecars.
- `Packages().ListForApp` lists the packages of an app.
- `ServiceInstances().GetPermissions` and `GetSharedSpacesUsageSummary` are
  new. `ServiceInstanceSharedSpacesUsageSummary` and `SharedSpaceUsage`
  replace the unused `ServiceInstanceUsageSummary` and
  `ServiceInstanceUsageData`.
- `Nullable[T]` is a new type for update fields that can be left unchanged,
  set, or cleared. The zero value is not sent, `NewNullable(v)` sets a
  value, and `Null[T]()` sends null.
- `capi services update --tags ""` removes all tags.
- `OrganizationCreateRequest.Suspended` creates an organization in a
  suspended state.
- `RouteDestination` decodes `CreatedAt` and `UpdatedAt`. Leave both nil
  in requests.
- `Info.OSBAPIVersion` reports the Open Service Broker API version.
- **Breaking:** `Relationship` and `ToManyRelationship` decode `Links`.
  Leave it nil in requests, because the API rejects it there. Unkeyed
  literals need a second value, and `ToManyRelationship` no longer
  converts directly to types such as `SecurityGroupBindRequest`, so copy
  `Data` instead.
- `TaskCreateRequest.User`, `BuildCreateRequest.EnvironmentVariables`,
  `BuildUpdateRequest.Error` and `.Lifecycle`, and
  `PackageUpdateRequest.Username` and `.Password` are new fields.
- `ProcessStatsDetail` now decodes `InstanceGUID`, `InstanceInternalIP`,
  `Routable`, and `LogRateLimit`.
- `Process.ProcessInstances` holds the instances embedded by
  `ProcessEmbedInstances`.
- `Packages().UploadWithResources` uploads a package that reuses files the
  platform already has. **Breaking:** other implementations of
  `PackagesClient` must add the method.
- `AppRelationships.CurrentDroplet` holds the current droplet of an app.
  **Breaking:** an unkeyed `AppRelationships` literal must add the field.
  Leave it nil in a create request.

### Changed

- **Breaking:** the `ProcessesClient`, `SidecarsClient`, `PackagesClient`,
  and `ServiceInstancesClient` interfaces gained the methods listed above,
  so other implementations, such as test stubs, must add them.
- **Breaking:** `Routes().TransferOwnership` returns only an error, because
  the API sends no body.
- **Breaking:** `ServiceInstances().ListSharedSpaces` returns a
  `*ToManyRelationship`.
- **Breaking:** `IsolationSegments().ListSpaces` takes no query parameters
  and returns a `*ToManyRelationship`. The API sends only space GUIDs, so
  the old result was always empty.
- `capi isolation-segments list-spaces` no longer has the `--all` and
  `--per-page` flags, which did nothing.
- **Breaking:** `SpaceQuotaClient.GetQuota` returns `*SpaceQuotaV3`. A
  space without a quota returns an error that wraps `ErrNotFound`.
- **Breaking:** `SpaceFeatures.SSHEnabled` is now a method, so call
  `SSHEnabled()`. The full list is in `Resources`.
- **Breaking:** `Data` in the shared space types is `[]RelationshipData`,
  so list entries as `{GUID: ...}`.
- **Breaking:** `ServiceInstanceUpdateRequest` takes `Nullable[string]`
  for `SyslogDrainURL` and `RouteServiceURL`,
  `*ServiceInstanceMaintenanceUpdate` for `MaintenanceInfo`, and
  `*ServiceInstanceUpdateRelationships` for `Relationships`. Empty `Tags`
  or `Credentials` now clear the value, and nil leaves it unchanged.
- **Breaking:** `DomainCreateRequest.RouterGroup` is a `*RouterGroupRef`,
  so pass `&RouterGroupRef{GUID: guid}`.
- **Breaking:** `RouteDestinationApp.Process` is a
  `*RouteDestinationProcess`, so set only its `Type`.
- **Breaking:** `RouteUpdateRequest.Options` is a `*RouteOptionsUpdate`.
  Wrap values in `NewNullable`, or use `Null` to remove an option.
- **Breaking:** `SecurityGroupUpdateRequest.GloballyEnabled` is a
  `*SecurityGroupGloballyEnabledUpdate` with `*bool` fields, so set only
  the sides you want to change. An empty `Rules` slice now removes all
  rules.
- **Breaking:** `FeatureFlagUpdateRequest.Enabled` is a `*bool`, and
  `CustomErrorMessage` is a `Nullable[string]`.
- **Breaking:** organization and space quota update requests take
  `*QuotaAppsUpdate`, `*QuotaServicesUpdate`, `*QuotaRoutesUpdate`, and
  `*QuotaDomainsUpdate`. Wrap limits in `NewNullable`, or use `Null` to
  remove a limit.
- **Breaking:** `SpaceCreateRequest.Relationships` is a
  `SpaceCreateRelationships`, which has no quota. Apply the quota after
  creating the space.
- **Breaking:** organization, space, and platform usage summaries share
  the `UsageSummary` type, which replaces `UsageSummaryData` and holds all
  eight counters. `Client.GetUsageSummary` returns
  `*PlatformUsageSummary`. The organization and space summaries gain
  `Links`.
- `Links` leaves out entries that are null on the wire, so a lookup now
  reports false for a service that is not configured.
- **Breaking:** `AppUsageEvent` now follows the API response, with nested
  values built from the new `UsageEvent*` types. Read the organization,
  space, app, process, and state through those values.
- **Breaking:** `ServiceUsageEvent` now follows the API response in the
  same way, and `PreviousState` and `OrganizationName` are gone.
- **Breaking:** `DeploymentCanaryStep` has `InstanceWeight` in place of
  `Instances` and `WaitTime`.
- **Breaking:** `DeploymentStatusDetails.LastHealthyAt` is now
  `LastSuccessfulHealthcheck`.
- **Breaking:** `ProcessStatsDetail.Usage` is nil when the API reports no
  usage. `MemQuota`, `DiskQuota`, `FdsQuota`, and
  `ProcessUsage.CPUEntitlement` are now pointers, so check them for nil.
- **Breaking:** `ProcessUpdateRequest.Command` is a `Nullable[string]`, so
  set it with `capi.NewNullable`, or reset it with `capi.Null[string]()`.
  The new `User` field works the same way.
- **Breaking:** `ProcessUpdateRequest.HealthCheck` and
  `.ReadinessHealthCheck` use new `HealthCheckUpdate` and
  `ReadinessHealthCheckUpdate` types. Only the fields you set are sent,
  and each data field is `Nullable`.
- **Breaking:** `SidecarUpdateRequest.MemoryInMB` is a `Nullable[int]`,
  and `capi.Null[int]()` removes the limit.
- **Breaking:** `ResourceMatch` has `Checksum.Value` and `SizeInBytes` in
  place of `SHA1` and `Size`, and `PackageUploadRequest.Resources` uses it
  too. Files read by `capi resource-matches create --from-file` must use
  the `checksum.value` and `size_in_bytes` keys.

### Removed

- **Breaking:** the `SpaceQuota`, `AppsQuota`, `ServicesQuota`, and
  `RoutesQuota` types are gone. Use `SpaceQuotaV3` and its parts.
- **Breaking:** `Info.CFOnK8s` is gone, because the API never sends it.
- **Breaking:** `AuditEventSpace.Name` and `AuditEventOrganization.Name`
  are gone. Look up the space or organization by GUID.
- **Breaking:** `Deployment.State` is gone. Read `Deployment.Status`
  instead.
- **Breaking:** `App.EnvironmentVariables` is gone. Call
  `Apps().GetEnvVars` instead.
- **Breaking:** `ProcessStats.Pagination` is gone, because the API never
  sends it.
- **Breaking:** `BuildRootfsImage` and `RunRootfsImage` on
  `StackCreateRequest` are gone, as are the `--build-image` and
  `--run-image` flags of the stack create command. The API ignored them.
- **Breaking:** `DropletUpdateRequest.ProcessTypes` is gone, because
  the API rejects it.
- **Breaking:** `PackageResource` is gone. Use `ResourceMatch` instead.

### Fixed

- Transferring a route calls the endpoint that accepts the request.
- Inserting and replacing route destinations send only the fields the API
  accepts, so destinations read from the API can be sent back.
- The plan visibility commands no longer crash.
- `capi isolation-segments entitle-orgs`, `revoke-org`, and `list-spaces`,
  `capi feature-flags list` and `update`, and `capi env-var-groups update`
  failed on every call and now work.
- `capi isolation-segments list-orgs` honors `--all` and `--per-page`.
- `capi apps health-check --type none` is now rejected. It used to report
  success without changing anything.
- Getting, applying, and removing a space quota now call endpoints
  that exist.
- `DeleteUnmappedRoutes` sends `unmapped` as a query parameter.
- Reading space features decodes the list the API sends.
- Binding parameters are now read as a bare object.
- **Breaking:** `RouteReservation.MatchingRoute` is a `bool`, so callers
  read it directly. Checking route reservations no longer fails with a
  parse error.
- Setting one global flag on a security group no longer sends the other,
  and creating a group with only one side bound works.
- Updating a feature flag's error message no longer disables the flag.
- `capi audit-events list` no longer panics on an event without a space,
  and shows space and organization GUIDs.
- Creating a deployment from a revision sends only the revision GUID.
- A `Lifecycle` with nil data sends an empty object, and an empty type is
  left out, so docker lifecycles are no longer rejected.

## [3.240.0] - 2026-12-24

Targets CF API 3.240.0 (capi-release 1.255.0) and covers 3.239.0 and
3.240.0. Neither version changes the API reference, and the library's Go
API is unchanged from 3.238.2. The server-side changes are listed below
because callers may notice them.

### Changed

- The feature guides state compatibility with CF API v3.240.0. The
  3.239.0 and 3.240.0 references are identical to 3.238.0, so they add no
  endpoints, fields, parameters, or manifest keys.
- Server behavior changes in 3.239.0 and 3.240.0 that need no client code
  but that callers may see:
  - A manifest diff entry for an app's whole `env` block carries its
    redacted value as the map `{"keys": "[PRIVATE DATA HIDDEN]"}` instead
    of a string. `ManifestDiffEntry.Value` is an `any` and decodes both
    forms, which a test now covers, but code that asserts a string there
    has to handle the map. (3.239.0)
  - Creating a task from a template process that belongs to another app
    now fails with `ProcessNotFound`. (3.240.0)
  - Routes requested with `include=route_policies` return only the
    policies of routes in spaces where the caller may read route policies.
    Callers with global read access still see all of them. (3.240.0)

## [3.238.2] - 2026-12-24

One additive route method, plus routine Go and dependency updates.
`Routes().ListForApp` lists the routes that point to an app. The CF API
version this release targets is unchanged at 3.238.0.

### Added

- `Routes().ListForApp` lists the routes that have a destination pointing
  to an app (`GET /v3/apps/:guid/routes`). It takes the same options as
  `Routes().List`. CF API versions that do not support `include` on this
  endpoint accept the parameter and return no included resources; use
  `Routes().List` with `WithRouteAppGUIDs` to get them from those versions.
  Code that implements the `RoutesClient` or `RouteCRUDClient` interface
  needs to add the method.

### Changed

- The module's `go` directive moves from 1.27.3 to 1.27.5, the current Go
  release. Consumers now need Go 1.27.5 or later to build.
- Dependencies updated to their latest releases within their current major
  versions, including `go-uaa` v0.5.4, `go.yaml.in/yaml/v3` v3.0.6,
  `golang.org/x/oauth2` v0.38.0, `golang.org/x/term` v0.49.0, and
  `golang.org/x/text` v0.45.0.
- `go-uaa` v0.5.4 accepts a UAA client whose `resource_ids` is a single
  string instead of an array.
- The CLI's help text shows boolean flags as `--verbose[=true|false]`,
  which comes from `pflag` v1.1.0. The flags work as before.

## [3.238.1] - 2026-12-09

One additive client option and one TLS fix. `Config.TLSMinVersion` lets a
caller raise the minimum TLS version for every connection the client
opens, and log-cache requests now use the client's TLS settings instead
of the default HTTP client. Callers that leave the option unset see no
change on API, token or discovery connections. The CF API version this
release targets is unchanged at 3.238.0.

### Added

- `Config.TLSMinVersion` sets a minimum TLS version (for example
  `tls.VersionTLS13`) for every connection the client opens: UAA
  discovery, token requests, and API requests. It applies with or without
  `CACertPEM`. The effective minimum is never below TLS 1.2, and zero
  keeps the existing behavior.

### Changed

- Log-cache requests (`GetRecentLogs` and the log streaming calls) now use
  the client's TLS settings (`TLSMinVersion`, `CACertPEM`, `SkipTLSVerify`)
  instead of the default HTTP client, so a private CA is trusted there too.

## [3.238.0] - 2026-12-01

Targets CF API 3.238.0 (capi-release 1.253.0) and covers 3.237.0 and
3.238.0. The one request change is a stack's description, which can now
be updated. The other changes are server-side, listed below because
callers may notice them.

### Added

- `StackUpdateRequest` gains `Description` (`description`), so
  `Stacks().Update` can set a stack's description. The API limits it to
  250 characters; nil leaves it unchanged. (CF API v3.237.0)

### Changed

- The feature guides state compatibility with CF API v3.238.0. The
  3.237.0 and 3.238.0 references add no manifest keys.
- Server behavior changes in 3.237.0 and 3.238.0 that need no client code
  but that callers may see:
  - Custom stacks (experimental, behind the `diego_custom_stacks` feature
    flag): an app's lifecycle `stack`, and the manifest `stack` key, can be
    a `docker://` image URI, with registry credentials in the lifecycle
    `credentials` map. Both are strings or maps in the client already, so
    they pass through; the client has no test for them yet. (3.237.0)
  - A database error in the request middleware returns 503 instead of a
    raw 500. The client maps it to `ErrServerError` and retries it.
    (3.237.0)
  - An expired token can no longer be replayed on v3 upload endpoints.
    (3.237.0)
  - Manifest diffs hide credential maps, service binding parameters, and
    environment variable values. (3.238.0)

## [3.236.2] - 2026-11-19

Two error-handling fixes and one additive error type. A user-provided
service instance delete no longer fails on CF's 204, a 5xx that outlasts
the retries keeps its sentinel, status and CF error envelope, and every
mapped error carries its HTTP status as a `*StatusError`. Callers that
use `errors.Is` or `errors.As` need no change. The CF API version this
release targets is unchanged at 3.236.0.

### Added

- `capi.StatusError` carries the HTTP status of a CF API error response.
  Every error `MapHTTPError` returns, and so every 4xx or 5xx error from
  the client, is now a `*StatusError`; read the status with
  `errors.As(err, &statusErr)` and `statusErr.StatusCode`. It works
  whatever the body was, including a CF v3 error envelope, whose message
  has no "(status NNN)" text, and a 5xx that outlasted its retries. Its
  `Error` and `Unwrap` pass through, so messages and `errors.Is` /
  `errors.As` checks on the sentinels and `*capi.ResponseError` behave as
  before.

### Fixed

- `ServiceInstances().Delete` returns `(nil, nil)` when CF answers 204 No
  Content. CF deletes a user-provided service instance synchronously, with
  204 and no `Location` header, even without purge; the client returned
  "no Location header on async delete response" after CF had already
  deleted the instance. A 202 without `Location` is still an error. This
  matches `ServiceCredentialBindings().Delete` and
  `ServiceRouteBindings().Delete`.
- A 5xx or 429 that is still failing when retries run out now returns the
  same error shape as a 4xx: it satisfies `errors.Is(err,
  capi.ErrServerError)` (or `capi.ErrRateLimited`), the returned
  `*Response` keeps the status and body, and a CF v3 error envelope in the
  body is reachable through `errors.As` as a `*capi.ResponseError`. Before,
  the retrying HTTP client dropped the last response and returned a bare
  "giving up after N attempt(s)" error, so callers could not tell a CF 5xx
  from a network failure. Retry count and backoff are unchanged. A
  transport failure with no response still returns a "giving up after N
  attempt(s)" error wrapping the underlying cause.

## [3.236.1] - 2026-11-11

### Added

- `Client` gains `Raw`, which sends a request to an endpoint the typed
  methods do not cover and returns the status, headers, and body as a
  `RawResponse`. It uses the client's authentication, token refresh, and
  retries. Any HTTP status comes back to the caller instead of an error.
  A body longer than `RawMaxResponseBytes` (16 MiB) is cut at that size
  and marked `Truncated`.
- `RawRequest.Path` must be an absolute path such as `/v3/apps`. A path
  with a scheme, host, user information, query string, fragment,
  backslash, control character, or `..` segment returns
  `ErrRawInvalidPath`, and a bad method returns `ErrRawInvalidMethod`.
- A raw request does not follow a redirect to another origin. It returns
  `ErrRawRedirectRefused` and does not retry.

### Changed

- `Raw` is a new method on the exported `Client` interface, so a type
  outside this module that implements `Client` must add it.

## [3.236.0] - 2026-10-30

Targets CF API 3.236.0 (capi-release 1.251.0) and covers the 3.230.0 through
3.236.0 range. Only 3.236.0 changes the API reference, by adding
private-buildpack credentials to the manifest and the buildpack lifecycle.
The six releases before it carried server-side changes only, listed below
because callers may notice them. The manifest types were also checked
against the 3.236.0 app manifest reference, which turned up several type
corrections. Three of them change exported types, and each says what to
change.

### Added

- `ManifestApplication` gains `Credentials` (`credentials`) and
  `CNBCredentials` (the backward-compatible alias, YAML `cnb-credentials`,
  JSON `cnb_credentials`), keyed by host, for private buildpacks and
  buildpack images. Entries are `ManifestCredential` values holding a
  username and password, or a token for the cnb lifecycle. The API rejects
  a manifest that sets both keys. (CF API v3.236.0)
- `ManifestCredentials` holds one of four states. The zero value omits the
  key and keeps stored credentials. `NewManifestCredentials` builds a host
  map, and an empty map marshals as `{}`. `ClearManifestCredentials()`
  sends an explicit `null`, which clears stored credentials. The `***`
  that a generated manifest returns in place of stored credentials decodes
  with `Redacted` set and marshals back as `***`, which the API rejects on
  apply, so reset or replace the field before applying a generated
  manifest. `RedactedManifestCredentials` names the placeholder, and
  marshaling the zero value outside an `omitempty` or `omitzero` field
  returns `ErrManifestCredentialsUnset` instead of a `null` that would
  clear by accident.
- One decoding limitation applies to the credentials keys. A YAML `null`,
  whether written directly or reached through an alias or merge key,
  decodes as the zero value, because the YAML decoder never calls an
  unmarshaler for a null. Re-marshaling such a manifest omits the key and
  keeps stored credentials. A JSON `null` decodes as cleared. Set
  `ClearManifestCredentials()` in code when a clear has to survive a
  round-trip.
- `ManifestApplication` gains the reference keys it was missing:
  `lifecycle`, `features`, `default-route`,
  `health-check-invocation-timeout`, and the deprecated `buildpack`.
  `ManifestProcess` gains `user`, `timeout`, and
  `health-check-invocation-timeout`. `ManifestRoute` gains `options` as a
  map, because `hash_balance` may be written as a number or a string.
  Decoding dropped all of these keys before, and the reference example
  manifest and the example generated manifest now decode under strict
  decoding.
- `lifecycle.data.credentials` for the buildpack lifecycle already passes
  through the untyped `Lifecycle.Data` map on app create and update. The
  type documentation now says so. Stored credentials read back as the
  string `***` and the key is absent while none are stored, so callers
  should decode the value as `any`. Omitting the key keeps stored
  credentials, and `Data: map[string]any{"credentials": nil}` clears them.
  (CF API v3.236.0)

### Changed

- **Breaking:** `ManifestApplication.DockerImage` and `DockerUsername` are
  replaced by `Docker *ManifestDocker`, with `Image` and `Username` fields.
  The reference types `docker` as an object, and the generate manifest
  endpoint returns `docker: {image, username}`. The old string under
  `docker` failed to decode that, and `docker-username` is not a manifest
  key. Replace `DockerImage: img, DockerUsername: user` with
  `Docker: &capi.ManifestDocker{Image: img, Username: user}`.
- **Breaking:** `ManifestMetadata.Labels` and `ManifestMetadata.Annotations`
  are now `map[string]*string` (previously `map[string]string`), matching
  `Metadata` on the resource types. A manifest removes a label by giving it
  a null value, and the old maps turned that into an empty string. Build
  the maps with `StringMap` and read them with `StringValue`.
- **Breaking:** `ManifestSidecar.Memory` is now `ManifestSidecarMemory`, a
  string type that marshals a digits-only value as an integer and anything
  else as a string, so both `memory: 800` and `memory: 800M` round-trip.
  String constants still assign directly, and string variables need a
  `capi.ManifestSidecarMemory(v)` conversion. `Command` and `ProcessTypes`
  gain `omitempty`.
- A `ManifestService` with only `Name` set now marshals as the plain
  service name, the form the generate manifest endpoint returns. The API
  accepts both forms, so this changes the bytes on the wire but not their
  meaning.
- `.golangci.yml` configures `gomodguard_v2` to block `gopkg.in/yaml.v3`
  in favor of `go.yaml.in/yaml/v3`.
- The manifest guide documents the credentials states and their YAML
  limitation, shows how to apply a `capi.Manifest` through `ApplyManifest`,
  and scopes its compatibility claim to the CLI commands, which pass
  manifests through untouched. Every guide now states compatibility with
  CF API v3.236.0.
- Server behavior changes between 3.230.0 and 3.236.0 that need no client
  code but that callers may see:
  - Clock jobs now recover stuck service operations. A service instance or
    binding whose `last_operation` stays in progress for too long is
    marked failed, and stuck instance and binding deletes are enqueued
    again. (3.231.0)
  - `PATCH /v3/processes/:guid` and `POST /v3/builds` now check the
    caller's space role, so users who could previously succeed may receive
    403. (3.233.0)
  - `GET /v3/service_instances/:guid/permissions` returns 404 instead of
    200 for a user with no access. (3.233.0)
  - `PATCH /v3/service_brokers/:guid` with a URL on a different origin now
    requires `authentication` in the same request. (3.233.0)
  - Audit events redact sensitive manifest and service binding data for
    roles without `read_sensitive_data`, and redact credentials in request
    metadata. (3.232.0 and 3.234.0)
  - A concurrent request limiter can answer 429 when an operator enables
    it. The client already retries 429 with backoff, with or without
    `Retry-After`. (3.235.0)
  - Package upload now runs as a pollable job on the server. The upload
    response is still the package, so the client is unchanged. (3.236.0)
- The public nginx routing became an explicit allowlist in 3.234.0. Every
  path the client calls under `/v3` stays routed.
- The module's `go` directive moves from 1.26.0 to 1.27.3, the current Go
  release. Consumers now need Go 1.27.3 or later to build.
- Dependencies updated to their latest releases, including `go-uaa` v0.5.1,
  `tablewriter` v1.1.5, `golang.org/x/term` v0.47.0, and `golang.org/x/text`
  v0.43.0. No behavioural change.
- YAML handling moves from the archived `gopkg.in/yaml.v3` to its maintained
  fork `go.yaml.in/yaml/v3` v3.0.5, a drop-in import path change. Marshal,
  unmarshal, and error output compared identical on representative inputs.

### Deprecated

- `ManifestApplication.HealthCheckTimeout` and
  `ManifestProcess.HealthCheckTimeout`. The API rejects
  `health-check-timeout` on a process and ignores it at the app level, so
  use `Timeout` instead.
- `ManifestApplication.Buildpack`, which the reference replaces with
  `Buildpacks`. It stays so that manifests using `buildpack` still decode
  and round-trip.

### Fixed

- `Manifest.Version` is now `omitempty`, so a manifest built without a
  version no longer marshals `version: 0`, which the API rejects. Set
  `Version: 1` or leave it unset.
- `ManifestService` decodes a plain string as the service name in YAML and
  JSON, so manifests that list services by name decode. That includes every
  generated manifest that has services.
- A docker manifest, a manifest that removes a label with `null`, and a
  manifest with integer sidecar memory now decode and round-trip, through
  the type changes above.

## [3.229.2] - 2026-09-15

One additive change to the role API, plus routine dependency updates. The
client can now name a user by username and origin where it previously had to
supply a GUID; exported Go types gain fields but no existing caller changes.
The CF API version this release targets is unchanged at 3.229.0.

### Added

- `RelationshipData` gains `Username` and `Origin` so a role's user
  relationship can name the user instead of giving a GUID, as CF API
  `POST /v3/roles` allows ("create a role by username and origin"). Org
  managers may assign org roles this way to users they cannot list via
  `GET /v3/users`. `GUID` is now `omitempty` on the wire so the two forms do
  not collide; every existing caller that sets a GUID marshals unchanged.

### Changed

- Dependencies updated to their latest releases, including `golang.org/x/oauth2`
  v0.37.0, `golang.org/x/term` v0.46.0, `golang.org/x/text` v0.42.0, and
  `golang.org/x/sys` v0.48.0. No behavioural change.

## [3.229.1] - 2026-09-03

Two wire-format corrections found while driving the client against real and
mock foundations. Both change exported Go types; the CF API version this
release targets is unchanged at 3.229.0.

### Added

- `Config.CACertPEM`: PEM-encoded CA certificate(s) appended to the system
  roots for verifying the API and UAA endpoints — the preferred way to talk
  to foundations with self-signed or private-CA certificates, keeping
  verification enabled. Takes precedence over `SkipTLSVerify`. Invalid PEM
  fails fast with `ErrInvalidCACertPEM`.
- `Metadata` helper methods `SetLabel`, `RemoveLabel`, `SetAnnotation`,
  and `RemoveAnnotation` (prefix-aware, matching the CF metadata key
  convention `prefix/name`); `Remove*` marks the key with a nil value so
  the next update deletes it server-side.
- `StringMap` (plain → pointer-valued map) and `StringValue`
  (nil-safe dereference) conversion helpers.

### Changed

- **Breaking:** `Metadata.Labels` and `Metadata.Annotations` are now
  `map[string]*string` (previously `map[string]string`). A nil value
  marshals to JSON `null`, which is how the CF v3 API deletes a metadata
  key on PATCH — the old string-valued maps could not express removal at
  all. Migrate literals with the new `StringMap` helper and reads with
  `StringValue`.
- **Breaking (interface)**: `ServicePlanVisibilityApplyRequest.Organizations`
  and `ServicePlanVisibilityUpdateRequest.Organizations` are
  `[]ServicePlanVisibilityOrg` instead of `[]string`. They marshaled to
  `"organizations": ["guid"]`, which Cloud Controller rejects with
  CF-BadRequest 1004; `POST` and `PATCH /v3/service_plans/{guid}/visibility`
  require `"organizations": [{"guid": "..."}]`, the same shape the read-side
  `ServicePlanVisibility` type already used. Callers that built the slice
  from GUID strings wrap each one in `ServicePlanVisibilityOrg{GUID: g}`;
  the CLI's `services plans visibility apply` and `update` are updated.
  Found against a CF API 3.220.0 foundation.

### Fixed

- `SkipTLSVerify` now applies to token requests and API requests, not just
  UAA discovery (still gated by `CAPI_DEV_MODE`). Previously any client
  call against a self-signed foundation failed at the token fetch with an
  x509 error even though the operator had opted in to skipping
  verification. Requesting `SkipTLSVerify` without the `CAPI_DEV_MODE`
  gate now fails fast at client construction with `ErrSkipTLSOnlyInDev`
  (matching the discovery path) instead of silently verifying.
- Custom-TLS clients (CA cert or gated skip) clone `http.DefaultTransport`
  instead of using a zero-value transport, preserving `HTTPS_PROXY`
  support, HTTP/2, and dial/handshake timeouts, and no longer impose a
  30-second whole-request timeout on API calls.
- `capi isolation-segments get` rendered metadata label/annotation values
  as pointer addresses after the pointer-map change; now prints the
  values.
- The `UpdateVisibility` test decoded the request body back into the struct
  it was encoded from, so it could not see a wire-shape bug. It now decodes
  into an independent mirror of the documented body, and `ApplyVisibility`
  has the same test.

## [3.229.0] - 2026-09-03

Adds support for the CF API 3.226.0–3.229.0 delta (upstream capi-release
1.241.0–1.244.0) and refreshes every Go module dependency.

### Added

- `WithDropletCurrent()` typed list option for `Droplets().List`, sending
  `current=true` so `GET /v3/droplets` returns only each app's current
  droplet across all apps. Combinable with the other droplet filters, for
  example `WithDropletAppGUIDs(...)` to fetch current droplets for many
  apps in one request instead of one call per app. Exposed on the CLI as
  `capi apps droplets --current`. (CF API v3.229.0)

### Changed

- Route policy doc comments now match the 3.226.0 wording: the read-only
  `relationships.app`, `relationships.space`, and
  `relationships.organization` are always present with `data: null`
  unless the source references that resource type; `links` always
  carries `self` and `route` plus `app`, `space`, or `organization` when
  the source references one; the source GUID is not existence-checked at
  creation. No struct or JSON tag changes; decode tests lock in the
  documented shapes. (CF API v3.226.0)
- `Domain.EnforceRoutePolicies` and `Domain.RoutePoliciesScope` doc
  comments say "set at creation only; cannot be changed on update"
  instead of "immutable after creation", matching upstream. (CF API
  v3.226.0)
- Root `/` discovery tolerates `null` `logging`, `log_cache`, and
  `log_stream` links, which Cloud Controller returns since capi-release
  1.241.0 (cloud_controller_ng PR 5117) when those endpoints are
  unconfigured, instead of an empty `href`. This is a server behavior
  change, not a documented API change. UAA/login discovery still returns
  `ErrNoUAAOrLoginURL` when both `uaa` and `login` are null or absent.
  Covered by new tests; no behavior change.
- Dependencies: go-uaa 0.3.5 → 0.5.0, tablewriter 1.0.9 → 1.1.4, cobra
  1.9.1 → 1.10.2, viper 1.20.1 → 1.21.0, testify 1.10.0 → 1.12.1,
  golang.org/x/oauth2 0.28.0 → 0.36.0, golang.org/x/term 0.34.0 → 0.45.0,
  golang.org/x/text 0.24.0 → 0.41.0, plus the transitive graph via
  `go get -u` and `go mod tidy`. `govulncheck` reports no known
  vulnerabilities.

### Fixed

- `docs/app-features.md` listed two misspelled app feature names and a
  nonexistent `log-cache` feature. The supported features are `ssh`,
  `revisions`, `service-binding-k8s`, and `file-based-vcap-services`; the
  doc now also summarizes the upstream "Service binding files" section
  (single `vcap_services` file versus servicebinding.io directory
  projection, mutual exclusivity, size cap, and file-name rules) added
  in CF API v3.226.0.
- README and docs install snippets pointed at `v3.199.0`.

### Notes

- CF API 3.227.0 (capi-release 1.242.0) introduced asynchronous
  recursive delete for apps and service instances behind a Cloud
  Controller config flag (`temporary_enable_async_recursive_delete`).
  The v3 delete endpoints already return `202` with a job `Location`
  header, which this client follows, so no client change is required.
- CF API 3.228.0 (capi-release 1.243.0) carried no API surface changes.

## [3.225.1] - 2026-07-20

Code clean-up. The CF API version this release targets is unchanged at
3.225.0.

### Changed

- Exported signatures and fields spell `interface{}` as `any`, which is the
  same type.
- Lint findings are fixed across the client, the CLI, and the examples.

## [3.225.0] - 2026-07-16

Adds support for the CF API 3.223.0–3.225.0 delta (upstream capi-release
1.238.0–1.240.0).

### Added

- Route policies resource client (`RoutePolicies()`), covering the new
  experimental identity-aware routing endpoints (CF API v3.225.0):
  `Create`, `Get`, `List`, `Update` (metadata only), and `Delete` on
  `/v3/route_policies`. Includes the `RoutePolicy` type with `Source`
  selector helpers (`RoutePolicySourceApp/Space/Organization` and
  `RoutePolicySourceAny`), typed list filters (`WithRoutePolicyGUIDs`,
  `WithRoutePolicyRouteGUIDs`, `WithRoutePolicySpaceGUIDs`,
  `WithRoutePolicySources`, `WithRoutePolicySourceGUIDs`), typed include
  options (`RoutePolicyIncludeRoute`, `RoutePolicyIncludeSource`), and
  `RoutePolicyIncludedFrom` for decoding the `included` block (routes,
  apps, spaces, organizations). New `capi route-policies` CLI command
  group (list/create/get/update/delete).
- `Domain.EnforceRoutePolicies` (`bool`) and `Domain.RoutePoliciesScope`
  (new `RoutePoliciesScope` enum: `any`, `org`, `space`) for
  identity-aware domains, settable on `DomainCreateRequest` and exposed
  via `capi domains create --enforce-route-policies
  --route-policies-scope`. Both fields are immutable after creation and
  omitted from CF responses unless enforcement is enabled. The create
  command validates the flag combinations client-side (scope requires
  enforcement and vice versa; incompatible with `--internal`), and
  `capi domains get` renders both fields when enforcement is on.
  (CF API v3.225.0)
- `RouteIncludeRoutePolicies` include option for route Get/List
  (`include=route_policies`) and `RouteIncludedResources.RoutePolicies`
  for decoding the included policies. (CF API v3.225.0)
- `Space.Suspended` (`bool`) plus `Suspended` fields on
  `SpaceCreateRequest` and `SpaceUpdateRequest`, mirroring the existing
  organization suspension surface; suspended spaces block non-admin
  writes. CLI: `capi spaces create --suspended` and a Status row in
  `capi spaces get`. (CF API v3.224.0)
- Readiness health check fields on manifest types:
  `ReadinessHealthCheckType`, `ReadinessHealthCheckHTTPEndpoint`,
  `ReadinessHealthCheckInterval`, and
  `ReadinessHealthCheckInvocationTimeout` on both `ManifestApplication`
  and `ManifestProcess`, with snake_case JSON and hyphenated YAML tags.
  (CF API v3.223.0 manifest schema)

### Notes

- Verified against CF API 3.223.0–3.225.0 release notes and docs
  (capi-release 1.238.0–1.240.0): the 3.223.0 status-code doc
  alignments (org quota apply, list roles, update user now documented
  as 200 OK) need no client change — response handling accepts any
  2xx status. The 3.224.0 lifecycle-data note (buildpacks may be
  empty, stack may be null for backfilled records) is already
  tolerated by the existing types (`Lifecycle.Data` map,
  `Droplet.Stack *string`).

## [3.222.4] - 2026-06-26

### Added

- Typed `List` entity and enum filter constructors for the endpoints that
  previously exposed only `include`/`fields`/`embed` options: apps, routes,
  spaces, roles, service instances, service plans, service offerings, service
  credential bindings, service route bindings, and processes. Every CF v3 List
  endpoint now offers the full typed filter surface (`WithAppNames`,
  `WithRouteHosts`, `WithServiceInstanceServicePlanGUIDs`, ...). New enum types
  cover their enumerated filters — `AppLifecycleType` (buildpack/cnb/docker),
  `RoleType`, `ServiceInstanceFilterType` (managed/user-provided), and
  `ServiceCredentialBindingType` (app/key) — with `available` boolean filters
  for plans and offerings. Filter and `include` options compose on a single
  `List` call; cross-resource misuse remains a compile error. No interface
  signatures changed: these endpoints already accepted variadic typed options.
- Typed `List` filter options for the remaining CF v3 collection endpoints
  that take resource-specific filters but no `include`: builds, droplets,
  packages, tasks, deployments, organizations, domains, organization quotas,
  space quotas, security groups, isolation segments, service brokers,
  buildpacks, stacks, users, audit events, and app/service usage events.
  Each endpoint exposes a sealed `XListOption` interface with `WithX...`
  constructors for its entity filters (`guids`, `app_guids`, `names`, ...)
  and typed enum constants for its enumerated filters — `BuildState`,
  `DropletState`, `PackageState`, `PackageType`, `TaskState`,
  `DeploymentState`, `DeploymentStatusValue`, `DeploymentStatusReason`,
  `BuildpackLifecycle`, and `ServiceInstanceType`. Cross-resource misuse is a
  compile error. Cross-cutting parameters (`order_by`, `label_selector`,
  `created_ats`, `updated_ats`, pagination) remain on `QueryParams`.
- Typed `include` constructors for service instances
  (`space`, `service_plan`, `service_plan.service_offering`,
  `service_plan.service_offering.service_broker`) and service offerings
  (`service_broker`), satisfying both `Get` and `List` option interfaces.
- `WithTimestampFilter(field, op, t)` helper for relational timestamp
  filters (`created_ats[gt]`, `updated_ats[lt]`, ...), validating the
  operator and emitting RFC3339 values, so callers no longer hand-build
  the bracketed query keys.
- Typed query options across resource clients, making every documented CF v3
  query parameter on these endpoints expressible:
  - Include constants for apps (`space`, `space.organization`), roles
    (`user`, `space`, `organization`), routes (`domain`, `space`,
    `space.organization`), spaces (`organization`), service plans
    (`space.organization`, `service_offering`), service credential bindings
    (`app`, `service_instance`), and service route bindings (`route`,
    `service_instance`). `Get` accepts them directly
    (`Roles().Get(ctx, guid, capi.RoleIncludeSpace)`); `List` accepts them
    after `QueryParams`. Cross-resource misuse is a compile error.
  - `fields[...]` selectors for service instances, service offerings, and
    service plans (`capi.WithServiceInstanceFields(...)` etc.), usable on
    both Get and List.
  - `embed=process_instances` for processes (`capi.ProcessEmbedInstances`).
  - Destination filters for `Routes().ListDestinations`
    (`capi.WithDestinationGUIDs`, `capi.WithDestinationAppGUIDs`).
  - `?purge=true` for `ServiceOfferings().Delete`
    (`capi.PurgeServiceOffering`).
- Typed access to `included` blocks: per-resource `XIncludedResources`
  structs on single-resource responses (`role.Included.Spaces`) and
  `capi.XIncludedFrom(list)` helpers decoding `ListResponse.Included` for
  list responses. The raw `Included` map remains available as an escape
  hatch for unmapped include types.
- `IsolationSegmentsClient.ListOrganizations`/`ListSpaces` accept
  `*QueryParams` (names/guids/paging filters per CF v3 docs).
- CLI command behavior tests: a reusable harness drives real cobra command
  trees through a client seam, captures stdout, and asserts on parsed
  arguments, client calls, rendered output, and error propagation (covering
  `sidecars get`/`delete` and `isolation-segments get`, including its
  name-lookup fallback). Previously the command tests asserted only on command
  structure. A sleep-free `CircuitBreaker` lifecycle test was added via an
  injectable clock.

### Changed

- **Breaking (interface)**: the `List` methods of 18 resource client
  interfaces (organizations, domains, builds, droplets, packages, tasks,
  deployments, buildpacks, stacks, users, service brokers, security groups,
  isolation segments, organization quotas, space quotas, audit events, and
  app/service usage events) gained a trailing variadic typed-option
  parameter. Existing `List(ctx, params)` call sites are unaffected; only
  external implementers of these interfaces must update their signatures.
- **Breaking/corrective**: several `ErrorCode*` constants carried numeric
  values that did not match the Cloud Foundry error registry. Corrected to
  the canonical CF v3 codes: `ErrorCodeNotFound` `10010`→`10000`,
  `ErrorCodeServiceUnavailable` `10001`→`10015`, `ErrorCodeInvalidRelation`
  `10020`→`1002`, `ErrorCodeMaintenanceInfo` `10012`→`390006`,
  `ErrorCodeServiceInstanceQuota` `10003`→`60005`, and
  `ErrorCodeAsyncServiceInProgress` `10001`→`60016`. The old values
  collided (for example `ServiceInstanceQuota` shared `10003` with
  `NotAuthorized`), so any code matching on them was matching the wrong
  error. `IsNotFound` now recognizes both `ErrorCodeNotFound` (10000) and
  `ErrorCodeResourceNotFound` (10010).
- **Breaking**: `CacheManager.InvalidatePattern(ctx, pattern)` is renamed to
  `InvalidateAll(ctx)`. The pattern argument was always ignored — the method
  cleared the entire cache — so the name now matches the behavior.
- **Breaking**: `CacheStats` counter fields (`Hits`, `Misses`, `Sets`,
  `Deletes`) are now accessor methods backed by `atomic.Int64`, fixing a
  data race when stats were read concurrently with cache activity.
- **Breaking (interface implementers only)**: `Get`/`List` on the clients
  listed above gained variadic option parameters, and
  `ServiceOfferings().Delete` / isolation segment list methods changed
  signature. Existing call sites compile unchanged for the variadic cases;
  external mocks implementing these interfaces must be updated, and
  isolation-segment list callers must pass params (or `nil`).

### Removed

- **Breaking**: dead exported surface removed — `SpaceWithIncludes` (the
  embedded `Space` already exposes `Included`), `PaginationHelper` /
  `NewPaginationHelper` (no callers, no methods), and the
  `ErrorCodeUniquenessError` constant (its value `10016` is CF's
  `ServiceBrokerRateLimitExceeded`, not a uniqueness error; it had no
  callers).
- **Breaking**: `ClientWithCache`, `NewClientWithCache`, and `CachedRequest`
  are removed. `ClientWithCache.Execute` always returned `ErrNotImplemented`
  via a placeholder, so the type could never serve a request and no working
  caller existed. Response caching remains available through the interceptor
  framework (`CacheInterceptor`, `ConditionalRequestInterceptor`).

### Known follow-ups

- `fields[...]` valid keys were taken from the CF v3 3.222.0 docs and
  verified at implementation time; live-CF verification is pending.
- Process `embed` response typing and `service_instances` shared-spaces
  `fields` support are deferred pending live wire capture.
- Remaining `golangci-lint` style findings are limited to `varnamelen`
  (short idiomatic names such as `i`/`v`/`w`) and `wrapcheck` at
  RoundTripper/interface boundaries — both subjective and left as-is — plus
  `goconst` hits that are overwhelmingly test fixtures. `gosec` G117 is
  excluded in `.golangci.yml` (credential structs are legitimate config);
  the CLI credential-serialization sites also carry explicit `#nosec G117`
  justifications so the standalone `make gosec` target is clean.
- Cobra command-verb and display-label string literals are intentionally left
  inline; forcing constants there harms readability for no behavioral gain.

### Fixed

- `ServiceRouteBindingsClient.Delete` now handles the synchronous delete of a
  user-provided route binding. CF v3 returns `204 No Content` (no `Location`
  header) in that case; the previous code always expected `202 + Location`
  and returned a spurious "no Location header" error. It now returns
  `(nil, nil)` on 204 and the job reference on 202, matching
  `ServiceCredentialBindingsClient.Delete`.
- `omitempty` added to optional response-struct fields that CF omits when
  null (`Buildpack.Filename`/`Stack`, `Build` staging/error/package/droplet/
  created-by refs, `Process.Command` and log-rate-limit, `Droplet.Error`,
  `Task.User`, `PackageChecksum.Value`, `FeatureFlag.CustomErrorMessage`,
  `RouteReservation.MatchingRoute`, and the space-quota sub-structs), so
  re-marshaling a response no longer emits `"field":null`.
- `WithInclude` on `QueryParams` now deduplicates repeated include values,
  matching the typed-option behavior; `WithPerPage` clamps to the CF maximum
  of 5000; and `ToValues` emits `fields[...]` and filter keys in sorted order
  so the query string is deterministic.
- `MemoryCache` operations now honor a cancelled `context.Context`, and the
  client's `New` threads the caller's context into the optional API-links
  fetch instead of using `context.Background()`.
- Library code no longer writes response-body close failures to `os.Stderr`;
  the HTTP client routes them through its configured logger and other call
  sites discard them.
- Test reliability: the wall-clock circuit-breaker test is skipped under
  `-short` (a deterministic companion covers the logic), the metrics-latency
  assertion no longer depends on scheduler timing, two always-skipped network
  tests are now real `httptest` tests, and brittle `err.Error()` substring
  assertions use `errors.Is` / `ErrorContains`.
- **Concurrency**: `MetricsCollector` and `CircuitBreaker` mutated shared map
  and counter state from per-request interceptors without synchronization
  (a concurrent map write could panic); both are now guarded by a mutex.
  `ConfigTokenManager.GetToken` updated its cached token under a read lock
  while `RefreshToken` wrote under a write lock, racing concurrent callers;
  `GetToken` now takes the write lock.
- The integration test suite (`test/integration`) did not compile — `helpers.go`
  and the test files declared different packages, so shared helpers were
  undefined — and therefore could never have run in CI. The suite now compiles
  under `-tags=integration` and carries modern `//go:build` constraints.
- `BatchTransaction` rollback was a stub that built delete operations from the
  wrong data and discarded their errors, silently leaving created resources
  behind. Rollback now deletes created resources in reverse order and reports
  what could not be reversed via `ErrRollbackIncomplete`. It is **disabled by
  default** (it is destructive); opt in with `SetRollback(true)`.
- `CacheManager` started its cleanup goroutine bound to `context.Background()`
  with no way to stop it; added `CacheManager.Close()` to cancel it.
- Pagination parsing no longer records a non-numeric `page`/`per_page` as 0,
  which could corrupt a follow-up request.
- The token-endpoint error body echoed into `ErrTokenRequestStatusFailed` is
  now bounded to 512 bytes.



- `capi isolation-segments list-spaces` worked for the first time: the
  command's internal type assertion never matched the concrete client
  (dead code since the initial commit), so it always reported
  "not supported". It now calls the typed client directly.

- **Breaking/corrective**: `OrganizationQuotaApps` and `SpaceQuotaApps` had two fields
  with wrong names that were never valid against a real CF v3 API. A live CF rejects
  create/update requests containing these fields with 422 CF-UnprocessableEntity
  "Unknown field(s): 'total_instance_memory_in_mb', 'total_app_tasks'"; reads silently
  unmarshalled them to nil because the JSON keys were absent from real CF responses.
  Both structs now use the correct CF v3 field names per the API 3.222.0 docs:
  - `TotalInstanceMemoryInMB` / `total_instance_memory_in_mb` →
    `PerProcessMemoryInMB` / `per_process_memory_in_mb`
  - `TotalAppTasks` / `total_app_tasks` →
    `PerAppTasks` / `per_app_tasks`
  All usage sites updated: `helpers.go` interfaces and builders, `org_quotas.go`,
  `space_quotas.go`, `examples/quota-management/main.go`, and client test fixtures
  which now use the real CF JSON field names.

- `DropletsClient.Delete`, `PackagesClient.Delete`, `OrganizationQuotasClient.Delete`,
  and `SpaceQuotasClient.Delete` now return `(*Job, error)` instead of bare `error`.
  CF v3 DELETE endpoints for these resources are async: 202 Accepted with an empty
  body and the job reference in the `Location` header (`/v3/jobs/{guid}`). The prior
  implementations discarded the header, leaving callers unable to poll for completion.
  Interfaces, impls, tests, CLI call sites, and examples updated in lockstep.

- `SpaceQuotaRelationships.Spaces` is now `*ToManyRelationship` with
  `omitempty` so that creating a space quota without pre-assigned spaces no
  longer serializes `"spaces":{"data":null}`, which caused CF to reject the
  request with a 422 "Relationships Spaces must be structured like this" error.
  `relationships.spaces` is optional per CF v3 API docs.

## [3.216.4] - 2026-04-24

### Removed

- NATS JetStream KV cache backend (`pkg/capi/cache_nats.go`, `CacheTypeNATS`,
  `CacheConfig.NATS`, `CacheBuilder.WithNATSConfig`). The backend was opt-in,
  untested, and unused by known consumers; its presence pulled `nats.go`,
  `nkeys`, and `nuid` into every dependent build. Memory and no-op cache
  backends remain. Patch bump (additive removal of an optional, dead
  feature) per maintainer direction; downstream code that explicitly
  selected `CacheTypeNATS` must migrate to memory or no-op.

### Added
- Initial release of Cloud Foundry API v3 client library
- Complete CF API v3 resource coverage
- CLI tool with full CF operations support
- Multiple authentication methods (username/password, client credentials, access token)
- Automatic UAA endpoint discovery
- Comprehensive error handling with CF API error types
- Pagination support with automatic page handling
- Query parameter builder with filtering and includes
- Pluggable caching backends (memory, Redis, NATS)
- Rate limiting with configurable policies
- Interceptors for request/response customization
- Batch operations support
- Streaming API for large datasets
- Rich metadata support (labels and annotations)
- Integration and unit test suites
- Comprehensive documentation and examples

### Security
- Secure credential handling
- TLS certificate validation (configurable)
- OAuth2 token management with automatic refresh

## [3.216.0] - 2026-03-31

### Changed

- Tracks Cloud Foundry API v3.216.0 (no API-level structural changes from v3.215.0)

- Server-side behavioral changes:

  - App names now have max length validation enforced by the API

  - Default `max_service_credential_bindings_per_app_service_instance` is now 5

## [3.215.0] - 2026-03-31

### Changed

- App features `k8s-service-bindings` and `file-based-service-bindings` graduated
  from experimental to generally available (CF API v3.215.0)

## [3.214.0] - 2026-03-31

### Changed

- Tracks Cloud Foundry API v3.214.0 (no API-level changes from v3.213.0)

## [3.213.0] - 2026-03-31

### Changed

- Tracks Cloud Foundry API v3.213.0 (no API-level changes from v3.212.0)

## [3.212.0] - 2026-02-19

### Changed

- Tracks Cloud Foundry API v3.212.0 (no API-level changes from v3.211.0)

## [3.211.0] - 2026-02-19

### Added

- `ProcessInstance` struct: represents a process instance from the new
  `GET /v3/processes/:guid/process_instances` endpoint. Fields:

  - `Index` (`int`): zero-based index of the instance

  - `State` (`string`): instance state (`RUNNING`, `CRASHED`, `STARTING`, `STOPPING`, `DOWN`)

  - `Since` (`int`): seconds since the instance entered its current state

  (CF API v3.211.0)

- `ProcessesClient.ListInstances` method: calls `GET /v3/processes/:guid/process_instances`
  and returns `*ListResponse[ProcessInstance]`. (CF API v3.211.0)

- `Stack.StateReason` field (`string`, optional): plain text describing the stack state change.
  Also available on `StackCreateRequest.StateReason` (`string`) and
  `StackUpdateRequest.StateReason` (`*string`). (CF API v3.211.0)

- `embed` query parameter for listing Processes: comma-delimited list of resources to embed
  (valid value: `process_instances`). Pass via `QueryParams.Filters["embed"]`. (CF API v3.211.0)

## [3.210.0] - 2026-02-19

### Added

- `Route.Options` field (`*RouteOptions`, optional): load-balancing options for a route.
  The `RouteOptions` struct contains:

  - `Loadbalancing` (`*string`): load-balancer algorithm — `"round-robin"`, `"least-connection"`,
    or `"hash"`

  - `HashHeader` (`*string`): HTTP header name to hash for routing (e.g., `"X-User-ID"`,
    `"Cookie"`); required when `Loadbalancing` is `"hash"`

  - `HashBalance` (`*string`): weight factor for load balancing (`"1.1"` to `"10"`, or `"0"` to
    disable); optional when `Loadbalancing` is `"hash"`

  Also available on `RouteCreateRequest.Options` and `RouteUpdateRequest.Options`. (CF API v3.210.0)

- `Stack.State` field (`string`): the state of the stack. Valid values: `ACTIVE`, `RESTRICTED`,
  `DEPRECATED`, `DISABLED`. Also available on `StackCreateRequest.State` (`string`) and
  `StackUpdateRequest.State` (`*string`). (CF API v3.210.0)

- `broker_catalog_ids` query parameter for listing Service Offerings: comma-delimited list of IDs
  provided by the service broker to filter by. Pass via `QueryParams.Filters["broker_catalog_ids"]`.
  (CF API v3.210.0)

## [3.209.0] - 2026-02-19

### Added

- `ServiceInstance.BrokerProvidedMetadata` field (`*ServiceInstanceBrokerProvidedMetadata`, optional):
  metadata provided by the service broker about managed service instances. Contains:

  - `Attributes` (`map[string]interface{}`): broker-specific key-value pairs that may imply
    behavior changes by the platform

  - `Labels` (`map[string]interface{}`): broker-specified key-value pairs for attributes that
    do not directly imply behavior changes

  Only shown when `Type` is `"managed"`. (CF API v3.209.0)

## [3.208.0] - 2026-02-19

### Changed

- Tracks Cloud Foundry API v3.208.0 (no API-level changes from v3.207.0)

## [3.207.0] - 2026-02-19

### Changed

- Tracks Cloud Foundry API v3.207.0 (no API-level changes from v3.206.0)

## [3.206.0] - 2026-02-19

### Changed

- Tracks Cloud Foundry API v3.206.0 (no API-level changes from v3.205.0)

## [3.205.0] - 2026-02-18

### Added

- `ServiceCredentialBindingCreateRequest.Strategy` field (`string`, optional): sets the binding
  creation strategy. Valid values are `single` (default) and `multiple` (experimental).
  Only applicable when `Type` is `"app"`. (CF API v3.205.0)

## [3.204.0] - 2026-02-18

### Changed

- Tracks Cloud Foundry API v3.204.0 (no API-level changes from v3.203.0)

## [3.203.0] - 2026-02-18

### Changed

- Tracks Cloud Foundry API v3.203.0 (no API-level changes from v3.202.0)

## [1.0.0] - 2024-01-15

### Added

#### Core Client Library
- **Complete CF API v3 Coverage**: Full support for all Cloud Foundry API v3 resources
  - Organizations, Spaces, Applications, Services
  - Users, Roles, Routes, Domains
  - Buildpacks, Stacks, Feature Flags
  - Jobs, Tasks, Processes, Deployments
  - Service Instances, Service Bindings, Service Brokers
  - And many more resources

#### Authentication & Security
- **Multiple Authentication Methods**:
  - Username/Password with OAuth2 Resource Owner Password Credentials
  - Client Credentials for service-to-service authentication  
  - Access Token authentication
  - Refresh Token with automatic renewal
- **Automatic UAA Discovery**: Client automatically discovers UAA endpoint from CF API
- **Secure Token Management**: Automatic token refresh and secure storage
- **TLS Support**: Configurable TLS verification for development environments

#### Advanced Features
- **Intelligent Pagination**: 
  - Manual pagination with full control
  - Automatic pagination with callback functions
  - Memory-efficient streaming for large datasets
- **Rich Query Support**:
  - Type-safe query parameter builder
  - Filtering by multiple criteria
  - Include relationships in responses
  - Sorting and ordering
- **Comprehensive Error Handling**:
  - Structured CF API error types
  - Rich error context and details
  - Retry logic with exponential backoff
- **Performance Optimizations**:
  - HTTP connection pooling
  - Configurable timeouts and rate limiting
  - Request/response compression
  - Pluggable caching backends

#### Caching System
- **Memory Cache**: High-performance in-memory caching with LRU eviction
- **Redis Cache**: Distributed caching with Redis backend
- **NATS Cache**: Event-driven caching with NATS messaging
- **Custom Cache Backends**: Pluggable architecture for custom implementations
- **TTL Management**: Configurable time-to-live for cached responses

#### CLI Tool
- **Full-Featured CLI**: Complete command-line interface for CF operations
- **Interactive Authentication**: Secure credential prompting
- **Multiple Output Formats**: Table, JSON, and YAML output
- **Configuration Management**: Persistent configuration with multiple targets
- **Batch Operations**: Efficient bulk operations
- **Rich Command Set**:
  - Organization and space management
  - Application lifecycle operations
  - Service management and bindings
  - User and role administration
  - Route and domain management

#### Developer Experience
- **Type Safety**: Full Go type definitions for all CF API resources
- **Rich Metadata**: Support for labels and annotations on all resources  
- **Context Support**: Proper context handling for cancellation and timeouts
- **Interceptors**: Request/response interceptors for custom processing
- **Comprehensive Testing**: Unit tests, integration tests, and mocks
- **Extensive Documentation**: API docs, examples, and guides

#### Resource Operations

##### Organizations
- List organizations with filtering and pagination
- Create organizations with metadata and quotas
- Update organization properties and metadata
- Delete organizations with job tracking
- Manage organization users and roles
- Organization quota management

##### Spaces  
- List spaces with organization filtering
- Create spaces with isolation segments
- Update space properties and metadata
- Delete spaces and associated resources
- Space quota management
- Space role assignments

##### Applications
- Complete application lifecycle management
- Start, stop, restart applications
- Scale applications (instances, memory, disk)
- Environment variable management
- Application stats and process information
- Deployment and rollback operations
- Log streaming and events

##### Services
- Service offering and plan discovery
- Managed service instance creation
- User-provided service instances
- Service binding management
- Service key generation
- Service broker operations
- Service usage events

##### Users and Roles
- User management across organizations and spaces
- Role assignments and permissions
- User invitation and authentication
- Service account management

##### Routes and Domains
- Route creation and mapping
- Domain management (shared and private)
- SSL certificate handling
- Route service bindings

##### Additional Resources
- Buildpack management
- Stack operations
- Feature flag configuration
- Security group management
- Isolation segment handling

#### Examples and Documentation
- **Comprehensive Examples**: Over 20 example programs covering all major use cases
- **API Documentation**: Detailed API reference with code samples
- **CLI Documentation**: Complete command reference and usage examples
- **Integration Guides**: Step-by-step integration instructions
- **Best Practices**: Performance and security guidelines
- **Troubleshooting**: Common issues and solutions

### Changed
- N/A (Initial release)

### Deprecated
- N/A (Initial release)

### Removed
- N/A (Initial release)

### Fixed
- N/A (Initial release)

### Security
- Implemented secure credential handling
- Added TLS certificate validation with bypass option for development
- OAuth2 token security with automatic refresh
- Secure configuration file permissions (0600)

## Development History

### Phase 1: Project Foundation (2023-10-01 - 2023-10-15)
- Project structure and basic setup
- Go module initialization
- Core package architecture
- Basic HTTP client implementation

### Phase 2-15: Core API Implementation (2023-10-16 - 2023-11-15)
- Implementation of all CF API v3 resource clients
- HTTP client with authentication
- Error handling and response parsing
- Basic query parameter support

### Phase 16-25: Advanced Features (2023-11-16 - 2023-12-15)
- Pagination handling
- Advanced query parameters
- Caching system implementation  
- Rate limiting and performance optimizations
- Comprehensive error handling

### Phase 26-30: Testing and Polish (2023-12-16 - 2024-01-10)
- Unit test suite
- Integration test framework
- Mock implementations
- Performance testing
- Documentation improvements

### Phase 31: CLI Implementation (2024-01-11 - 2024-01-14)
- Command-line interface development
- Authentication flow implementation
- Output formatting and configuration
- Command structure and help system

### Phase 32: Documentation and Examples (2024-01-15)
- Comprehensive documentation
- Example programs for all major features
- API reference documentation
- Contributing guidelines
- Release preparation

## Migration Guide

### From CF CLI to CAPI Client

The CAPI client provides a programmatic interface that complements the CF CLI:

```bash
# CF CLI
cf orgs

# CAPI CLI  
capi orgs list
```

```go
// CAPI Client Library
orgs, err := client.Organizations().List(ctx, nil)
```

### Authentication Migration

```bash
# CF CLI
cf login -a api.example.com -u user -p pass

# CAPI CLI
capi login -a api.example.com -u user -p pass
```

```go
// CAPI Client Library
client, err := cfclient.NewWithPassword(
    "https://api.example.com", 
    "user", 
    "pass",
)
```

## Roadmap

### Upcoming Features (v1.1.0)
- GraphQL API support
- Enhanced streaming capabilities  
- Advanced caching strategies
- Performance monitoring integration
- Additional authentication methods

### Future Releases
- v1.2.0: Enhanced CLI features and plugins
- v1.3.0: Advanced automation and workflow support
- v2.0.0: Next-generation API support

## Support

- **Documentation**: https://pkg.go.dev/github.com/fivetwenty-io/capi-client
- **Issues**: https://github.com/fivetwenty-io/capi-client/issues
- **Discussions**: https://github.com/fivetwenty-io/capi-client/discussions
- **Examples**: https://github.com/fivetwenty-io/capi-client/tree/main/examples

## Contributors

- Initial implementation by the FiveTwenty.io Platform Team
- Special thanks to the Cloud Foundry community for API specifications
- Contributors welcome! See [CONTRIBUTING.md](CONTRIBUTING.md)

---

**Note**: This project follows [Semantic Versioning](https://semver.org/). 
For the full commit history and detailed changes, see the [GitHub repository](https://github.com/fivetwenty-io/capi-client).