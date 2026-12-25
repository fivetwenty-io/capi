package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fivetwenty-io/capi/v3/internal/constants"
	"github.com/fivetwenty-io/capi/v3/pkg/capi"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// NewEnvVarGroupsCommand creates the environment variable groups command group.
func NewEnvVarGroupsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "env-var-groups",
		Aliases: []string{"environment-variable-groups", "env-groups", "evg"},
		Short:   "Manage environment variable groups",
		Long:    "View and update environment variable groups (running and staging)",
	}

	cmd.AddCommand(newEnvVarGroupsGetCommand())
	cmd.AddCommand(newEnvVarGroupsUpdateCommand())

	return cmd
}

// EnvVar represents an environment variable for output formatting.
type EnvVar struct {
	Name  string `json:"name"  yaml:"name"`
	Value any    `json:"value" yaml:"value"`
}

func newEnvVarGroupsGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:       "get GROUP_NAME",
		Short:     "Get environment variable group",
		Long:      "Display environment variables for a specific group (running or staging)",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{LifecycleRunning, LifecycleStaging},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEnvVarGroupsGetCommand(cmd, args[0])
		},
	}
}

func runEnvVarGroupsGetCommand(cmd *cobra.Command, groupName string) error {
	err := validateGroupName(groupName)
	if err != nil {
		return err
	}

	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	envVarGroup, err := fetchEnvVarGroup(client, groupName)
	if err != nil {
		return err
	}

	envVarsList := convertEnvVarsToList(envVarGroup.Var)

	return outputEnvVarGroup(envVarGroup, envVarsList, groupName)
}

func validateGroupName(groupName string) error {
	if groupName != LifecycleRunning && groupName != LifecycleStaging {
		return fmt.Errorf("invalid group name '%s': %w. Valid groups: running, staging", groupName, ErrInvalidGroupName)
	}

	return nil
}

func fetchEnvVarGroup(client capi.Client, groupName string) (*capi.EnvironmentVariableGroup, error) {
	ctx := context.Background()

	envVarGroup, err := client.EnvironmentVariableGroups().Get(ctx, groupName)
	if err != nil {
		return nil, fmt.Errorf("failed to get environment variable group: %w", err)
	}

	return envVarGroup, nil
}

func convertEnvVarsToList(envVars map[string]any) []EnvVar {
	envVarsList := make([]EnvVar, 0, len(envVars))
	for key, value := range envVars {
		envVarsList = append(envVarsList, EnvVar{
			Name:  key,
			Value: value,
		})
	}

	sort.Slice(envVarsList, func(i, j int) bool { return envVarsList[i].Name < envVarsList[j].Name })

	return envVarsList
}

func outputEnvVarGroup(envVarGroup *capi.EnvironmentVariableGroup, envVarsList []EnvVar, groupName string) error {
	output := viper.GetString("output")
	switch output {
	case constants.FormatJSON:
		return outputEnvVarGroupJSON(envVarGroup, envVarsList)
	case constants.FormatYAML:
		return outputEnvVarGroupYAML(envVarGroup, envVarsList)
	default:
		return outputEnvVarGroupTable(envVarGroup, envVarsList, groupName)
	}
}

func outputEnvVarGroupJSON(envVarGroup *capi.EnvironmentVariableGroup, envVarsList []EnvVar) error {
	result := buildEnvVarGroupResult(envVarGroup, envVarsList)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(result)
	if err != nil {
		return fmt.Errorf("failed to encode environment variable group as JSON: %w", err)
	}

	return nil
}

func outputEnvVarGroupYAML(envVarGroup *capi.EnvironmentVariableGroup, envVarsList []EnvVar) error {
	result := buildEnvVarGroupResult(envVarGroup, envVarsList)
	encoder := yaml.NewEncoder(os.Stdout)

	err := encoder.Encode(result)
	if err != nil {
		return fmt.Errorf("failed to encode environment variable group as YAML: %w", err)
	}

	return nil
}

func buildEnvVarGroupResult(envVarGroup *capi.EnvironmentVariableGroup, envVarsList []EnvVar) map[string]any {
	return map[string]any{
		"name":                  envVarGroup.Name,
		"updated_at":            envVarGroup.UpdatedAt,
		keyEnvironmentVariables: envVarsList,
	}
}

