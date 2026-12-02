// Copyright (c) 2025 IndyKite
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
	"encoding/json"
	"time"
)

// Common structures

// ListResponse is the generic wrapper returned by all Config API list endpoints.
type ListResponse[T any] struct {
	Data []T `json:"data"`
}

// BaseResponse contains common fields in all responses.
type BaseResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Etag        string    `json:"etag,omitempty"`
}

// Application structures

// CreateApplicationRequest represents the request to create an application.
type CreateApplicationRequest struct {
	ProjectID   string `json:"project_id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
}

// ApplicationResponse represents an application resource.
type ApplicationResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CustomerID  string    `json:"organization_id"`
	AppSpaceID  string    `json:"project_id"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Etag        string    `json:"etag,omitempty"`
}

// UpdateApplicationRequest represents the request to update an application.
type UpdateApplicationRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// Application Space structures

// DBConnection represents database connection information.
type DBConnection struct {
	URL      string `json:"url,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Name     string `json:"name,omitempty"`
	// CompositeDBName is the Neo4j composite database name; empty means a regular single-DB IKG.
	CompositeDBName string `json:"composite_db_name,omitempty"`
	// AliasMapping is a URL-query-encoded map from logical location to constituent
	// database alias, e.g. "global=db1&east=db2&west=db3".
	AliasMapping string `json:"alias_mapping,omitempty"`
}

// CreateApplicationSpaceRequest represents the request to create an application space.
type CreateApplicationSpaceRequest struct {
	DBConnection     *DBConnection `json:"db_connection,omitempty"`
	CustomerID       string        `json:"organization_id"`
	Name             string        `json:"name"`
	DisplayName      string        `json:"display_name,omitempty"`
	Description      string        `json:"description,omitempty"`
	Region           string        `json:"region,omitempty"`
	IKGSize          string        `json:"ikg_size,omitempty"`
	IKGSchemaVersion string        `json:"ikg_schema_version,omitempty"`
	ReplicaRegion    string        `json:"replica_region,omitempty"`
}

// ApplicationSpaceResponse represents an application space resource.
type ApplicationSpaceResponse struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	DisplayName      string        `json:"display_name,omitempty"`
	Description      string        `json:"description,omitempty"`
	CustomerID       string        `json:"organization_id"`
	Region           string        `json:"region,omitempty"`
	IKGSize          string        `json:"ikg_size,omitempty"`
	IKGSchemaVersion string        `json:"ikg_schema_version,omitempty"`
	ReplicaRegion    string        `json:"replica_region,omitempty"`
	IKGStatus        string        `json:"ikg_status,omitempty"`
	DBConnection     *DBConnection `json:"db_connection,omitempty"`
	// Error is set when the application space failed to be set up or updated, nil otherwise.
	Error      *ApplicationSpaceError `json:"error,omitempty"`
	CreateTime time.Time              `json:"create_time"`
	UpdateTime time.Time              `json:"update_time"`
	Etag       string                 `json:"etag,omitempty"`
}

// ApplicationSpaceError is the reason why an application space failed to be set up or updated.
type ApplicationSpaceError struct {
	// Message describes the error to the user.
	Message string `json:"message"`
	// Code identifies the error. A code never changes its meaning.
	Code int `json:"code"`
}

// UpdateApplicationSpaceRequest represents the request to update an application space.
type UpdateApplicationSpaceRequest struct {
	DisplayName  *string       `json:"display_name,omitempty"`
	Description  *string       `json:"description,omitempty"`
	DBConnection *DBConnection `json:"db_connection,omitempty"`
}

// Application Agent structures

// CreateApplicationAgentRequest represents the request to create an application agent.
type CreateApplicationAgentRequest struct {
	ApplicationID  string   `json:"application_id"`
	Name           string   `json:"name"`
	DisplayName    string   `json:"display_name,omitempty"`
	Description    string   `json:"description,omitempty"`
	APIPermissions []string `json:"api_permissions,omitempty"`
}

// ApplicationAgentResponse represents an application agent resource.
type ApplicationAgentResponse struct {
	CreateTime     time.Time `json:"create_time"`
	UpdateTime     time.Time `json:"update_time"`
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name,omitempty"`
	Description    string    `json:"description,omitempty"`
	CustomerID     string    `json:"organization_id"`
	AppSpaceID     string    `json:"project_id"`
	ApplicationID  string    `json:"application_id"`
	Etag           string    `json:"etag,omitempty"`
	APIPermissions []string  `json:"api_permissions,omitempty"`
}

