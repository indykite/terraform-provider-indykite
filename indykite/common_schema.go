// Copyright (c) 2022 IndyKite
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package indykite

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const (
	nameKey               = "name"
	displayNameKey        = "display_name"
	descriptionKey        = "description"
	locationKey           = "location"
	projectIDKey          = "project_id"
	customerIDKey         = "customer_id"
	appSpaceIDKey         = "app_space_id"
	applicationIDKey      = "application_id"
	appAgentIDKey         = "app_agent_id"
	createTimeKey         = "create_time"
	updateTimeKey         = "update_time"
	deletionProtectionKey = "deletion_protection"
	createdByKey          = "created_by"
	updatedByKey          = "updated_by"
	ikgStatusKey          = "ikg_status"
	appSpaceErrorKey      = "error"
	appSpaceErrorCodeKey  = "code"
	appSpaceErrorMsgKey   = "message"
	filterKey             = "filter"
	regionKey             = "region"
	apiPermissionsKey     = "api_permissions"
	ikgSizeKey            = "ikg_size"
	ikgSchemaVersionKey   = "ikg_schema_version"
	replicaRegionKey      = "replica_region"
	dbConnectionKey       = "db_connection"
	dbURLKey              = "url"
	dbUsernameKey         = "username"
	dbPasswordKey         = "password"
	dbNameKey             = "name"
	dbCompositeDBNameKey  = "composite_db_name"
	dbAliasMappingKey     = "alias_mapping"
)

const (
	locationDescription      = `Identifier of Location, where to create resource. Deprecated, use project_id instead`
	projectIDDescription     = `Identifier of Project, where to create resource`
	locationDeprecation      = `Use project_id instead.`
	customerIDDescription    = `Identifier of Customer`
	appSpaceIDDescription    = `Identifier of Application Space`
	applicationIDDescription = `Identifier of Application`
	appAgentIDDescription    = `Identifier of Application Agent`

	nameDescription = `Unique client assigned immutable identifier. Can not be updated without creating a new resource.`
)

func regionSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
		ForceNew: true,
		Description: `Region where the application space is located.
		Valid values are defined by the environment, see IndyKite documentation for available regions.`,
	}
}

func ikgSizeSchema() *schema.Schema {
	return &schema.Schema{
		Type: schema.TypeString,
		// Computed: when omitted, the API applies the default size of the environment.
		Optional: true,
		Computed: true,
		ForceNew: true,
		Description: `IKG size that will be allocated, which corresponds also to number of CPU nodes.
		When omitted, the default size of the environment is used.
		Valid values are defined by the environment, see IndyKite documentation for available sizes.`,
	}
}

func ikgSizeComputedSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
		Description: `IKG size that will be allocated, which corresponds also to number of CPU nodes.
		Valid values are defined by the environment, see IndyKite documentation for available sizes.`,
	}
}

func ikgSchemaVersionSchema() *schema.Schema {
	return &schema.Schema{
		Type: schema.TypeString,
		// Computed: when omitted, the API applies the default version v1.
		Optional: true,
		Computed: true,
		ForceNew: true,
		// v2 is defined by the API but the platform refuses it on create
		// ("unsupported ikg_schema_version: only V1 can be set"), so it is refused here at plan time.
		ValidateFunc: validation.StringInSlice([]string{"v1"}, false),
		Description: `Schema version of the IKG. Defaults to v1 when omitted.
		It cannot be changed after the application space is created. v1 is currently the only supported value.`,
	}
}

func ikgSchemaVersionComputedSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: `Schema version of the IKG.`,
	}
}

func replicaRegionSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeString,
		Optional: true,
		ForceNew: true,
		Description: `Replica region specifies where the replica IKG is created.
		Replica must be a different region than the master, but also on the same geographical continent.
		Valid values are defined by the environment, see IndyKite documentation for available regions.`,
	}
}

func convertToOptional(in *schema.Schema) *schema.Schema {
	in.Required = false
	in.Optional = true
	return in
}

// setOptionalComputed turns a resource input into a data source output that existing configurations
// may still set.
func setOptionalComputed(in *schema.Schema) *schema.Schema {
	in = convertToOptional(in)
	in.Computed = true
	return in
}

