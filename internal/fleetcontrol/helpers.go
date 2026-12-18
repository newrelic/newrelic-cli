package fleetcontrol

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

// Shared helper functions used across multiple commands
// These provide common functionality without code duplication

// GetOrganizationID retrieves the organization ID from the provided value or fetches it from the API.
// This is used by commands that need an organization ID but make it optional in their flags.
//
// Parameters:
//   - providedOrgID: The organization ID provided by the user (may be empty)
//
// Returns:
//   - The organization ID (either provided or fetched)
func GetOrganizationID(providedOrgID string) string {
	if providedOrgID != "" {
		return providedOrgID
	}

	org, err := client.NRClient.Organization.GetOrganization()
	if err != nil {
		log.Warnf("Failed to get organization: %v", err)
		return ""
	}
	return org.ID
}

// ParseTags converts tag strings in the format "key:value1,value2" into FleetControlTagInput structs.
// Tags are used to organize and categorize fleet resources.
//
// Format: Each tag string should be "key:value1,value2" where:
//   - key: The tag key (required, cannot be empty)
//   - value1,value2: Comma-separated values for this key (required, cannot be empty)
//
// Parameters:
//   - tagStrings: Array of tag strings to parse
//
// Returns:
//   - Array of FleetControlTagInput structs
//   - Error if any tag has invalid format
//
// Example:
//
//	tags, err := ParseTags([]string{"env:prod,staging", "team:platform"})
//	// Returns: [{Key: "env", Values: ["prod", "staging"]}, {Key: "team", Values: ["platform"]}]
func ParseTags(tagStrings []string) ([]fleetcontrol.FleetControlTagInput, error) {
	if len(tagStrings) == 0 {
		return nil, nil
	}

	tags := make([]fleetcontrol.FleetControlTagInput, 0, len(tagStrings))

	for _, tagStr := range tagStrings {
		// Split on first colon to separate key from values
		parts := strings.SplitN(tagStr, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid tag format '%s': expected 'key:value1,value2'", tagStr)
		}

		key := strings.TrimSpace(parts[0])
		if key == "" {
			return nil, fmt.Errorf("tag key cannot be empty in '%s'", tagStr)
		}

		valueStr := strings.TrimSpace(parts[1])
		if valueStr == "" {
			return nil, fmt.Errorf("tag values cannot be empty in '%s'", tagStr)
		}

		// Split values on comma and trim whitespace
		values := strings.Split(valueStr, ",")
		for i := range values {
			values[i] = strings.TrimSpace(values[i])
		}

		tags = append(tags, fleetcontrol.FleetControlTagInput{
			Key:    key,
			Values: values,
		})
	}

	return tags, nil
}

// ParseAgentSpec parses an agent specification string into a FleetControlAgentInput struct.
// Agent specs are used to define agent configurations for deployments.
//
// Format: "AgentType:Version:ConfigVersionID1,ConfigVersionID2,..."
//   - AgentType: The type of agent (e.g., NRInfra, NRDOT)
//   - Version: The agent version (e.g., 1.70.0, 2.0.0)
//   - ConfigVersionIDs: Comma-separated list of configuration version IDs
//
// Parameters:
//   - agentSpec: Agent specification string to parse
//
// Returns:
//   - FleetControlAgentInput struct
//   - Error if format is invalid
//
// Example:
//
//	agent, err := ParseAgentSpec("NRInfra:1.70.0:version1,version2")
//	// Returns: {AgentType: "NRInfra", Version: "1.70.0", ConfigurationVersionList: [{ID: "version1"}, {ID: "version2"}]}
func ParseAgentSpec(agentSpec string) (fleetcontrol.FleetControlAgentInput, error) {
	// Split on colon to separate AgentType:Version:ConfigVersionIDs
	parts := strings.SplitN(agentSpec, ":", 3)
	if len(parts) != 3 {
		return fleetcontrol.FleetControlAgentInput{}, fmt.Errorf("expected format 'AgentType:Version:ConfigVersionID1,ConfigVersionID2' but got '%s'", agentSpec)
	}

	agentType := strings.TrimSpace(parts[0])
	version := strings.TrimSpace(parts[1])
	configVersionsStr := strings.TrimSpace(parts[2])

	// Validate required fields
	if agentType == "" {
		return fleetcontrol.FleetControlAgentInput{}, fmt.Errorf("agent type cannot be empty")
	}
	if version == "" {
		return fleetcontrol.FleetControlAgentInput{}, fmt.Errorf("agent version cannot be empty")
	}
	if configVersionsStr == "" {
		return fleetcontrol.FleetControlAgentInput{}, fmt.Errorf("configuration version IDs cannot be empty")
	}

	// Split configuration version IDs on comma
	configVersionIDs := strings.Split(configVersionsStr, ",")
	configVersionList := make([]fleetcontrol.FleetControlConfigurationVersionListInput, 0, len(configVersionIDs))

	for _, versionID := range configVersionIDs {
		versionID = strings.TrimSpace(versionID)
		if versionID == "" {
			continue // Skip empty entries
		}
		configVersionList = append(configVersionList, fleetcontrol.FleetControlConfigurationVersionListInput{
			ID: versionID,
		})
	}

	if len(configVersionList) == 0 {
		return fleetcontrol.FleetControlAgentInput{}, fmt.Errorf("at least one configuration version ID is required")
	}

	return fleetcontrol.FleetControlAgentInput{
		AgentType:                agentType,
		Version:                  version,
		ConfigurationVersionList: configVersionList,
	}, nil
}