// UpdateApplicationAgentRequest represents the request to update an application agent.
type UpdateApplicationAgentRequest struct {
	DisplayName    *string  `json:"display_name,omitempty"`
	Description    *string  `json:"description,omitempty"`
	APIPermissions []string `json:"api_permissions,omitempty"`
}

// Application Agent Credential structures

// CreateApplicationAgentCredentialRequest represents the request to create an application agent credential.
type CreateApplicationAgentCredentialRequest struct {
	ApplicationAgentID string `json:"application_agent_id"`
	DisplayName        string `json:"display_name,omitempty"`
	ExpireTime         string `json:"expire_time,omitempty"`
	DefaultTenantID    string `json:"default_tenant_id,omitempty"` // For backward compatibility with SDK
}

// ApplicationAgentCredentialResponse represents an application agent credential resource.
type ApplicationAgentCredentialResponse struct {
	CreateTime         time.Time       `json:"create_time"`
	ExpireTime         time.Time       `json:"expire_time,omitempty"`
	ID                 string          `json:"id"`
	Kid                string          `json:"kid"`
	DisplayName        string          `json:"display_name,omitempty"`
	CustomerID         string          `json:"organization_id"`
	AppSpaceID         string          `json:"project_id"`
	ApplicationID      string          `json:"application_id"`
	ApplicationAgentID string          `json:"application_agent_id"`
	DefaultTenantID    string          `json:"default_tenant_id,omitempty"`
	CreatedBy          string          `json:"created_by,omitempty"`
	AgentConfig        json.RawMessage `json:"application_agent_config,omitempty"`
}

// Authorization Policy structures

// CreateAuthorizationPolicyRequest represents the request to create an authorization policy.
type CreateAuthorizationPolicyRequest struct {
	ProjectID   string   `json:"project_id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	Description string   `json:"description,omitempty"`
	Policy      string   `json:"policy"`
	Status      string   `json:"status"`
	Tags        []string `json:"tags,omitempty"`
}

// AuthorizationPolicyResponse represents an authorization policy resource.
type AuthorizationPolicyResponse struct {
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CustomerID  string    `json:"organization_id"`
	AppSpaceID  string    `json:"project_id,omitempty"`
	Policy      string    `json:"policy"`
	Status      string    `json:"status"`
	Etag        string    `json:"etag,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
}

// UpdateAuthorizationPolicyRequest represents the request to update an authorization policy.
type UpdateAuthorizationPolicyRequest struct {
	DisplayName *string  `json:"display_name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Policy      *string  `json:"policy,omitempty"`
	Status      *string  `json:"status,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// Token Introspect structures

// TokenIntrospectJWT represents JWT token matcher configuration.
type TokenIntrospectJWT struct {
	Issuer   string `json:"issuer"`
	Audience string `json:"audience"`
}

// TokenIntrospectOpaque represents opaque token matcher configuration.
type TokenIntrospectOpaque struct {
	Hint string `json:"hint"`
}

// TokenIntrospectOffline represents offline validation configuration.
type TokenIntrospectOffline struct {
	Discovery  string   `json:"discovery,omitempty"`
	PublicJWKs []string `json:"public_jwks,omitempty"`
}

// TokenIntrospectOnline represents online validation configuration.
type TokenIntrospectOnline struct {
	UserinfoEndpoint string `json:"userinfo_endpoint,omitempty"`
	CacheTTL         int    `json:"cache_ttl,omitempty"` // In seconds
}

// TokenIntrospectOnlineOAuth2 represents RFC 7662 token introspection validation configuration.
type TokenIntrospectOnlineOAuth2 struct {
	SecretBasic           *TokenIntrospectSecretBasic `json:"secret_basic,omitempty"`
	IntrospectionEndpoint string                      `json:"introspection_endpoint"`
	CacheTTL              int                         `json:"cache_ttl,omitempty"` // In seconds
}

// TokenIntrospectSecretBasic represents HTTP Basic client authentication at the introspection endpoint.
// ClientSecret is write-only and never returned by the API.
type TokenIntrospectSecretBasic struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
}

