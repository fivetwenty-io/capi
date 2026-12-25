package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/fivetwenty-io/capi/v3/internal/constants"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// EntityTypeIsolationSegment is the shared EntityType value for isolation segment
// create/update/delete command configs.
const EntityTypeIsolationSegment = "isolation segment"

// NewIsolationSegmentsCommand creates the isolation-segments command group.
func NewIsolationSegmentsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "isolation-segments",
		Aliases: []string{"isolation-segment", "iso-seg", "iso-segs"},
		Short:   "Manage isolation segments",
		Long:    "List and manage Cloud Foundry isolation segments",
	}

	cmd.AddCommand(newIsolationSegmentsListCommand())
	cmd.AddCommand(newIsolationSegmentsGetCommand())
	cmd.AddCommand(newIsolationSegmentsCreateCommand())
	cmd.AddCommand(newIsolationSegmentsUpdateCommand())
	cmd.AddCommand(newIsolationSegmentsDeleteCommand())
	cmd.AddCommand(newIsolationSegmentsEntitleOrgsCommand())
	cmd.AddCommand(newIsolationSegmentsRevokeOrgCommand())
	cmd.AddCommand(newIsolationSegmentsListOrgsCommand())
	cmd.AddCommand(newIsolationSegmentsListSpacesCommand())

	return cmd
}

func runIsolationSegmentsList(cmd *cobra.Command, _ []string, allPages bool, perPage int) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	params := capi.NewQueryParams()
	if perPage > 0 {
		params.PerPage = perPage
	}

	segments, err := client.IsolationSegments().List(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to list isolation segments: %w", err)
	}

	// Fetch all pages if requested
	allSegments := segments.Resources
	if allPages && segments.Pagination.TotalPages > 1 {
		for page := 2; page <= segments.Pagination.TotalPages; page++ {
			params.Page = page

			moreSegments, err := client.IsolationSegments().List(ctx, params)
			if err != nil {
				return fmt.Errorf("failed to fetch page %d: %w", page, err)
			}

			allSegments = append(allSegments, moreSegments.Resources...)
		}
	}

	return renderIsolationSegmentsList(allSegments, segments.Pagination, allPages)
}

func renderIsolationSegmentsList(segments []capi.IsolationSegment, pagination capi.Pagination, allPages bool) error {
	output := viper.GetString("output")
	switch output {
	case OutputFormatJSON:
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		err := encoder.Encode(segments)
		if err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}

		return nil
	case OutputFormatYAML:
		encoder := yaml.NewEncoder(os.Stdout)
		encoder.SetIndent(constants.JSONIndentSize)

		err := encoder.Encode(segments)
		if err != nil {
			return fmt.Errorf("failed to encode YAML: %w", err)
		}

		return nil
	default:
		return renderIsolationSegmentsTable(segments, pagination, allPages)
	}
}

func renderIsolationSegmentsTable(segments []capi.IsolationSegment, pagination capi.Pagination, allPages bool) error {
	if len(segments) == 0 {
		_, _ = os.Stdout.WriteString("No isolation segments found\n")

		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Name", "GUID", "Created", "Updated")

	for _, segment := range segments {
		createdAt := ""
		if !segment.CreatedAt.IsZero() {
			createdAt = segment.CreatedAt.Format(TimeFormatDisplay)
		}

		updatedAt := ""
		if !segment.UpdatedAt.IsZero() {
			updatedAt = segment.UpdatedAt.Format(TimeFormatDisplay)
		}

		_ = table.Append(segment.Name, segment.GUID, createdAt, updatedAt)
	}

	_ = table.Render()

	if !allPages && pagination.TotalPages > 1 {
		_, _ = fmt.Fprintf(os.Stdout, "\nShowing page 1 of %d. Use --all to fetch all pages.\n", pagination.TotalPages)
	}

	return nil
}

func newIsolationSegmentsListCommand() *cobra.Command {
	var (
		allPages bool
		perPage  int
	)

	cmd := &cobra.Command{
		Use:   List,
		Short: "List isolation segments",
		Long:  "List all isolation segments the user has access to",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIsolationSegmentsList(cmd, args, allPages, perPage)
		},
	}

	cmd.Flags().BoolVar(&allPages, "all", false, "fetch all pages")
	cmd.Flags().IntVar(&perPage, "per-page", constants.StandardPageSize, "results per page")

	return cmd
}