// ValidateAgentVersionsForFleet validates that agent versions are compatible with the fleet type.
// The "*" wildcard version is only allowed for KUBERNETESCLUSTER fleets, not HOST fleets.
//
// Parameters:
//   - fleetID: The ID of the fleet to validate against
//   - agents: The agent configurations to validate
//
// Returns:
//   - Error if validation fails (e.g., "*" used with HOST fleet)
func ValidateAgentVersionsForFleet(fleetID string, agents []fleetcontrol.FleetControlAgentInput) error {
	// Fetch the fleet entity to check its managed entity type
	entityInterface, err := client.NRClient.FleetControl.GetEntity(fleetID)
	if err != nil {
		return fmt.Errorf("failed to fetch fleet details for validation: %w", err)
	}

	if entityInterface == nil {
		return fmt.Errorf("fleet with ID '%s' not found", fleetID)
	}

	// Type assert to fleet entity
	fleetEntity, ok := (*entityInterface).(*fleetcontrol.EntityManagementFleetEntity)
	if !ok {
		return fmt.Errorf("entity '%s' is not a fleet", fleetID)
	}

	// Check if this is a HOST fleet
	isHostFleet := string(fleetEntity.ManagedEntityType) == "HOST"

	// If it's a HOST fleet, validate that no agent uses "*" as version
	if isHostFleet {
		for _, agent := range agents {
			if agent.Version == "*" {
				return fmt.Errorf(
					"agent version '*' (wildcard) is not supported for HOST fleets. "+
						"Please specify an explicit version (e.g., '1.70.0'). "+
						"Wildcard versions are only supported for KUBERNETESCLUSTER fleets. "+
						"Fleet '%s' is of type: %s",
					fleetID, string(fleetEntity.ManagedEntityType))
			}
		}
	}

	// KUBERNETESCLUSTER fleets allow "*", so no validation needed
	return nil
}

// Type mappers - Convert YAML-validated string values to client library types
// These mappers ensure we use the YAML-validated values without bypassing validation

// MapManagedEntityType converts a validated managed entity type string to the client library type.
// This function should ONLY be called after YAML validation has confirmed the value is allowed.
//
// Parameters:
//   - typeStr: The managed entity type string (already validated by framework)
//
// Returns:
//   - The corresponding FleetControlManagedEntityType
//   - Error if the type is not recognized (should never happen after YAML validation)
func MapManagedEntityType(typeStr string) (fleetcontrol.FleetControlManagedEntityType, error) {
	// Note: YAML validation has already confirmed this value is in allowed_values
	// This mapping must match the YAML allowed_values exactly
	switch strings.ToUpper(typeStr) {
	case "HOST":
		return fleetcontrol.FleetControlManagedEntityTypeTypes.HOST, nil
	case "KUBERNETESCLUSTER":
		return fleetcontrol.FleetControlManagedEntityTypeTypes.KUBERNETESCLUSTER, nil
	default:
		// This should never happen if YAML validation is working correctly
		return fleetcontrol.FleetControlManagedEntityType(""), fmt.Errorf(
			"unrecognized managed entity type '%s' - YAML validation may have failed", typeStr)
	}
}