// TokenIntrospectClaim represents a claim mapping configuration.
type TokenIntrospectClaim struct {
	Selector string `json:"selector"`
}

// CreateTokenIntrospectRequest represents the request to create a token introspect configuration.
type CreateTokenIntrospectRequest struct {
	ProjectID     string                           `json:"project_id"`
	Name          string                           `json:"name"`
	DisplayName   string                           `json:"display_name,omitempty"`
	Description   string                           `json:"description,omitempty"`
	JWT           *TokenIntrospectJWT              `json:"jwt_matcher,omitempty"`
	Opaque        *TokenIntrospectOpaque           `json:"opaque_matcher,omitempty"`
	Offline       *TokenIntrospectOffline          `json:"offline_validation,omitempty"`
	Online        *TokenIntrospectOnline           `json:"online_validation,omitempty"`
	OnlineOAuth2  *TokenIntrospectOnlineOAuth2     `json:"online_oauth2_validation,omitempty"`
	ClaimsMapping map[string]*TokenIntrospectClaim `json:"claims_mapping,omitempty"`
	SubClaim      *TokenIntrospectClaim            `json:"sub_claim,omitempty"`
	// IKGNodeType is required with IKG schema v1 and ignored with v2.
	IKGNodeType string `json:"ikg_node_type,omitempty"`
	// IDKey and Label are required with IKG schema v2 and ignored with v1.
	IDKey         string `json:"id_key,omitempty"`
	Label         string `json:"label,omitempty"`
	PerformUpsert bool   `json:"perform_upsert"`
}

// TokenIntrospectResponse represents a token introspect configuration resource.
type TokenIntrospectResponse struct {
	ClaimsMapping map[string]*TokenIntrospectClaim `json:"claims_mapping,omitempty"`
	JWT           *TokenIntrospectJWT              `json:"jwt_matcher,omitempty"`
	Opaque        *TokenIntrospectOpaque           `json:"opaque_matcher,omitempty"`
	Offline       *TokenIntrospectOffline          `json:"offline_validation,omitempty"`
	Online        *TokenIntrospectOnline           `json:"online_validation,omitempty"`
	OnlineOAuth2  *TokenIntrospectOnlineOAuth2     `json:"online_oauth2_validation,omitempty"`
	SubClaim      *TokenIntrospectClaim            `json:"sub_claim,omitempty"`
	CreateTime    time.Time                        `json:"create_time"`
	UpdateTime    time.Time                        `json:"update_time"`
	CreatedBy     string                           `json:"created_by"`
	UpdatedBy     string                           `json:"updated_by"`
	ID            string                           `json:"id"`
	Name          string                           `json:"name"`
	DisplayName   string                           `json:"display_name,omitempty"`
	Description   string                           `json:"description,omitempty"`
	CustomerID    string                           `json:"organization_id"`
	AppSpaceID    string                           `json:"project_id,omitempty"`
	IKGNodeType   string                           `json:"ikg_node_type"`
	IDKey         string                           `json:"id_key,omitempty"`
	Label         string                           `json:"label,omitempty"`
	Etag          string                           `json:"etag,omitempty"`
	PerformUpsert bool                             `json:"perform_upsert"`
}

// UpdateTokenIntrospectRequest represents the request to update a token introspect configuration.
type UpdateTokenIntrospectRequest struct {
	DisplayName   *string                          `json:"display_name,omitempty"`
	Description   *string                          `json:"description,omitempty"`
	JWT           *TokenIntrospectJWT              `json:"jwt_matcher,omitempty"`
	Opaque        *TokenIntrospectOpaque           `json:"opaque_matcher,omitempty"`
	Offline       *TokenIntrospectOffline          `json:"offline_validation,omitempty"`
	Online        *TokenIntrospectOnline           `json:"online_validation,omitempty"`
	OnlineOAuth2  *TokenIntrospectOnlineOAuth2     `json:"online_oauth2_validation,omitempty"`
	ClaimsMapping map[string]*TokenIntrospectClaim `json:"claims_mapping,omitempty"`
	SubClaim      *TokenIntrospectClaim            `json:"sub_claim,omitempty"`
	IKGNodeType   string                           `json:"ikg_node_type,omitempty"`
	IDKey         string                           `json:"id_key,omitempty"`
	Label         string                           `json:"label,omitempty"`
	PerformUpsert bool                             `json:"perform_upsert"`
}