func outputEnvVarGroupTable(envVarGroup *capi.EnvironmentVariableGroup, envVarsList []EnvVar, groupName string) error {
	_, _ = fmt.Fprintf(os.Stdout, "Environment Variable Group: %s\n", envVarGroup.Name)

	if envVarGroup.UpdatedAt != nil {
		_, _ = fmt.Fprintf(os.Stdout, "Updated: %s\n", envVarGroup.UpdatedAt.Format(TimeFormatDisplay))
	}

	_, _ = os.Stdout.WriteString("\n")

	if len(envVarsList) == 0 {
		_, _ = fmt.Fprintf(os.Stdout, "No environment variables found in group '%s'\n", groupName)

		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Name", "Value")

	for _, envVar := range envVarsList {
		valueStr := formatEnvVarValue(envVar.Value)
		_ = table.Append(envVar.Name, valueStr)
	}

	_ = table.Render()

	return nil
}

func formatEnvVarValue(value any) string {
	valueStr := fmt.Sprintf("%v", value)
	if len(valueStr) > constants.StringTruncationLength {
		return valueStr[:77] + "..."
	}

	return valueStr
}

// EnvVarUpdateOptions holds the options for updating environment variable groups.
type EnvVarUpdateOptions struct {
	EnvVars  []string
	Unset    []string
	FromFile string
}

func newEnvVarGroupsUpdateCommand() *cobra.Command {
	var opts EnvVarUpdateOptions

	cmd := &cobra.Command{
		Use:       "update GROUP_NAME",
		Short:     "Update environment variable group",
		Long:      "Update environment variables for a specific group (running or staging)",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{LifecycleRunning, LifecycleStaging},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEnvVarGroupsUpdateCommand(cmd, args[0], opts)
		},
	}

	cmd.Flags().StringSliceVarP(&opts.EnvVars, "set", "s", nil, "set environment variable (KEY=VALUE)")
	cmd.Flags().StringSliceVarP(&opts.Unset, "unset", "u", nil, "unset environment variable (KEY)")
	cmd.Flags().StringVarP(&opts.FromFile, "from-file", "f", "", "load environment variables from file")

	return cmd
}

func runEnvVarGroupsUpdateCommand(cmd *cobra.Command, groupName string, opts EnvVarUpdateOptions) error {
	err := validateGroupName(groupName)
	if err != nil {
		return err
	}

	client, err := CreateClientWithAPI(cmd.Flag("api").Value.String())
	if err != nil {
		return err
	}

	envVars, err := buildEnvVarChanges(opts)
	if err != nil {
		return err
	}

	updatedGroup, err := client.EnvironmentVariableGroups().Update(context.Background(), groupName, envVars)
	if err != nil {
		return fmt.Errorf("failed to update environment variable group: %w", err)
	}

	printUpdateSummary(updatedGroup, opts)

	return nil
}

// buildEnvVarChanges collects the variables to change. The API merges them
// into the group, and a null value removes a variable.
func buildEnvVarChanges(opts EnvVarUpdateOptions) (map[string]any, error) {
	changes := make(map[string]any)

	err := loadEnvVarsFromFileIfSpecified(opts.FromFile, changes)
	if err != nil {
		return nil, err
	}

	err = applyEnvVarUpdates(opts.EnvVars, changes)
	if err != nil {
		return nil, err
	}

	for _, key := range opts.Unset {
		changes[key] = nil
	}

	return changes, nil
}

func loadEnvVarsFromFileIfSpecified(fromFile string, updatedEnvVars map[string]any) error {
	if fromFile == "" {
		return nil
	}

	fileEnvVars, err := loadEnvVarsFromFile(fromFile)
	if err != nil {
		return fmt.Errorf("failed to load environment variables from file: %w", err)
	}

	for k, v := range fileEnvVars {
		updatedEnvVars[k] = v
	}

	return nil
}

func applyEnvVarUpdates(envVars []string, updatedEnvVars map[string]any) error {
	for _, envVar := range envVars {
		key, value, err := parseEnvVarString(envVar)
		if err != nil {
			return err
		}

		updatedEnvVars[key] = value
	}

	return nil
}