// fleetConfigurationForcedLegacyAgentTypePrefix is an agentType prefix that must never receive
// the "AgentConfig" configurationType default. PipelineControlGateway and its variants
// (PipelineControlGatewayConfig, PipelineControlGatewayConfigMode) don't have "AgentConfig"
// classified in their agent-type registries on the fleet-management side.
const fleetConfigurationForcedLegacyAgentTypePrefix = "pipelinecontrol"

// fleetConfigurationForcedLegacyManagedEntityType is the one managedEntityType value that must
// never receive the "AgentConfig" default.
//
// Not reachable via --managed-entity-type's current allowed_values (HOST, KUBERNETESCLUSTER) -
// kept as defense-in-depth in case that allow-list is ever widened to include APPLICATION.
const fleetConfigurationForcedLegacyManagedEntityType = "application"

// fleetConfigurationMustStayLegacy reports whether agentType or managedEntityType forces a
// configuration to remain legacy (null configurationType), regardless of the default or an
// explicit --configuration-type/--legacy-config choice.
func fleetConfigurationMustStayLegacy(agentType, managedEntityType string) bool {
	return strings.HasPrefix(strings.ToLower(agentType), fleetConfigurationForcedLegacyAgentTypePrefix) ||
		strings.EqualFold(managedEntityType, fleetConfigurationForcedLegacyManagedEntityType)
}

// ResolveFleetConfigurationType resolves the configurationType to send when creating a fleet
// configuration, applying the "AgentConfig" default, the --legacy-config escape hatch, and the
// forced-legacy exceptions for certain agent/managed-entity types.
//
// Parameters:
//   - configurationType: the value of --configuration-type (already defaulted to "AgentConfig"
//     by the YAML framework if the flag wasn't passed)
//   - explicitlySet: whether --configuration-type was explicitly passed on the command line.
//     Needed because the flag's YAML default means its resolved value alone can't distinguish
//     "user asked for AgentConfig" from "user didn't say anything".
//   - legacyConfig: the value of --legacy-config
//   - agentType, managedEntityType: the target agent/managed-entity type
//
// Returns:
//   - The configurationType to send ("" for a legacy configuration), or an error if the flags
//     are mutually exclusive or contradict a forced-legacy agent/managed-entity type.
func ResolveFleetConfigurationType(configurationType string, explicitlySet, legacyConfig bool, agentType, managedEntityType string) (string, error) {
	if explicitlySet && legacyConfig {
		return "", fmt.Errorf("--configuration-type and --legacy-config are mutually exclusive, use only one")
	}

	if fleetConfigurationMustStayLegacy(agentType, managedEntityType) {
		if explicitlySet {
			return "", fmt.Errorf(
				"agent type '%s' / managed entity type '%s' must use a legacy configuration; omit --configuration-type or pass --legacy-config",
				agentType, managedEntityType)
		}
		return "", nil
	}

	if legacyConfig {
		return "", nil
	}

	return configurationType, nil
}

// MapScopeType converts a validated scope type string to the client library type.
// This function should ONLY be called after YAML validation has confirmed the value is allowed.
//
// Parameters:
//   - typeStr: The scope type string (already validated by framework)
//
// Returns:
//   - The corresponding FleetControlEntityScope
//   - Error if the type is not recognized (should never happen after YAML validation)
func MapScopeType(typeStr string) (fleetcontrol.FleetControlEntityScope, error) {
	// Note: YAML validation has already confirmed this value is in allowed_values
	// This mapping must match the YAML allowed_values exactly
	switch strings.ToUpper(typeStr) {
	case "ACCOUNT":
		return fleetcontrol.FleetControlEntityScopeTypes.ACCOUNT, nil
	case "ORGANIZATION":
		return fleetcontrol.FleetControlEntityScopeTypes.ORGANIZATION, nil
	default:
		// This should never happen if YAML validation is working correctly
		return fleetcontrol.FleetControlEntityScope(""), fmt.Errorf(
			"unrecognized scope type '%s' - YAML validation may have failed", typeStr)
	}
}