// External Data Resolver structures

// ExternalDataResolverHeader represents a header in external data resolver configuration.
type ExternalDataResolverHeader struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

// CreateExternalDataResolverRequest represents the request to create an external data resolver.
type CreateExternalDataResolverRequest struct {
	ProjectID        string         `json:"project_id"`
	Name             string         `json:"name"`
	DisplayName      string         `json:"display_name,omitempty"`
	Description      string         `json:"description,omitempty"`
	URL              string         `json:"url"`
	Method           string         `json:"method"`
	Headers          map[string]any `json:"headers,omitempty"`
	RequestType      string         `json:"request_content_type"`
	RequestPayload   string         `json:"request_payload,omitempty"`
	ResponseType     string         `json:"response_content_type"`
	ResponseSelector string         `json:"response_selector"`
}

// ExternalDataResolverResponse represents an external data resolver resource.
type ExternalDataResolverResponse struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	DisplayName      string         `json:"display_name,omitempty"`
	Description      string         `json:"description,omitempty"`
	CustomerID       string         `json:"organization_id"`
	AppSpaceID       string         `json:"project_id,omitempty"`
	URL              string         `json:"url"`
	Method           string         `json:"method"`
	Headers          map[string]any `json:"headers,omitempty"`
	RequestType      string         `json:"request_content_type"`
	RequestPayload   string         `json:"request_payload,omitempty"`
	ResponseType     string         `json:"response_content_type"`
	ResponseSelector string         `json:"response_selector"`
	CreateTime       time.Time      `json:"create_time"`
	UpdateTime       time.Time      `json:"update_time"`
	Etag             string         `json:"etag,omitempty"`
}

// UpdateExternalDataResolverRequest represents the request to update an external data resolver.
type UpdateExternalDataResolverRequest struct {
	DisplayName      *string        `json:"display_name,omitempty"`
	Description      *string        `json:"description,omitempty"`
	URL              string         `json:"url"`
	Method           string         `json:"method"`
	Headers          map[string]any `json:"headers,omitempty"`
	RequestType      string         `json:"request_content_type"`
	RequestPayload   *string        `json:"request_payload,omitempty"`
	ResponseType     string         `json:"response_content_type"`
	ResponseSelector string         `json:"response_selector"`
}

// Entity Matching Pipeline structures

// EntityMatchingNodeFilter represents node filter configuration.
type EntityMatchingNodeFilter struct {
	SourceNodeTypes []string `json:"source_node_types"`
	TargetNodeTypes []string `json:"target_node_types"`
}

// CreateEntityMatchingPipelineRequest represents the request to create an entity matching pipeline.
type CreateEntityMatchingPipelineRequest struct {
	NodeFilter            *EntityMatchingNodeFilter `json:"node_filter"`
	ProjectID             string                    `json:"project_id"`
	Name                  string                    `json:"name"`
	DisplayName           string                    `json:"display_name,omitempty"`
	Description           string                    `json:"description,omitempty"`
	RerunInterval         string                    `json:"rerun_interval,omitempty"`
	SimilarityScoreCutoff float32                   `json:"similarity_score_cutoff"`
}

// EntityMatchingPipelineResponse represents an entity matching pipeline resource.
type EntityMatchingPipelineResponse struct {
	CreateTime    time.Time                 `json:"create_time"`
	UpdateTime    time.Time                 `json:"update_time"`
	NodeFilter    *EntityMatchingNodeFilter `json:"node_filter"`
	ID            string                    `json:"id"`
	Name          string                    `json:"name"`
	DisplayName   string                    `json:"display_name,omitempty"`
	Description   string                    `json:"description,omitempty"`
	CustomerID    string                    `json:"organization_id"`
	AppSpaceID    string                    `json:"project_id,omitempty"`
	RerunInterval string                    `json:"rerun_interval,omitempty"`
	Etag          string                    `json:"etag,omitempty"`
	// Status of the last run, set by the API.
	PropertyMappingStatus  string                          `json:"property_mapping_status,omitempty"`
	PropertyMappingMessage string                          `json:"property_mapping_message,omitempty"`
	EntityMatchingStatus   string                          `json:"entity_matching_status,omitempty"`
	EntityMatchingMessage  string                          `json:"entity_matching_message,omitempty"`
	LastRunTime            string                          `json:"last_run_time,omitempty"`
	ReportURL              string                          `json:"report_url,omitempty"`
	ReportType             string                          `json:"report_type,omitempty"`
	PropertyMappings       []EntityMatchingPropertyMapping `json:"property_mappings,omitempty"`
	MatchedEntities        int64                           `json:"matched_entities,omitempty"`
	SimilarityScoreCutoff  float32                         `json:"similarity_score_cutoff,omitempty"`
}

