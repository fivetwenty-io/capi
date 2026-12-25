package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	defaultMaxEvents = 50

	// maxEventsPerPage is the largest page the API serves.
	maxEventsPerPage = 5000
)

var errNegativeMaxEvents = errors.New("--max must be zero or more")

func newAppsEventsCommand() *cobra.Command {
	var maxEvents int

	cmd := &cobra.Command{
		Use:   "events APP_NAME_OR_GUID",
		Short: "Show application events",
		Long:  "Display the audit events of a Cloud Foundry application, newest first",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAppsEvents(cmd, args[0], maxEvents)
		},
	}

	cmd.Flags().IntVarP(&maxEvents, "max", "m", defaultMaxEvents, "Maximum number of events to show (0 for all)")

	return cmd
}

func runAppsEvents(cmd *cobra.Command, nameOrGUID string, maxEvents int) error {
	if maxEvents < 0 {
		return errNegativeMaxEvents
	}

	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	appGUID, appName, err := resolveApp(ctx, client, nameOrGUID)
	if err != nil {
		return err
	}

	events, err := fetchAppEvents(ctx, client, appGUID, maxEvents)
	if err != nil {
		return err
	}

	switch viper.GetString("output") {
	case OutputFormatJSON:
		return outputAuditEventsJSON(events)
	case OutputFormatYAML:
		return outputAuditEventsYAML(events)
	default:
		return outputAppEventsTable(events, appName)
	}
}

// fetchAppEvents returns the newest events of an app, up to maxEvents, or
// all of them when maxEvents is zero.
func fetchAppEvents(ctx context.Context, client capi.Client, appGUID string, maxEvents int) ([]capi.AuditEvent, error) {
	params := capi.NewQueryParams().
		WithFilter("target_guids", appGUID).
		WithOrderBy("-created_at").
		WithPerPage(maxEventsPerPage)

	if maxEvents > 0 {
		params.PerPage = min(maxEvents, maxEventsPerPage)
	}

	events := []capi.AuditEvent{}

	for page := 1; ; page++ {
		params.Page = page

		list, err := client.AuditEvents().List(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("failed to list application events: %w", err)
		}

		events = append(events, list.Resources...)

		if maxEvents > 0 && len(events) >= maxEvents {
			return events[:maxEvents], nil
		}

		if page >= list.Pagination.TotalPages {
			return events, nil
		}
	}
}

func outputAppEventsTable(events []capi.AuditEvent, appName string) error {
	if len(events) == 0 {
		_, _ = fmt.Fprintf(os.Stdout, "No events found for application '%s'\n", appName)

		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Type", "Time", "Actor", "Description")

	for _, event := range events {
		_ = table.Append(event.Type, event.CreatedAt.Format(TimeFormatDisplay), event.Actor.Name, describeAuditEvent(event.Data))
	}

	_, _ = fmt.Fprintf(os.Stdout, "Recent events for application '%s':\n\n", appName)

	err := table.Render()
	if err != nil {
		return fmt.Errorf("failed to render events table: %w", err)
	}

	return nil
}

// describeAuditEvent summarizes the plain values of an event's data and of
// the request it records. The JSON and YAML output carry the full data.
func describeAuditEvent(data map[string]any) string {
	details := auditEventDetails(data)

	if request, ok := data["request"].(map[string]any); ok {
		details = append(details, auditEventDetails(request)...)
	}

	slices.Sort(details)

	return strings.Join(details, ", ")
}

func auditEventDetails(data map[string]any) []string {
	details := make([]string, 0, len(data))

	for key, value := range data {
		switch value.(type) {
		case string, bool, float64, int:
			// A value such as a manifest can span many lines.
			text := []rune(strings.Join(strings.Fields(fmt.Sprint(value)), " "))
			if len(text) > descriptionTruncateLength {
				text = append(text[:descriptionTruncateLength-3], []rune("...")...)
			}

			details = append(details, key+": "+string(text))
		}
	}

	return details
}