// MapConfigurationMode converts a validated mode string to the client library type.
// This function should ONLY be called after YAML validation has confirmed the value is allowed.
//
// Parameters:
//   - modeStr: The mode string (already validated by framework)
//
// Returns:
//   - The corresponding GetConfigurationMode
//   - Error if the mode is not recognized (should never happen after YAML validation)
func MapConfigurationMode(modeStr string) (fleetcontrol.GetConfigurationMode, error) {
	// Note: YAML validation has already confirmed this value is in allowed_values
	// This mapping must match the YAML allowed_values exactly
	switch strings.ToLower(modeStr) {
	case "configentity", "":
		return fleetcontrol.GetConfigurationModeTypes.ConfigEntity, nil
	case "configversionentity":
		return fleetcontrol.GetConfigurationModeTypes.ConfigVersionEntity, nil
	default:
		// This should never happen if YAML validation is working correctly
		return fleetcontrol.GetConfigurationMode(""), fmt.Errorf(
			"unrecognized configuration mode '%s' - YAML validation may have failed", modeStr)
	}
}

// MapOperatingSystemType converts a validated operating system type string to the client library type.
// This function should ONLY be called after YAML validation has confirmed the value is allowed.
//
// Parameters:
//   - osStr: The operating system type string (already validated by framework)
//
// Returns:
//   - The corresponding FleetControlOperatingSystemType
//   - Error if the type is not recognized (should never happen after YAML validation)
func MapOperatingSystemType(osStr string) (fleetcontrol.FleetControlOperatingSystemType, error) {
	// Note: YAML validation has already confirmed this value is in allowed_values
	// This mapping must match the YAML allowed_values exactly
	switch strings.ToUpper(osStr) {
	case "LINUX":
		return fleetcontrol.FleetControlOperatingSystemTypeTypes.LINUX, nil
	case "WINDOWS":
		return fleetcontrol.FleetControlOperatingSystemTypeTypes.WINDOWS, nil
	default:
		// This should never happen if YAML validation is working correctly
		return fleetcontrol.FleetControlOperatingSystemType(""), fmt.Errorf(
			"unrecognized operating system type '%s' - YAML validation may have failed", osStr)
	}
}

// BuildFleetTraitsInput builds the traits for a new fleet.
// It returns nil when neither value is set, so the API applies its defaults.
// The values are not checked here. The API validates them, so new products don't need a CLI release.
func BuildFleetTraitsInput(agentControlMode string, products []string) *fleetcontrol.FleetControlFleetTraitsCreateInput {
	if agentControlMode == "" && len(products) == 0 {
		return nil
	}

	traits := &fleetcontrol.FleetControlFleetTraitsCreateInput{
		AgentControlMode: fleetcontrol.FleetControlFleetAgentControlMode(strings.ToUpper(agentControlMode)),
	}
	for _, p := range products {
		traits.Products = append(traits.Products, fleetcontrol.FleetControlFleetProduct(strings.ToUpper(strings.TrimSpace(p))))
	}
	return traits
}

// ErrorResponse represents an error response with consistent field ordering.
// Status field comes first, followed by error message.
// Code is the NerdGraph error class (for example AGENT_CONTROL_MODE_MISMATCH), when the API returns one.
type ErrorResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Code   string `json:"code,omitempty"`
}

// PrintError outputs an error as JSON with "status", "error" and, if known, "code" keys.
// This allows errors to be parsed by consumers expecting JSON output.
// Uses custom JSON marshaling to ensure field order: status first, then error.
//
// Parameters:
//   - err: The error to print
//
// Returns:
//   - Error from output.Print (typically nil)
func PrintError(err error) error {
	response := ErrorResponse{
		Status: "failed",
		Error:  err.Error(),
		Code:   GraphQLErrorClass(err),
	}
	return printJSON(response)
}

// PrintErrorAndFail prints the error like PrintError, then returns it so the CLI exits with a non-zero code.
// Use it where scripts and CI jobs must see the failure.
func PrintErrorAndFail(err error) error {
	if printErr := PrintError(err); printErr != nil {
		return printErr
	}
	return err
}

// GraphQLErrorClass returns the first NerdGraph error class (extensions.errorClass) found in err, or "".
//
// newrelic-client-go returns GraphQL errors as a type from its internal package, so the CLI can't
// use errors.As on it. The type has exported JSON fields, so we read the class by marshaling each
// error in the chain to JSON.
func GraphQLErrorClass(err error) string {
	for e := err; e != nil; e = errors.Unwrap(e) {
		data, marshalErr := json.Marshal(e)
		if marshalErr != nil {
			continue
		}

		var resp struct {
			Errors []struct {
				Extensions struct {
					ErrorClass string `json:"errorClass"`
				} `json:"extensions"`
			} `json:"errors"`
		}
		if json.Unmarshal(data, &resp) != nil {
			continue
		}

		for _, gqlErr := range resp.Errors {
			if gqlErr.Extensions.ErrorClass != "" {
				return gqlErr.Extensions.ErrorClass
			}
		}
	}
	return ""
}