// EntityMatchingPropertyMapping is a rule the pipeline uses to match source nodes with target nodes.
type EntityMatchingPropertyMapping struct {
	SourceNodeType        string  `json:"source_node_type"`
	SourceNodeProperty    string  `json:"source_node_property"`
	TargetNodeType        string  `json:"target_node_type"`
	TargetNodeProperty    string  `json:"target_node_property"`
	SimilarityScoreCutoff float32 `json:"similarity_score_cutoff"`
}

// UpdateEntityMatchingPipelineRequest represents the request to update an entity matching pipeline.
type UpdateEntityMatchingPipelineRequest struct {
	DisplayName           *string `json:"display_name,omitempty"`
	Description           *string `json:"description,omitempty"`
	RerunInterval         *string `json:"rerun_interval,omitempty"`
	SimilarityScoreCutoff float32 `json:"similarity_score_cutoff"`
}

// Knowledge Query structures

// CreateKnowledgeQueryRequest represents the request to create a knowledge query.
type CreateKnowledgeQueryRequest struct {
	ProjectID   string `json:"project_id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
	Query       string `json:"query"`
	Status      string `json:"status"`
	PolicyID    string `json:"policy_id"`
}

// KnowledgeQueryResponse represents a knowledge query resource.
type KnowledgeQueryResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CustomerID  string    `json:"organization_id"`
	AppSpaceID  string    `json:"project_id,omitempty"`
	Query       string    `json:"query"`
	Status      string    `json:"status"`
	PolicyID    string    `json:"policy_id"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Etag        string    `json:"etag,omitempty"`
}

// UpdateKnowledgeQueryRequest represents the request to update a knowledge query.
type UpdateKnowledgeQueryRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
	Query       string  `json:"query"`
	Status      string  `json:"status"`
	PolicyID    string  `json:"policy_id"`
}

// Trust Score Profile structures

// TrustScoreDimension represents a trust score dimension configuration.
type TrustScoreDimension struct {
	Name   string  `json:"name"`
	Weight float32 `json:"weight"`
}

// CreateTrustScoreProfileRequest represents the request to create a trust score profile.
type CreateTrustScoreProfileRequest struct {
	ProjectID          string                 `json:"project_id"`
	Name               string                 `json:"name"`
	DisplayName        string                 `json:"display_name,omitempty"`
	Description        string                 `json:"description,omitempty"`
	NodeClassification string                 `json:"node_classification"`
	Schedule           string                 `json:"schedule"`
	Dimensions         []*TrustScoreDimension `json:"dimensions"`
}

// TrustScoreProfileResponse represents a trust score profile resource.
type TrustScoreProfileResponse struct {
	CreateTime         time.Time `json:"create_time"`
	UpdateTime         time.Time `json:"update_time"`
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	DisplayName        string    `json:"display_name,omitempty"`
	Description        string    `json:"description,omitempty"`
	CustomerID         string    `json:"organization_id"`
	AppSpaceID         string    `json:"project_id,omitempty"`
	NodeClassification string    `json:"node_classification"`
	Schedule           string    `json:"schedule"`
	Etag               string    `json:"etag,omitempty"`
	// Last run of the profile, set by the API.
	DimensionsExecutionTimes map[string]*TrustScoreExecutionWindow `json:"dimensions_execution_times,omitempty"`
	LastRunID                string                                `json:"last_run_id,omitempty"`
	LastRunStartTime         string                                `json:"last_run_start_time,omitempty"`
	LastRunEndTime           string                                `json:"last_run_end_time,omitempty"`
	Dimensions               []*TrustScoreDimension                `json:"dimensions"`
}

// TrustScoreExecutionWindow is when the calculation of a trust score dimension last ran.
type TrustScoreExecutionWindow struct {
	ExecutionStartTime string `json:"execution_start_time,omitempty"`
	ExecutionEndTime   string `json:"execution_end_time,omitempty"`
}