func runIsolationSegmentsGet(cmd *cobra.Command, args []string) error {
	nameOrGUID := args[0]

	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	segment, err := findIsolationSegmentByNameOrGUID(ctx, client, nameOrGUID)
	if err != nil {
		return err
	}

	return renderIsolationSegmentDetails(segment)
}

func findIsolationSegmentByNameOrGUID(ctx context.Context, client capi.Client, nameOrGUID string) (*capi.IsolationSegment, error) {
	segmentsClient := client.IsolationSegments()

	// Try to get by GUID first
	segment, err := segmentsClient.Get(ctx, nameOrGUID)
	if err != nil {
		// If not found by GUID, try by name
		params := capi.NewQueryParams()
		params.WithFilter("names", nameOrGUID)

		segments, err := segmentsClient.List(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("failed to find isolation segment: %w", err)
		}

		if len(segments.Resources) == 0 {
			return nil, fmt.Errorf("isolation segment '%s': %w", nameOrGUID, ErrIsolationSegmentNotFound)
		}

		segment = &segments.Resources[0]
	}

	return segment, nil
}

func renderIsolationSegmentDetails(segment *capi.IsolationSegment) error {
	output := viper.GetString("output")
	switch output {
	case OutputFormatJSON:
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		err := encoder.Encode(segment)
		if err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}

		return nil
	case OutputFormatYAML:
		encoder := yaml.NewEncoder(os.Stdout)

		err := encoder.Encode(segment)
		if err != nil {
			return fmt.Errorf("failed to encode YAML: %w", err)
		}

		return nil
	default:
		return renderIsolationSegmentTable(segment)
	}
}

func renderIsolationSegmentTable(segment *capi.IsolationSegment) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Property", "Value")

	_ = table.Append("Name", segment.Name)
	_ = table.Append("GUID", segment.GUID)
	_ = table.Append("Created", segment.CreatedAt.Format(TimeFormatDisplay))
	_ = table.Append("Updated", segment.UpdatedAt.Format(TimeFormatDisplay))

	_, _ = os.Stdout.WriteString("Isolation Segment Details:\n\n")

	_ = table.Render()

	if len(segment.Metadata.Labels) > 0 {
		_, _ = os.Stdout.WriteString("\nLabels:\n")

		labelTable := tablewriter.NewWriter(os.Stdout)
		labelTable.Header("Key", "Value")

		for k, v := range segment.Metadata.Labels {
			_ = labelTable.Append(k, metadataValue(v))
		}

		_ = labelTable.Render()
	}

	if len(segment.Metadata.Annotations) > 0 {
		_, _ = os.Stdout.WriteString("\nAnnotations:\n")

		annotationTable := tablewriter.NewWriter(os.Stdout)
		annotationTable.Header("Key", "Value")

		for k, v := range segment.Metadata.Annotations {
			_ = annotationTable.Append(k, metadataValue(v))
		}

		_ = annotationTable.Render()
	}

	return nil
}

func newIsolationSegmentsGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get ISOLATION_SEGMENT_NAME_OR_GUID",
		Short: "Get isolation segment details",
		Long:  "Display detailed information about a specific isolation segment",
		Args:  cobra.ExactArgs(1),
		RunE:  runIsolationSegmentsGet,
	}
}

func newIsolationSegmentsCreateCommand() *cobra.Command {
	return createGenericCreateCommand(CreateConfig{
		Use:        Create,
		Short:      "Create an isolation segment",
		Long:       "Create a new Cloud Foundry isolation segment",
		EntityType: EntityTypeIsolationSegment,
		NameError:  ErrIsolationSegmentNameRequired,
		CreateFunc: func(ctx context.Context, client any, name string, labels map[string]string) (string, string, error) {
			createReq := &capi.IsolationSegmentCreateRequest{
				Name: name,
			}

			if labels != nil {
				createReq.Metadata = &capi.Metadata{
					Labels: capi.StringMap(labels),
				}
			}

			capiClient, ok := client.(capi.Client)
			if !ok {
				return "", "", constants.ErrInvalidClientType
			}

			segment, err := capiClient.IsolationSegments().Create(ctx, createReq)
			if err != nil {
				return "", "", fmt.Errorf("failed to create isolation segment: %w", err)
			}

			return segment.GUID, segment.Name, nil
		},
	})
}

