package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/fivetwenty-io/capi/v3/internal/constants"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// NewFeatureFlagsCommand creates the feature-flags command group.
func NewFeatureFlagsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "feature-flags",
		Aliases: []string{"feature-flag", "ff", "flags"},
		Short:   "Manage feature flags",
		Long:    "List and manage Cloud Foundry feature flags",
	}

	cmd.AddCommand(newFeatureFlagsListCommand())
	cmd.AddCommand(newFeatureFlagsGetCommand())
	cmd.AddCommand(newFeatureFlagsUpdateCommand())
	cmd.AddCommand(newFeatureFlagsEnableCommand())
	cmd.AddCommand(newFeatureFlagsDisableCommand())

	return cmd
}

// FeatureFlagsListOptions holds the options for listing feature flags.
type FeatureFlagsListOptions struct {
	AllPages bool
	PerPage  int
}

func newFeatureFlagsListCommand() *cobra.Command {
	var opts FeatureFlagsListOptions

	cmd := &cobra.Command{
		Use:   List,
		Short: "List feature flags",
		Long:  "List all Cloud Foundry feature flags",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runFeatureFlagsListCommand(cmd, opts)
		},
	}

	cmd.Flags().BoolVar(&opts.AllPages, "all", false, "fetch all pages")
	cmd.Flags().IntVar(&opts.PerPage, "per-page", constants.StandardPageSize, "results per page")

	return cmd
}

func runFeatureFlagsListCommand(cmd *cobra.Command, opts FeatureFlagsListOptions) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()
	params := capi.NewQueryParams()
	params.PerPage = opts.PerPage

	first, err := client.FeatureFlags().List(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to list feature flags: %w", err)
	}

	pages := &PaginationHandler[capi.FeatureFlag]{
		FetchPage: func(ctx context.Context, params *capi.QueryParams, page int) ([]capi.FeatureFlag, *capi.Pagination, error) {
			params.Page = page

			more, err := client.FeatureFlags().List(ctx, params)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to list feature flags: %w", err)
			}

			return more.Resources, &more.Pagination, nil
		},
	}

	flags, err := pages.FetchAllPages(ctx, params, opts.AllPages, first.Resources, &first.Pagination)
	if err != nil {
		return err
	}

	renderer := &StandardOutputRenderer[capi.FeatureFlag]{RenderTable: renderFeatureFlagsTable}

	return renderer.Render(flags, &first.Pagination, opts.AllPages, viper.GetString("output"))
}

func renderFeatureFlagsTable(flags []capi.FeatureFlag, pagination *capi.Pagination, allPages bool) error {
	if len(flags) == 0 {
		_, _ = os.Stdout.WriteString("No feature flags found\n")

		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Name", "Enabled", "Updated", "Error Message")

	for _, flag := range flags {
		updated := ""
		if flag.UpdatedAt != nil {
			updated = flag.UpdatedAt.Format(TimeFormatDisplay)
		}

		errorMessage := ""
		if flag.CustomErrorMessage != nil {
			errorMessage = *flag.CustomErrorMessage
		}

		_ = table.Append(flag.Name, strconv.FormatBool(flag.Enabled), updated, errorMessage)
	}

	_ = table.Render()

	if !allPages && pagination.TotalPages > 1 {
		_, _ = fmt.Fprintf(os.Stdout, "\nShowing page 1 of %d. Use --all to fetch all pages.\n", pagination.TotalPages)
	}

	return nil
}

func newFeatureFlagsGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get FEATURE_FLAG_NAME",
		Short: "Get feature flag details",
		Long:  "Display detailed information about a specific feature flag",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagName := args[0]

			client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
			if err != nil {
				return err
			}

			ctx := context.Background()

			flag, err := client.FeatureFlags().Get(ctx, flagName)
			if err != nil {
				return fmt.Errorf("failed to get feature flag '%s': %w", flagName, err)
			}

			// Output results
			output := viper.GetString("output")
			switch output {
			case OutputFormatJSON:
				encoder := json.NewEncoder(os.Stdout)
				encoder.SetIndent("", "  ")

				return encoder.Encode(flag)
			case OutputFormatYAML:
				encoder := yaml.NewEncoder(os.Stdout)

				return encoder.Encode(flag)
			default:
				table := tablewriter.NewWriter(os.Stdout)
				table.Header("Property", "Value")

				_ = table.Append("Name", flag.Name)
				_ = table.Append("Enabled", strconv.FormatBool(flag.Enabled))

				if flag.CustomErrorMessage != nil && *flag.CustomErrorMessage != "" {
					_ = table.Append("Error Message", *flag.CustomErrorMessage)
				}

				if flag.UpdatedAt != nil && !flag.UpdatedAt.IsZero() {
					_ = table.Append("Updated", flag.UpdatedAt.Format(TimeFormatDisplay))
				}

				_, _ = fmt.Fprintf(os.Stdout, "Feature Flag: %s\n\n", flag.Name)
				_ = table.Render()
			}

			return nil
		},
	}
}