func keysWithoutCurrent(currentKey string, allKeys []string) []string {
	newKeys := make([]string, 0, len(allKeys)-1)
	for _, k := range allKeys {
		if k != currentKey {
			newKeys = append(newKeys, k)
		}
	}
	return newKeys
}

func setExactlyOneOf(base *schema.Schema, currentKey string, oneOfKeys []string) *schema.Schema {
	base = convertToOptional(base)
	base.ConflictsWith = keysWithoutCurrent(currentKey, oneOfKeys)
	base.ExactlyOneOf = oneOfKeys
	return base
}

func setRequiredWith(base *schema.Schema, requiredWith ...string) *schema.Schema {
	base = convertToOptional(base)
	base.RequiredWith = requiredWith
	return base
}

func setComputed(base *schema.Schema) *schema.Schema {
	// required and optional must be false when compute to true, otherwise the change in TF files is allowed
	base.Required = false
	base.Optional = false
	base.Computed = true
	base.ForceNew = false
	base.ValidateDiagFunc = nil
	base.ValidateFunc = nil
	base.DiffSuppressFunc = nil
	base.MinItems = 0
	return base
}

func createTimeSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: `Timestamp when the Resource was created. Assigned by the server. A timestamp in RFC3339 UTC "Zulu" format, accurate to nanoseconds. Example: "2014-10-02T15:01:23.045123456Z".`,
	}
}

func updateTimeSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: `Timestamp when the Resource was last updated. Assigned by the server. A timestamp in RFC3339 UTC "Zulu" format, accurate to nanoseconds. Example: "2014-10-02T15:01:23.045123456Z".`,
	}
}

func displayNameSchema() *schema.Schema {
	return &schema.Schema{
		Type:             schema.TypeString,
		Optional:         true,
		DiffSuppressFunc: DisplayNameDiffSuppress,
		ValidateFunc:     validateOptionalTextLength(254),
		Description: `The display name for the instance, between 2 and 254 characters. ` +
			`Can be updated without creating a new resource.`,
	}
}

func descriptionSchema() *schema.Schema {
	return &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: validateOptionalTextLength(65000),
		Description:  `Your own description of the resource, between 2 and 65000 characters.`,
	}
}

func nameSchema() *schema.Schema {
	return &schema.Schema{
		Type:             schema.TypeString,
		ValidateDiagFunc: ValidateName,
		Required:         true,
		Description:      nameDescription,
	}
}

func baseIDSchema(description string) *schema.Schema {
	return &schema.Schema{
		Type:             schema.TypeString,
		ValidateDiagFunc: ValidateGID,
		Required:         true,
		Description:      description,
	}
}

func exactNameFilterSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Required:    true,
		MinItems:    1,
		Description: `Filter resources based on given names. Using 'exact name match' strategy to find entries.`,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateDiagFunc: ValidateName},
	}
}

func apiPermissionsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Required: true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
			ValidateFunc: validation.StringInSlice([]string{
				"Audit", "Authorization", "Capture", "ContXIQ", "EntityMatching", "ReadAuthZConfigs", "ReadDataSchema",
			}, false),
		},
		Description: `List of API permissions for the agent: Audit, Authorization, Capture, ContXIQ, ` +
			`EntityMatching, ReadAuthZConfigs and ReadDataSchema. Audit grants read access to the tamper-proof ` +
			`audit log API (/audit/v1/logs, /audit/v1/manifests and /audit/v1/checkpoints). ` +
			`The former IKGRead permission was retired by the platform ` +
			`and is no longer accepted; remove it from existing configurations.`,
	}
}

func dbConnectionSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		MaxItems:    1,
		Optional:    true,
		Description: "DBConnection",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				dbURLKey: {
					Type:         schema.TypeString,
					Required:     true,
					Description:  "Connection URL for the database",
					ValidateFunc: validation.StringIsNotEmpty,
				},
				dbUsernameKey: {
					Type:         schema.TypeString,
					Required:     true,
					Description:  "Username for database authentication",
					ValidateFunc: validation.StringIsNotEmpty,
				},
				dbPasswordKey: {
					Type:         schema.TypeString,
					Required:     true,
					Sensitive:    true,
					Description:  "Password for database authentication",
					ValidateFunc: validation.StringIsNotEmpty,
				},
				dbNameKey: {
					Type:        schema.TypeString,
					Optional:    true,
					Description: "Optional database name",
				},
				dbCompositeDBNameKey: {
					Type:     schema.TypeString,
					Optional: true,
					Description: "Optional Neo4j composite database name. " +
						"When set, the IKG is federated across the constituent databases " +
						"listed in alias_mapping; omit it for a regular single-database IKG. " +
						"Must be set together with alias_mapping.",
					RequiredWith: []string{dbConnectionKey + ".0." + dbAliasMappingKey},
					ValidateFunc: validation.StringIsNotEmpty,
				},
				dbAliasMappingKey: {
					Type:     schema.TypeString,
					Optional: true,
					Description: "Optional URL-query-encoded mapping from logical location to " +
						"constituent database alias, e.g. 'global=db1&east=db2&west=db3'. " +
						"Locations used in capture requests must resolve through this mapping. " +
						"Must contain the 'global' location and must not use the reserved '__default' name. " +
						"Must be set together with composite_db_name.",
					RequiredWith: []string{dbConnectionKey + ".0." + dbCompositeDBNameKey},
					ValidateFunc: validateAliasMapping,
				},
			},
		},
	}
}

const (
	// aliasMappingGlobalName is the location that must always be present in alias_mapping.
	aliasMappingGlobalName = "global"
	// aliasMappingDefaultName is reserved by the backend for nodes without an explicit location.
	aliasMappingDefaultName = "__default"
)

// validateAliasMapping checks the value is a URL-query-encoded location→alias map,
// mirroring how the backend parses it (url.ParseQuery), with non-empty keys and values.
// A missing "global" location or the reserved "__default" location only produce warnings:
// the backend rejects them on write, but configurations created before it did must still plan.
func validateAliasMapping(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %q to be string", k)}
	}
	if v == "" {
		return nil, []error{fmt.Errorf("%q must not be empty", k)}
	}
	values, err := url.ParseQuery(v)
	if err != nil {
		return nil, []error{fmt.Errorf(
			"%q must be a URL-query-encoded map like 'location1=alias1&location2=alias2': %w", k, err)}
	}
	var warnings []string
	if _, ok := values[aliasMappingDefaultName]; ok {
		warnings = append(warnings, fmt.Sprintf(
			"%q should not contain reserved location %q, the API rejects it when db_connection is updated",
			k, aliasMappingDefaultName))
	}
	if _, ok := values[aliasMappingGlobalName]; !ok {
		warnings = append(warnings, fmt.Sprintf(
			"%q should contain location %q, the API rejects it when db_connection is updated",
			k, aliasMappingGlobalName))
	}
	var errs []error
	for location, aliases := range values {
		if strings.TrimSpace(location) == "" {
			errs = append(errs, fmt.Errorf("%q contains an entry with empty location", k))
			continue
		}
		// url.ParseQuery collects repeated keys into a slice; a location→alias
		// map must bind each location to exactly one alias.
		if len(aliases) > 1 {
			errs = append(errs, fmt.Errorf(
				"%q contains location %q more than once; each location must map to exactly one alias", k, location))
			continue
		}
		for _, alias := range aliases {
			if strings.TrimSpace(alias) == "" {
				errs = append(errs, fmt.Errorf("%q is missing an alias for location %q", k, location))
			}
		}
	}
	return warnings, errs
}

func dbConnectionComputedSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Computed:    true,
		Description: "DBConnection",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				dbURLKey: {
					Type:        schema.TypeString,
					Computed:    true,
					Description: "Connection URL for the database",
				},
				dbUsernameKey: {
					Type:        schema.TypeString,
					Computed:    true,
					Description: "Username for database authentication",
				},
				dbPasswordKey: {
					Type:        schema.TypeString,
					Computed:    true,
					Sensitive:   true,
					Description: "Password for database authentication",
				},
				dbNameKey: {
					Type:        schema.TypeString,
					Computed:    true,
					Description: "Optional database name",
				},
				dbCompositeDBNameKey: {
					Type:     schema.TypeString,
					Computed: true,
					Description: "Optional Neo4j composite database name; " +
						"empty means a regular single-database IKG.",
				},
				dbAliasMappingKey: {
					Type:     schema.TypeString,
					Computed: true,
					Description: "Optional URL-query-encoded mapping from logical location to " +
						"constituent database alias, e.g. 'global=db1&east=db2&west=db3'.",
				},
			},
		},
	}
}

// locationSchema is the deprecated alias of project_id: exactly one of them must be set,
// and both are computed so that switching from one to the other does not produce a diff.
func locationSchema() *schema.Schema {
	base := baseIDSchema(locationDescription)
	base.Required = false
	base.Optional = true
	base.Computed = true
	base.Deprecated = locationDeprecation
	base.ExactlyOneOf = []string{locationKey, projectIDKey}
	return base
}

func projectIDSchema() *schema.Schema {
	base := baseIDSchema(projectIDDescription)
	base.Required = false
	base.Optional = true
	base.Computed = true
	base.ExactlyOneOf = []string{locationKey, projectIDKey}
	return base
}

// projectIDFromData returns project_id, or the deprecated location when project_id is not set.
func projectIDFromData(data *schema.ResourceData) string {
	if v, _ := data.Get(projectIDKey).(string); v != "" {
		return v
	}
	v, _ := data.Get(locationKey).(string)
	return v
}

// setProjectIDData stores the parent of a configuration in both project_id and the deprecated location.
func setProjectIDData(d *diag.Diagnostics, data *schema.ResourceData, appSpaceID, customerID string) {
	parentID := appSpaceID
	if parentID == "" {
		parentID = customerID
	}
	if parentID == "" {
		return
	}
	setData(d, data, projectIDKey, parentID)
	setData(d, data, locationKey, parentID)
}

func customerIDSchema() *schema.Schema {
	return baseIDSchema(customerIDDescription)
}

func appSpaceIDSchema() *schema.Schema {
	return baseIDSchema(appSpaceIDDescription)
}

func applicationIDSchema() *schema.Schema {
	return baseIDSchema(applicationIDDescription)
}

func appAgentIDSchema() *schema.Schema {
	return baseIDSchema(appAgentIDDescription)
}

func deletionProtectionSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     true,
		Description: `Whether or not to allow Terraform to destroy the instance. Unless this field is set to false in Terraform state, a terraform destroy or terraform apply that would delete the instance will fail.`,
	}
}

func createdBySchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Identifier of the user who created the resource",
	}
}

func updatedBySchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Identifier of the user who last updated the resource",
	}
}

func ikgStatusSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Status of the Identity Knowledge Graph",
	}
}

func appSpaceErrorSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Computed: true,
		Description: "Reason why the application space failed to be set up or updated, as reported by the API. " +
			"Empty when there is no error. When the Identity Knowledge Graph is active, the last update " +
			"failed and the application space still uses the previous database.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				appSpaceErrorCodeKey: {
					Type:     schema.TypeInt,
					Computed: true,
					Description: "Code that identifies the error: " +
						"`1` unable to finish the database setup, " +
						"`2` unable to connect to the database, " +
						"`3` the database is already linked to another application space, " +
						"`4` the database does not exist, " +
						"`5` the database does not meet the minimum requirements, " +
						"`6` unable to create the database, " +
						"`7` the database took too long to become ready.",
				},
				appSpaceErrorMsgKey: {
					Type:        schema.TypeString,
					Computed:    true,
					Description: "Description of the error.",
				},
			},
		},
	}
}

// flattenAppSpaceError converts the error of an application space into the value of the error
// attribute: an empty list when there is no error.
func flattenAppSpaceError(apsErr *ApplicationSpaceError) []map[string]any {
	if apsErr == nil {
		return []map[string]any{}
	}
	return []map[string]any{{
		appSpaceErrorCodeKey: apsErr.Code,
		appSpaceErrorMsgKey:  apsErr.Message,
	}}
}