func newIsolationSegmentsUpdateCommand() *cobra.Command {
	config := UpdateConfig{
		Use:         "update ISOLATION_SEGMENT_NAME_OR_GUID",
		Short:       "Update an isolation segment",
		Long:        "Update an existing Cloud Foundry isolation segment",
		EntityType:  EntityTypeIsolationSegment,
		GetResource: CreateIsolationSegmentUpdateResourceFunc(),
		UpdateFunc: func(ctx context.Context, client any, guid, newName string, labels map[string]string) (string, error) {
			capiClient, ok := client.(capi.Client)
			if !ok {
				return "", constants.ErrInvalidClientType
			}

			segmentsClient := capiClient.IsolationSegments()

			updateReq := &capi.IsolationSegmentUpdateRequest{}

			if newName != "" {
				updateReq.Name = &newName
			}

			if labels != nil {
				updateReq.Metadata = &capi.Metadata{
					Labels: capi.StringMap(labels),
				}
			}

			updatedSegment, err := segmentsClient.Update(ctx, guid, updateReq)
			if err != nil {
				return "", fmt.Errorf("failed to update isolation segment: %w", err)
			}

			return updatedSegment.Name, nil
		},
	}

	return createUpdateCommand(config)
}

func newIsolationSegmentsDeleteCommand() *cobra.Command {
	config := DeleteConfig{
		Use:         "delete ISOLATION_SEGMENT_NAME_OR_GUID",
		Short:       "Delete an isolation segment",
		Long:        "Delete a Cloud Foundry isolation segment",
		EntityType:  EntityTypeIsolationSegment,
		GetResource: CreateIsolationSegmentDeleteResourceFunc(),
		DeleteFunc: func(ctx context.Context, client any, guid string) (*string, error) {
			capiClient, ok := client.(capi.Client)
			if !ok {
				return nil, constants.ErrInvalidClientType
			}

			err := capiClient.IsolationSegments().Delete(ctx, guid)
			if err != nil {
				return nil, fmt.Errorf("failed to delete isolation segment: %w", err)
			}

			return nil, nil
		},
	}

	return createDeleteCommand(config)
}

func newIsolationSegmentsEntitleOrgsCommand() *cobra.Command {
	var orgNames []string

	cmd := &cobra.Command{
		Use:   "entitle-orgs ISOLATION_SEGMENT_NAME_OR_GUID",
		Short: "Entitle organizations to isolation segment",
		Long:  "Grant access to an isolation segment for specific organizations",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIsolationSegmentsEntitleOrgsCommand(cmd, args[0], orgNames)
		},
	}

	cmd.Flags().StringSliceVar(&orgNames, "orgs", nil, "organization names to entitle (required)")
	_ = cmd.MarkFlagRequired("orgs")

	return cmd
}

func runIsolationSegmentsEntitleOrgsCommand(cmd *cobra.Command, nameOrGUID string, orgNames []string) error {
	err := validateOrgNames(orgNames)
	if err != nil {
		return err
	}

	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	segment, err := findIsolationSegmentByNameOrGUID(ctx, client, nameOrGUID)
	if err != nil {
		return err
	}

	orgGUIDs, _, err := resolveOrganizationGUIDs(ctx, client.Organizations(), orgNames)
	if err != nil {
		return err
	}

	_, err = client.IsolationSegments().EntitleOrganizations(ctx, segment.GUID, orgGUIDs)
	if err != nil {
		return fmt.Errorf("failed to entitle organizations to isolation segment: %w", err)
	}

	_, _ = fmt.Fprintf(os.Stdout, "Successfully entitled %d organizations to isolation segment '%s'\n", len(orgGUIDs), segment.Name)

	return nil
}

func validateOrgNames(orgNames []string) error {
	if len(orgNames) == 0 {
		return ErrAtLeastOneOrgNameRequired
	}

	return nil
}

func newIsolationSegmentsRevokeOrgCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "revoke-org ISOLATION_SEGMENT_NAME_OR_GUID ORG_NAME_OR_GUID",
		Short: "Revoke organization from isolation segment",
		Long:  "Remove organization's access to an isolation segment",
		Args:  cobra.ExactArgs(constants.TwoArgumentsMax),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIsolationSegmentsRevokeOrgCommand(cmd, args[0], args[1])
		},
	}
}

func runIsolationSegmentsRevokeOrgCommand(cmd *cobra.Command, segmentNameOrGUID, orgNameOrGUID string) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	segment, err := findIsolationSegmentByNameOrGUID(ctx, client, segmentNameOrGUID)
	if err != nil {
		return err
	}

	org, err := findOrganizationByNameOrGUID(ctx, client, orgNameOrGUID)
	if err != nil {
		return err
	}

	err = client.IsolationSegments().RevokeOrganization(ctx, segment.GUID, org.GUID)
	if err != nil {
		return fmt.Errorf("failed to revoke organization from isolation segment: %w", err)
	}

	_, _ = fmt.Fprintf(os.Stdout, "Successfully revoked organization '%s' from isolation segment '%s'\n", org.Name, segment.Name)

	return nil
}

func runIsolationSegmentsListOrgs(cmd *cobra.Command, nameOrGUID string, allPages bool, perPage int) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	segment, err := findIsolationSegmentByNameOrGUID(ctx, client, nameOrGUID)
	if err != nil {
		return err
	}

	params := capi.NewQueryParams()
	params.PerPage = perPage

	first, err := client.IsolationSegments().ListOrganizations(ctx, segment.GUID, params)
	if err != nil {
		return fmt.Errorf("failed to list organizations for isolation segment: %w", err)
	}

	pages := &PaginationHandler[capi.Organization]{
		FetchPage: func(ctx context.Context, params *capi.QueryParams, page int) ([]capi.Organization, *capi.Pagination, error) {
			params.Page = page

			more, err := client.IsolationSegments().ListOrganizations(ctx, segment.GUID, params)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to list organizations for isolation segment: %w", err)
			}

			return more.Resources, &more.Pagination, nil
		},
	}

	orgs, err := pages.FetchAllPages(ctx, params, allPages, first.Resources, &first.Pagination)
	if err != nil {
		return err
	}

	return renderIsolationSegmentOrgs(orgs, segment.Name)
}

func renderIsolationSegmentOrgs(orgs []capi.Organization, segmentName string) error {
	output := viper.GetString("output")
	switch output {
	case OutputFormatJSON:
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		err := encoder.Encode(orgs)
		if err != nil {
			return fmt.Errorf("failed to encode organizations as JSON: %w", err)
		}

		return nil
	case OutputFormatYAML:
		encoder := yaml.NewEncoder(os.Stdout)
		encoder.SetIndent(constants.JSONIndentSize)

		err := encoder.Encode(orgs)
		if err != nil {
			return fmt.Errorf("failed to encode organizations as YAML: %w", err)
		}

		return nil
	default:
		return renderIsolationSegmentOrgsTable(orgs, segmentName)
	}
}

func renderIsolationSegmentOrgsTable(orgs []capi.Organization, segmentName string) error {
	if len(orgs) == 0 {
		_, _ = fmt.Fprintf(os.Stdout, "No organizations found for isolation segment '%s'\n", segmentName)

		return nil
	}

	_, _ = fmt.Fprintf(os.Stdout, "Organizations entitled to isolation segment '%s':\n\n", segmentName)

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Name", "GUID", "Created", "Updated")

	for _, org := range orgs {
		createdAt := ""
		if !org.CreatedAt.IsZero() {
			createdAt = org.CreatedAt.Format(TimeFormatDisplay)
		}

		updatedAt := ""
		if !org.UpdatedAt.IsZero() {
			updatedAt = org.UpdatedAt.Format(TimeFormatDisplay)
		}

		_ = table.Append(org.Name, org.GUID, createdAt, updatedAt)
	}

	err := table.Render()
	if err != nil {
		return fmt.Errorf("failed to render table: %w", err)
	}

	return nil
}