func parseEnvVarString(envVar string) (string, string, error) {
	parts := strings.SplitN(envVar, "=", constants.KeyValueSplitParts)
	if len(parts) != constants.KeyValueSplitParts {
		return "", "", fmt.Errorf("invalid environment variable format '%s': %w. Expected KEY=VALUE", envVar, ErrInvalidEnvVarFormat)
	}

	return parts[0], parts[1], nil
}

func printUpdateSummary(updatedGroup *capi.EnvironmentVariableGroup, opts EnvVarUpdateOptions) {
	_, _ = fmt.Fprintf(os.Stdout, "Successfully updated environment variable group '%s'\n", updatedGroup.Name)

	if len(opts.EnvVars) > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "Set %d environment variable(s)\n", len(opts.EnvVars))
	}

	if len(opts.Unset) > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "Unset %d environment variable(s): %s\n", len(opts.Unset), strings.Join(opts.Unset, ", "))
	}

	if opts.FromFile != "" {
		_, _ = fmt.Fprintf(os.Stdout, "Loaded environment variables from file: %s\n", opts.FromFile)
	}
}

// loadEnvVarsFromFile loads environment variables from a file
// Supports .env format (KEY=VALUE per line) and JSON/YAML formats.
func loadEnvVarsFromFile(filename string) (map[string]any, error) {
	cleanPath, err := validateAndCleanFilePath(filename)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(cleanPath) // #nosec G304 - path is validated and cleaned
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return parseEnvVarsFromData(data)
}

func validateAndCleanFilePath(filename string) (string, error) {
	cleanPath := filepath.Clean(filename)

	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve path: %w", err)
	}

	// Additional validation: ensure the path doesn't contain directory traversal sequences
	if strings.Contains(cleanPath, "..") {
		return "", fmt.Errorf("path contains directory traversal sequences: %s: %w", filename, constants.ErrDirectoryTraversalDetected)
	}

	// Check if file exists and is a regular file (not directory or special file)
	info, err := os.Stat(absPath)
	if err != nil {
		return "", fmt.Errorf("file access error: %w", err)
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %s", constants.ErrNotRegularFile, filename)
	}

	return absPath, nil
}

func parseEnvVarsFromData(data []byte) (map[string]any, error) {
	if json.Valid(data) {
		return parseEnvVarsFromJSON(data)
	}

	// Decoding into strings keeps numbers and booleans as they were written,
	// because the API accepts only string values.
	var values map[string]*string

	err := yaml.Unmarshal(data, &values)
	if err == nil {
		envVars := make(map[string]any, len(values))

		for key, value := range values {
			if value == nil {
				envVars[key] = nil
			} else {
				envVars[key] = *value
			}
		}

		return envVars, nil
	}

	// Parse as .env format (KEY=VALUE per line)
	return parseEnvFormat(string(data))
}

func parseEnvVarsFromJSON(data []byte) (map[string]any, error) {
	var envVars map[string]any

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	err := decoder.Decode(&envVars)
	if err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	for key, value := range envVars {
		switch typed := value.(type) {
		case nil, string:
		case bool, json.Number:
			envVars[key] = fmt.Sprint(typed)
		default:
			return nil, fmt.Errorf("environment variable '%s' must be a string, number, or boolean: %w", key, ErrInvalidEnvFileFormat)
		}
	}

	return envVars, nil
}

func parseEnvFormat(content string) (map[string]any, error) {
	envVars := make(map[string]any)
	lines := strings.Split(content, "\n")

	for lineIndex, line := range lines {
		line = strings.TrimSpace(line)
		if shouldSkipLine(line) {
			continue
		}

		key, value, err := parseEnvLine(line, lineIndex+1)
		if err != nil {
			return nil, err
		}

		envVars[key] = value
	}

	return envVars, nil
}

func shouldSkipLine(line string) bool {
	return line == "" || strings.HasPrefix(line, "#")
}

func parseEnvLine(line string, lineNum int) (string, string, error) {
	parts := strings.SplitN(line, "=", constants.KeyValueSplitParts)
	if len(parts) != constants.KeyValueSplitParts {
		return "", "", fmt.Errorf("invalid .env format on line %d: %s: %w", lineNum, line, ErrInvalidEnvFileFormat)
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	value = removeQuotes(value)

	return key, value, nil
}

func removeQuotes(value string) string {
	if len(value) < len(`""`) {
		return value
	}

	if (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) ||
		(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
		return value[1 : len(value)-1]
	}

	return value
}