// printJSON marshals and prints data as JSON with preserved field order.
// This bypasses the output.Print prettyjson formatter which sorts keys alphabetically.
//
// Parameters:
//   - data: The data to marshal and print
//
// Returns:
//   - Error if marshaling fails
func printJSON(data interface{}) error {
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	fmt.Fprintln(os.Stdout, string(jsonBytes))
	return nil
}

// FleetResponseWrapper wraps fleet entity output with consistent status and error fields.
// Used to provide a uniform response structure across all fleet management commands.
type FleetResponseWrapper struct {
	Status            string                                    `json:"status"`
	Error             string                                    `json:"error"`
	ID                string                                    `json:"id,omitempty"`
	Name              string                                    `json:"name,omitempty"`
	Type              string                                    `json:"type,omitempty"`
	ManagedEntityType string                                    `json:"managedEntityType,omitempty"`
	OperatingSystem   *fleetcontrol.FleetControlOperatingSystem `json:"operatingSystem,omitempty"`
	Scope             *fleetcontrol.FleetControlScopedReference `json:"scope,omitempty"`
	Tags              []fleetcontrol.FleetControlTag            `json:"tags,omitempty"`
	Product           []string                                  `json:"product,omitempty"`
	Traits            *FleetTraitsOutput                        `json:"traits,omitempty"`
	Description       string                                    `json:"description,omitempty"`
	CreatedAt         int64                                     `json:"createdAt,omitempty"`
	UpdatedAt         int64                                     `json:"updatedAt,omitempty"`
}

// FleetListResponseWrapper wraps a list of fleet entities with consistent status and error fields.
type FleetListResponseWrapper struct {
	Status string              `json:"status"`
	Error  string              `json:"error"`
	Fleets []FleetEntityOutput `json:"fleets,omitempty"`
}

// PrintFleetSuccess outputs successful fleet data wrapped with status and error fields.
// This provides a consistent response structure: status="success", error="", <fleet fields>
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - fleet: The fleet entity output to wrap and print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintFleetSuccess(fleet *FleetEntityOutput) error {
	response := FleetResponseWrapper{
		Status:            "success",
		Error:             "",
		ID:                fleet.ID,
		Name:              fleet.Name,
		Type:              fleet.Type,
		ManagedEntityType: fleet.ManagedEntityType,
		Description:       fleet.Description,
		CreatedAt:         fleet.CreatedAt,
		UpdatedAt:         fleet.UpdatedAt,
	}

	if fleet.Scope.ID != "" {
		response.Scope = &fleet.Scope
	}

	if fleet.OperatingSystem != nil {
		response.OperatingSystem = fleet.OperatingSystem
	}

	if len(fleet.Tags) > 0 {
		response.Tags = fleet.Tags
	}

	if len(fleet.Product) > 0 {
		response.Product = fleet.Product
	}

	response.Traits = fleet.Traits

	return printJSON(response)
}

// PrintFleetListSuccess outputs a successful list of fleets wrapped with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - fleets: The list of fleet entities to wrap and print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintFleetListSuccess(fleets []FleetEntityOutput) error {
	response := FleetListResponseWrapper{
		Status: "success",
		Error:  "",
		Fleets: fleets,
	}
	return printJSON(response)
}

// FleetDeleteResponseWrapper wraps delete result with consistent status and error fields.
type FleetDeleteResponseWrapper struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	ID     string `json:"id,omitempty"`
}

// PrintDeleteSuccess outputs successful delete operation with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - id: The ID of the deleted fleet
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintDeleteSuccess(id string) error {
	response := FleetDeleteResponseWrapper{
		Status: "success",
		Error:  "",
		ID:     id,
	}
	return printJSON(response)
}

// PrintDeleteBulkSuccess outputs successful bulk delete operations as a list.
// Each element in the list has status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - results: The list of delete results to print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintDeleteBulkSuccess(results []FleetDeleteResponseWrapper) error {
	return printJSON(results)
}

// FleetTraitsOutput holds the fixed properties of a fleet, set when the fleet is created.
type FleetTraitsOutput struct {
	AgentControlMode string   `json:"agentControlMode,omitempty"`
	Products         []string `json:"products"`
}