func newIsolationSegmentsListOrgsCommand() *cobra.Command {
	var (
		allPages bool
		perPage  int
	)

	cmd := &cobra.Command{
		Use:   "list-orgs ISOLATION_SEGMENT_NAME_OR_GUID",
		Short: "List organizations entitled to isolation segment",
		Long:  "List all organizations that have access to an isolation segment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIsolationSegmentsListOrgs(cmd, args[0], allPages, perPage)
		},
	}

	cmd.Flags().BoolVar(&allPages, "all", false, "fetch all pages")
	cmd.Flags().IntVar(&perPage, "per-page", constants.StandardPageSize, "results per page")

	return cmd
}

func newIsolationSegmentsListSpacesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list-spaces ISOLATION_SEGMENT_NAME_OR_GUID",
		Short: "List spaces using isolation segment",
		Long:  "List all spaces that use an isolation segment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIsolationSegmentsListSpacesCommand(cmd, args[0])
		},
	}
}

func runIsolationSegmentsListSpacesCommand(cmd *cobra.Command, nameOrGUID string) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	segment, err := findIsolationSegmentByNameOrGUID(ctx, client, nameOrGUID)
	if err != nil {
		return err
	}

	spaces, err := listSpacesForSegment(ctx, client, segment.GUID)
	if err != nil {
		return err
	}

	return outputIsolationSegmentSpaces(spaces, segment.Name)
}

// listSpacesForSegment looks up the spaces in batches, because the segment
// lists only their GUIDs.
func listSpacesForSegment(ctx context.Context, client capi.Client, segmentGUID string) ([]capi.Space, error) {
	related, err := client.IsolationSegments().ListSpaces(ctx, segmentGUID)
	if err != nil {
		return nil, fmt.Errorf("failed to list spaces for isolation segment: %w", err)
	}

	spaces := make([]capi.Space, 0, len(related.Data))

	for batch := range slices.Chunk(related.Data, constants.StandardPageSize) {
		guids := make([]string, 0, len(batch))
		for _, space := range batch {
			guids = append(guids, space.GUID)
		}

		params := capi.NewQueryParams()
		params.PerPage = len(guids)
		params.WithFilter("guids", guids...)

		page, err := client.Spaces().List(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("failed to look up spaces for isolation segment: %w", err)
		}

		spaces = append(spaces, page.Resources...)
	}

	return spaces, nil
}

func outputIsolationSegmentSpaces(spaces []capi.Space, segmentName string) error {
	output := viper.GetString("output")
	switch output {
	case OutputFormatJSON:
		return outputIsolationSegmentSpacesJSON(spaces)
	case OutputFormatYAML:
		return outputIsolationSegmentSpacesYAML(spaces)
	default:
		return outputIsolationSegmentSpacesTable(spaces, segmentName)
	}
}

func outputIsolationSegmentSpacesJSON(spaces []capi.Space) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(spaces)
	if err != nil {
		return fmt.Errorf("failed to encode spaces as JSON: %w", err)
	}

	return nil
}

func outputIsolationSegmentSpacesYAML(spaces []capi.Space) error {
	encoder := yaml.NewEncoder(os.Stdout)
	encoder.SetIndent(constants.JSONIndentSize)

	err := encoder.Encode(spaces)
	if err != nil {
		return fmt.Errorf("failed to encode spaces as YAML: %w", err)
	}

	return nil
}

func outputIsolationSegmentSpacesTable(spaces []capi.Space, segmentName string) error {
	if len(spaces) == 0 {
		_, _ = fmt.Fprintf(os.Stdout, "No spaces found for isolation segment '%s'\n", segmentName)

		return nil
	}

	_, _ = fmt.Fprintf(os.Stdout, "Spaces using isolation segment '%s':\n\n", segmentName)

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Name", "GUID", "Created", "Updated")

	for _, space := range spaces {
		createdAt := ""
		if !space.CreatedAt.IsZero() {
			createdAt = space.CreatedAt.Format(TimeFormatDisplay)
		}

		updatedAt := ""
		if !space.UpdatedAt.IsZero() {
			updatedAt = space.UpdatedAt.Format(TimeFormatDisplay)
		}

		_ = table.Append(space.Name, space.GUID, createdAt, updatedAt)
	}

	err := table.Render()
	if err != nil {
		return fmt.Errorf("failed to render table: %w", err)
	}

	return nil
}