// UpdateTrustScoreProfileRequest represents the request to update a trust score profile.
type UpdateTrustScoreProfileRequest struct {
	DisplayName *string                `json:"display_name,omitempty"`
	Description *string                `json:"description,omitempty"`
	Schedule    string                 `json:"schedule"`
	Dimensions  []*TrustScoreDimension `json:"dimensions"`
}

// Config Node structures (generic for multiple resource types)

// CreateConfigNodeRequest represents the request to create a config node.
type CreateConfigNodeRequest struct {
	Config      any    `json:"config"`
	ProjectID   string `json:"project_id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
}

// ConfigNodeResponse represents a config node resource.
type ConfigNodeResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CustomerID  string    `json:"organization_id"`
	AppSpaceID  string    `json:"project_id,omitempty"`
	Config      any       `json:"config"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Etag        string    `json:"etag,omitempty"`
}

// UpdateConfigNodeRequest represents the request to update a config node.
type UpdateConfigNodeRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
	Config      any     `json:"config,omitempty"`
}

// Customer structures

// CustomerResponse represents a customer resource.
type CustomerResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name,omitempty"`
	Description string    `json:"description,omitempty"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Etag        string    `json:"etag,omitempty"`
}

// Event Sink structures

// CreateEventSinkRequest represents the request to create an event sink.
type CreateEventSinkRequest struct {
	ProjectID        string         `json:"project_id"`
	Name             string         `json:"name"`
	DisplayName      string         `json:"display_name,omitempty"`
	Description      string         `json:"description,omitempty"`
	Providers        map[string]any `json:"providers"`
	Routes           []any          `json:"routes"`
	IncludeCDCEvents bool           `json:"include_cdc_events"`
}

// EventSinkResponse represents an event sink resource.
type EventSinkResponse struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	DisplayName string         `json:"display_name,omitempty"`
	Description string         `json:"description,omitempty"`
	CustomerID  string         `json:"organization_id"`
	AppSpaceID  string         `json:"project_id,omitempty"`
	Etag        string         `json:"etag,omitempty"`
	Providers   map[string]any `json:"providers,omitempty"`
	// Config is the legacy nested envelope, read only when the top-level fields are absent.
	Config map[string]any `json:"config,omitempty"`
	// IncludeCDCEvents is a pointer to tell an omitted value apart from false.
	IncludeCDCEvents *bool     `json:"include_cdc_events,omitempty"`
	CreateTime       time.Time `json:"create_time"`
	UpdateTime       time.Time `json:"update_time"`
	Routes           []any     `json:"routes,omitempty"`
}

// UpdateEventSinkRequest represents the request to update an event sink.
type UpdateEventSinkRequest struct {
	DisplayName      *string        `json:"display_name,omitempty"`
	Description      *string        `json:"description,omitempty"`
	Providers        map[string]any `json:"providers"`
	Routes           []any          `json:"routes"`
	IncludeCDCEvents bool           `json:"include_cdc_events"`
}

// MCP Server structures

// CreateMCPServerRequest represents the request to create an MCP Server configuration.
type CreateMCPServerRequest struct {
	ProjectID         string   `json:"project_id"`
	Name              string   `json:"name"`
	DisplayName       string   `json:"display_name,omitempty"`
	Description       string   `json:"description,omitempty"`
	AppAgentID        string   `json:"app_agent_id"`
	TokenIntrospectID string   `json:"token_introspect_id"`
	ScopesSupported   []string `json:"scopes_supported"`
	Enabled           bool     `json:"enabled"`
}

// MCPServerResponse represents an MCP Server configuration resource.
type MCPServerResponse struct {
	CreateTime        time.Time `json:"create_time"`
	UpdateTime        time.Time `json:"update_time"`
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	DisplayName       string    `json:"display_name,omitempty"`
	Description       string    `json:"description,omitempty"`
	CustomerID        string    `json:"organization_id"`
	AppSpaceID        string    `json:"project_id,omitempty"`
	AppAgentID        string    `json:"app_agent_id"`
	TokenIntrospectID string    `json:"token_introspect_id"`
	CreatedBy         string    `json:"created_by,omitempty"`
	UpdatedBy         string    `json:"updated_by,omitempty"`
	Etag              string    `json:"etag,omitempty"`
	ScopesSupported   []string  `json:"scopes_supported"`
	Enabled           bool      `json:"enabled"`
}

// UpdateMCPServerRequest represents the request to update an MCP Server configuration.
type UpdateMCPServerRequest struct {
	DisplayName       *string  `json:"display_name,omitempty"`
	Description       *string  `json:"description,omitempty"`
	AppAgentID        string   `json:"app_agent_id"`
	TokenIntrospectID string   `json:"token_introspect_id"`
	ScopesSupported   []string `json:"scopes_supported"`
	Enabled           bool     `json:"enabled"`
}

// Audit Signing structures

// CreateAuditSigningRequest represents the request to create an Audit Signing configuration.
type CreateAuditSigningRequest struct {
	AuthParams  map[string]string `json:"auth_params,omitempty"`
	ProjectID   string            `json:"project_id"`
	Name        string            `json:"name"`
	DisplayName string            `json:"display_name,omitempty"`
	Description string            `json:"description,omitempty"`
	Provider    string            `json:"provider"`
	KeyResource string            `json:"key_resource,omitempty"`
	Kid         string            `json:"kid,omitempty"`
}

// AuditSigningResponse represents an Audit Signing configuration resource.
// AuthParams values are always masked (empty) by the API; only the keys are meaningful.
type AuditSigningResponse struct {
	CreateTime  time.Time         `json:"create_time"`
	UpdateTime  time.Time         `json:"update_time"`
	AuthParams  map[string]string `json:"auth_params,omitempty"`
	KeyResource *string           `json:"key_resource,omitempty"`
	Kid         *string           `json:"kid,omitempty"`
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	DisplayName string            `json:"display_name,omitempty"`
	Description string            `json:"description,omitempty"`
	CustomerID  string            `json:"organization_id"`
	AppSpaceID  string            `json:"project_id,omitempty"`
	Provider    string            `json:"provider,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	UpdatedBy   string            `json:"updated_by,omitempty"`
	Etag        string            `json:"etag,omitempty"`
}