// newFleetTraitsOutput returns nil when the API returned no traits at all.
func newFleetTraitsOutput[P ~string](agentControlMode string, products []P) *FleetTraitsOutput {
	if agentControlMode == "" && len(products) == 0 {
		return nil
	}
	out := &FleetTraitsOutput{AgentControlMode: agentControlMode, Products: make([]string, len(products))}
	for i, p := range products {
		out.Products[i] = string(p)
	}
	return out
}

// FleetEntityOutput is a filtered representation of a fleet entity containing only user-relevant fields.
// This removes verbose metadata and internal structures that aren't useful for command output.
type FleetEntityOutput struct {
	ID                string                                    `json:"id"`
	Name              string                                    `json:"name"`
	Type              string                                    `json:"type,omitempty"`
	ManagedEntityType string                                    `json:"managedEntityType,omitempty"`
	OperatingSystem   *fleetcontrol.FleetControlOperatingSystem `json:"operatingSystem,omitempty"`
	Scope             fleetcontrol.FleetControlScopedReference  `json:"scope,omitempty"`
	Tags              []fleetcontrol.FleetControlTag            `json:"tags,omitempty"`
	Product           []string                                  `json:"product,omitempty"`
	Traits            *FleetTraitsOutput                        `json:"traits,omitempty"`
	Description       string                                    `json:"description,omitempty"`
	CreatedAt         int64                                     `json:"createdAt,omitempty"`
	UpdatedAt         int64                                     `json:"updatedAt,omitempty"`
}

// FilterFleetEntity creates a filtered output from a fleet entity, removing verbose fields.
// This keeps only the fields that correspond to command flags or essential metadata.
//
// Parameters:
//   - entity: The fleet entity from the API response
//
// Returns:
//   - Filtered fleet entity output
func FilterFleetEntity(entity fleetcontrol.FleetControlFleetEntityResult) *FleetEntityOutput {
	output := &FleetEntityOutput{
		ID:   entity.ID,
		Name: entity.Name,
	}

	// Add optional string fields
	if entity.Type != "" {
		output.Type = entity.Type
	}

	if entity.ManagedEntityType != "" {
		output.ManagedEntityType = string(entity.ManagedEntityType)
	}

	// Add scope (always present)
	output.Scope = entity.Scope

	// Add operating system if present (only applicable for HOST fleets)
	if entity.OperatingSystem.Type != "" {
		output.OperatingSystem = &entity.OperatingSystem
	}

	// Add tags if present
	if len(entity.Tags) > 0 {
		output.Tags = entity.Tags
	}

	// Add product if present and not empty
	if len(entity.Product) > 0 {
		output.Product = entity.Product
	}

	output.Traits = newFleetTraitsOutput(string(entity.Traits.AgentControlMode), entity.Traits.Products)

	// Add description if present
	if entity.Description != "" {
		output.Description = entity.Description
	}

	// Add timestamps from metadata
	// EpochMilliseconds is a time.Time under the hood, convert to Unix milliseconds
	createdTime := time.Time(entity.Metadata.CreatedAt)
	if !createdTime.IsZero() {
		output.CreatedAt = createdTime.UnixMilli()
	}

	updatedTime := time.Time(entity.Metadata.UpdatedAt)
	if !updatedTime.IsZero() {
		output.UpdatedAt = updatedTime.UnixMilli()
	}

	return output
}