// FeatureFlagsUpdateOptions holds the options for updating feature flags.
type FeatureFlagsUpdateOptions struct {
	Enabled *bool
	// ErrorMessage is nil when the flag was not given. An empty message
	// removes the custom message.
	ErrorMessage *string
}

func newFeatureFlagsUpdateCommand() *cobra.Command {
	var (
		opts         FeatureFlagsUpdateOptions
		enabledStr   string
		errorMessage string
	)

	cmd := &cobra.Command{
		Use:   "update FEATURE_FLAG_NAME",
		Short: "Update a feature flag",
		Long:  "Update the state or error message of a Cloud Foundry feature flag",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runFeatureFlagsUpdateCommand(cmd, args[0], opts)
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("error-message") {
				opts.ErrorMessage = &errorMessage
			}

			return validateFeatureFlagsUpdateOptions(&opts, enabledStr)
		},
	}

	cmd.Flags().StringVar(&enabledStr, "enabled", "", "enable or disable the feature flag (true/false)")
	cmd.Flags().StringVar(&errorMessage, "error-message", "", "custom error message when flag is disabled (empty removes it)")

	return cmd
}

func validateFeatureFlagsUpdateOptions(opts *FeatureFlagsUpdateOptions, enabledStr string) error {
	if enabledStr == "" {
		return nil
	}

	switch enabledStr {
	case constants.BooleanTrue:
		trueVal := true
		opts.Enabled = &trueVal
	case constants.BooleanFalse:
		falseVal := false
		opts.Enabled = &falseVal
	default:
		return fmt.Errorf("enabled flag must be 'true' or 'false', got '%s': %w", enabledStr, ErrInvalidEnabledFlag)
	}

	return nil
}

func runFeatureFlagsUpdateCommand(cmd *cobra.Command, flagName string, opts FeatureFlagsUpdateOptions) error {
	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	ctx := context.Background()

	// Show the current state when there is nothing to change.
	if opts.Enabled == nil && opts.ErrorMessage == nil {
		flag, err := client.FeatureFlags().Get(ctx, flagName)
		if err != nil {
			return fmt.Errorf("failed to get feature flag '%s': %w", flagName, err)
		}

		_, _ = fmt.Fprintf(os.Stdout, "Feature flag '%s' current state:\n", flag.Name)
		printFeatureFlagState(flag)

		return nil
	}

	flag, err := client.FeatureFlags().Update(ctx, flagName, buildFeatureFlagUpdateRequest(opts))
	if err != nil {
		return fmt.Errorf("failed to update feature flag '%s': %w", flagName, err)
	}

	_, _ = fmt.Fprintf(os.Stdout, "Successfully updated feature flag '%s'\n", flag.Name)
	printFeatureFlagState(flag)

	return nil
}

func printFeatureFlagState(flag *capi.FeatureFlag) {
	_, _ = fmt.Fprintf(os.Stdout, "  Enabled: %t\n", flag.Enabled)

	if flag.CustomErrorMessage != nil {
		_, _ = fmt.Fprintf(os.Stdout, "  Error Message: %s\n", *flag.CustomErrorMessage)
	}
}

func buildFeatureFlagUpdateRequest(opts FeatureFlagsUpdateOptions) *capi.FeatureFlagUpdateRequest {
	updateReq := &capi.FeatureFlagUpdateRequest{}

	if opts.Enabled != nil {
		updateReq.Enabled = opts.Enabled
	}

	if opts.ErrorMessage != nil {
		if *opts.ErrorMessage == "" {
			updateReq.CustomErrorMessage = capi.Null[string]()
		} else {
			updateReq.CustomErrorMessage = capi.NewNullable(*opts.ErrorMessage)
		}
	}

	return updateReq
}

func newFeatureFlagsEnableCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "enable FEATURE_FLAG_NAME",
		Short: "Enable a feature flag",
		Long:  "Enable a Cloud Foundry feature flag",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagName := args[0]

			client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
			if err != nil {
				return err
			}

			ctx := context.Background()

			enabled := true
			updateReq := &capi.FeatureFlagUpdateRequest{
				Enabled: &enabled,
			}

			updatedFlag, err := client.FeatureFlags().Update(ctx, flagName, updateReq)
			if err != nil {
				return fmt.Errorf("failed to enable feature flag '%s': %w", flagName, err)
			}

			_, _ = fmt.Fprintf(os.Stdout, "Successfully enabled feature flag '%s'\n", updatedFlag.Name)

			return nil
		},
	}
}

func newFeatureFlagsDisableCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "disable FEATURE_FLAG_NAME",
		Short: "Disable a feature flag",
		Long:  "Disable a Cloud Foundry feature flag",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagName := args[0]

			client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
			if err != nil {
				return err
			}

			ctx := context.Background()

			enabled := false
			updateReq := &capi.FeatureFlagUpdateRequest{
				Enabled: &enabled,
			}

			updatedFlag, err := client.FeatureFlags().Update(ctx, flagName, updateReq)
			if err != nil {
				return fmt.Errorf("failed to disable feature flag '%s': %w", flagName, err)
			}

			_, _ = fmt.Fprintf(os.Stdout, "Successfully disabled feature flag '%s'\n", updatedFlag.Name)

			return nil
		},
	}
}