// UpdateAuditSigningRequest represents the request to update an Audit Signing configuration.
type UpdateAuditSigningRequest struct {
	DisplayName *string           `json:"display_name,omitempty"`
	Description *string           `json:"description,omitempty"`
	AuthParams  map[string]string `json:"auth_params,omitempty"`
	Provider    string            `json:"provider"`
	KeyResource string            `json:"key_resource,omitempty"`
	Kid         string            `json:"kid,omitempty"`
}

// Service Account structures

// CreateServiceAccountRequest represents the request to create a service account.
type CreateServiceAccountRequest struct {
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name"`
	DisplayName    string `json:"display_name,omitempty"`
	Description    string `json:"description,omitempty"`
	Role           string `json:"role"`
}

// ServiceAccountResponse represents a service account resource.
type ServiceAccountResponse struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name,omitempty"`
	Description    string    `json:"description,omitempty"`
	OrganizationID string    `json:"organization_id"`
	Role           string    `json:"role"`
	CreateTime     time.Time `json:"create_time"`
	UpdateTime     time.Time `json:"update_time"`
	Etag           string    `json:"etag,omitempty"`
}

// UpdateServiceAccountRequest represents the request to update a service account.
type UpdateServiceAccountRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// Service Account Credential structures

// CreateServiceAccountCredentialRequest represents the request to create a service account credential.
type CreateServiceAccountCredentialRequest struct {
	ServiceAccountID string `json:"service_account_id"`
	DisplayName      string `json:"display_name,omitempty"`
	ExpireTime       string `json:"expire_time,omitempty"`
}

// ServiceAccountCredentialResponse represents a service account credential resource.
type ServiceAccountCredentialResponse struct {
	ID               string    `json:"id"`
	DisplayName      string    `json:"display_name,omitempty"`
	Kid              string    `json:"kid"`
	ServiceAccountID string    `json:"service_account_id"`
	OrganizationID   string    `json:"organization_id"`
	CreateTime       time.Time `json:"create_time"`
	ExpireTime       string    `json:"expire_time,omitempty"`
	// ServiceAccountConfig is returned only on create, as a JSON object.
	ServiceAccountConfig json.RawMessage `json:"service_account_config,omitempty"`
}