// FilterFleetEntityFromEntityManagement creates a filtered output from an EntityManagementFleetEntity.
// This is used for the get and search commands which use the EntityManagement API.
//
// Parameters:
//   - entity: The fleet entity from EntityManagement API
//   - showTags: Whether to include tags in the output
//
// Returns:
//   - Filtered fleet entity output
func FilterFleetEntityFromEntityManagement(entity fleetcontrol.EntityManagementFleetEntity, showTags bool) *FleetEntityOutput {
	output := &FleetEntityOutput{
		ID:   entity.ID,
		Name: entity.Name,
	}

	// Add optional string fields
	if entity.Type != "" {
		output.Type = entity.Type
	}

	if entity.ManagedEntityType != "" {
		output.ManagedEntityType = string(entity.ManagedEntityType)
	}

	// Convert EntityManagementScopedReference to FleetControlScopedReference
	output.Scope = fleetcontrol.FleetControlScopedReference{
		ID:   entity.Scope.ID,
		Type: fleetcontrol.FleetControlEntityScope(entity.Scope.Type),
	}

	// Add operating system if present (only applicable for HOST fleets)
	// Convert EntityManagementOperatingSystem to FleetControlOperatingSystem
	if entity.OperatingSystem.Type != "" {
		output.OperatingSystem = &fleetcontrol.FleetControlOperatingSystem{
			Type: fleetcontrol.FleetControlOperatingSystemType(entity.OperatingSystem.Type),
		}
	}

	// Convert tags from EntityManagementTag to FleetControlTag
	// Only include tags if showTags flag is true
	if showTags && len(entity.Tags) > 0 {
		tags := make([]fleetcontrol.FleetControlTag, len(entity.Tags))
		for i, tag := range entity.Tags {
			tags[i] = fleetcontrol.FleetControlTag(tag)
		}
		output.Tags = tags
	}

	// Add product if present and not empty
	if len(entity.Product) > 0 {
		output.Product = entity.Product
	}

	output.Traits = newFleetTraitsOutput(string(entity.Traits.AgentControlMode), entity.Traits.Products)

	// Add description if present
	if entity.Description != "" {
		output.Description = entity.Description
	}

	// Add timestamps from metadata
	// EpochMilliseconds is a time.Time under the hood, convert to Unix milliseconds
	createdTime := time.Time(entity.Metadata.CreatedAt)
	if !createdTime.IsZero() {
		output.CreatedAt = createdTime.UnixMilli()
	}

	updatedTime := time.Time(entity.Metadata.UpdatedAt)
	if !updatedTime.IsZero() {
		output.UpdatedAt = updatedTime.UnixMilli()
	}

	return output
}

// ConfigurationResponseWrapper wraps configuration output with consistent status and error fields.
// Used for create, add-version, and get operations on configurations.
type ConfigurationResponseWrapper struct {
	Status string      `json:"status"`
	Error  string      `json:"error"`
	Result interface{} `json:"result,omitempty"`
}

// PrintConfigurationSuccess outputs successful configuration data wrapped with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - result: The configuration result to wrap and print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintConfigurationSuccess(result interface{}) error {
	response := ConfigurationResponseWrapper{
		Status: "success",
		Error:  "",
		Result: result,
	}
	return printJSON(response)
}

// ConfigurationMetadataOutput represents the entity metadata for a fleet configuration, as
// returned by the get command's --show-metadata mode (via the EntityManagement API, rather
// than the raw content the Blob Service returns).
type ConfigurationMetadataOutput struct {
	ID                string                                    `json:"id"`
	Name              string                                    `json:"name,omitempty"`
	AgentType         string                                    `json:"agentType,omitempty"`
	ManagedEntityType string                                    `json:"managedEntityType,omitempty"`
	OperatingSystem   *fleetcontrol.FleetControlOperatingSystem `json:"operatingSystem,omitempty"`
	// ConfigurationType is nil (serialized as JSON null) for legacy/unmigrated configurations.
	ConfigurationType *string                        `json:"configurationType"`
	VersionCount      int                            `json:"versionCount,omitempty"`
	Tags              []fleetcontrol.FleetControlTag `json:"tags,omitempty"`
	CreatedAt         int64                          `json:"createdAt,omitempty"`
	UpdatedAt         int64                          `json:"updatedAt,omitempty"`
}

// FilterAgentConfigurationEntityFromEntityManagement creates a filtered metadata output from an
// EntityManagementAgentConfigurationEntity, for the get command's --show-metadata mode.
func FilterAgentConfigurationEntityFromEntityManagement(entity fleetcontrol.EntityManagementAgentConfigurationEntity) *ConfigurationMetadataOutput {
	output := &ConfigurationMetadataOutput{
		ID:        entity.ID,
		Name:      entity.Name,
		AgentType: entity.AgentType,
	}

	if entity.ManagedEntityType != "" {
		output.ManagedEntityType = string(entity.ManagedEntityType)
	}

	if entity.OperatingSystem.Type != "" {
		output.OperatingSystem = &fleetcontrol.FleetControlOperatingSystem{
			Type: fleetcontrol.FleetControlOperatingSystemType(entity.OperatingSystem.Type),
		}
	}

	if entity.ConfigurationType != "" {
		configurationType := entity.ConfigurationType
		output.ConfigurationType = &configurationType
	}

	output.VersionCount = entity.VersionCount

	if len(entity.Tags) > 0 {
		tags := make([]fleetcontrol.FleetControlTag, len(entity.Tags))
		for i, tag := range entity.Tags {
			tags[i] = fleetcontrol.FleetControlTag(tag)
		}
		output.Tags = tags
	}

	createdTime := time.Time(entity.Metadata.CreatedAt)
	if !createdTime.IsZero() {
		output.CreatedAt = createdTime.UnixMilli()
	}

	updatedTime := time.Time(entity.Metadata.UpdatedAt)
	if !updatedTime.IsZero() {
		output.UpdatedAt = updatedTime.UnixMilli()
	}

	return output
}

// ConfigurationVersionMetadataOutput represents the entity metadata for a fleet configuration
// version, as returned by the get command's --show-metadata mode. A version does not carry a
// configurationType itself - that lives on its parent AgentConfigurationEntity.
type ConfigurationVersionMetadataOutput struct {
	ID                 string `json:"id"`
	Name               string `json:"name,omitempty"`
	AgentConfiguration string `json:"agentConfiguration"`
	Version            int    `json:"version,omitempty"`
	CreatedAt          int64  `json:"createdAt,omitempty"`
	UpdatedAt          int64  `json:"updatedAt,omitempty"`
}

// FilterAgentConfigurationVersionEntityFromEntityManagement creates a filtered metadata output
// from an EntityManagementAgentConfigurationVersionEntity, for the get command's --show-metadata mode.
func FilterAgentConfigurationVersionEntityFromEntityManagement(entity fleetcontrol.EntityManagementAgentConfigurationVersionEntity) *ConfigurationVersionMetadataOutput {
	output := &ConfigurationVersionMetadataOutput{
		ID:                 entity.ID,
		Name:               entity.Name,
		AgentConfiguration: entity.AgentConfiguration,
		Version:            entity.Version,
	}

	createdTime := time.Time(entity.Metadata.CreatedAt)
	if !createdTime.IsZero() {
		output.CreatedAt = createdTime.UnixMilli()
	}

	updatedTime := time.Time(entity.Metadata.UpdatedAt)
	if !updatedTime.IsZero() {
		output.UpdatedAt = updatedTime.UnixMilli()
	}

	return output
}

// ConfigurationDeleteResponseWrapper wraps configuration delete result with consistent status and error fields.
type ConfigurationDeleteResponseWrapper struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	ID     string `json:"id,omitempty"`
}

// PrintConfigurationDeleteSuccess outputs successful configuration delete operation with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - id: The ID of the deleted configuration
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintConfigurationDeleteSuccess(id string) error {
	response := ConfigurationDeleteResponseWrapper{
		Status: "success",
		Error:  "",
		ID:     id,
	}
	return printJSON(response)
}

// DeploymentResponseWrapper wraps deployment output with consistent status and error fields.
// Used for create and update operations on deployments.
type DeploymentResponseWrapper struct {
	Status string      `json:"status"`
	Error  string      `json:"error"`
	Result interface{} `json:"result,omitempty"`
}

// PrintDeploymentSuccess outputs successful deployment data wrapped with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - result: The deployment result to wrap and print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintDeploymentSuccess(result interface{}) error {
	response := DeploymentResponseWrapper{
		Status: "success",
		Error:  "",
		Result: result,
	}
	return printJSON(response)
}

// DeploymentDeleteResponseWrapper wraps deployment delete result with consistent status and error fields.
type DeploymentDeleteResponseWrapper struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	ID     string `json:"id,omitempty"`
}

// PrintDeploymentDeleteSuccess outputs successful deployment delete operation with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - id: The ID of the deleted deployment
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintDeploymentDeleteSuccess(id string) error {
	response := DeploymentDeleteResponseWrapper{
		Status: "success",
		Error:  "",
		ID:     id,
	}
	return printJSON(response)
}

// MemberResponseWrapper wraps member operation output with consistent status and error fields.
// Used for add-members and remove-members operations.
type MemberResponseWrapper struct {
	Status string      `json:"status"`
	Error  string      `json:"error"`
	Result interface{} `json:"result,omitempty"`
}

// PrintMemberSuccess outputs successful member operation data wrapped with status and error fields.
// Uses custom JSON marshaling to preserve field order.
//
// Parameters:
//   - result: The member operation result to wrap and print
//
// Returns:
//   - Error from printJSON (typically nil)
func PrintMemberSuccess(result interface{}) error {
	response := MemberResponseWrapper{
		Status: "success",
		Error:  "",
		Result: result,
	}
	return printJSON(response)
}
