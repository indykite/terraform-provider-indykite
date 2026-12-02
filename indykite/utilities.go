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
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"gopkg.in/yaml.v3"
)

var (
	nameCheck = regexp.MustCompile(`^[a-z]+[-a-z0-9]*[a-z0-9]+$`)

	// kafkaBrokerRegex matches a broker written as host:port and captures the port.
	kafkaBrokerRegex = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9.-]*[a-zA-Z0-9])?:([1-9][0-9]{0,4})$`)

	// TODO improve the regexp pattern.
	emailRegex = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$") //nolint:lll
)

// ValidateName is Terraform validation helper to verify value is valid name.
func ValidateName(i any, path cty.Path) diag.Diagnostics {
	var ret diag.Diagnostics
	v, ok := i.(string)
	if !ok {
		return append(ret, buildPluginErrorWithPath(
			fmt.Sprintf("validateName failed, expected string, got %T", i),
			path,
		))
	}
	if l := len(v); l < 2 || l > 63 {
		ret = append(ret, diag.Diagnostic{
			Severity:      diag.Error,
			Summary:       fmt.Sprintf("expected string value between 2 and 63 characters but received %d", l),
			AttributePath: path,
		})
	}
	if !nameCheck.MatchString(v) {
		ret = append(ret, diag.Diagnostic{
			Severity:      diag.Error,
			Summary:       "Invalid name",
			Detail:        "Value can have lowercase letters, digits, or hyphens. It must start with a lowercase letter and end with a letter or number.",
			AttributePath: path,
		})
	}
	return ret
}

// minOptionalTextLength is the minimum length of a non-empty display name or description.
const minOptionalTextLength = 2

// validateOptionalTextLength accepts an empty string, which clears the value on update, or a value
// between minOptionalTextLength and maxLen characters. The API counts characters, not bytes.
func validateOptionalTextLength(maxLen int) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		v, ok := i.(string)
		if !ok {
			return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
		}
		if n := utf8.RuneCountInString(v); v != "" && (n < minOptionalTextLength || n > maxLen) {
			return nil, []error{fmt.Errorf("expected %s to be empty or between %d and %d characters, got %d",
				k, minOptionalTextLength, maxLen, n)}
		}
		return nil, nil
	}
}

// validateCharLength checks that a string has between minLen and maxLen characters. Unlike
// validation.StringLenBetween it counts characters, not bytes, as the API does.
func validateCharLength(minLen, maxLen int) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		v, ok := i.(string)
		if !ok {
			return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
		}
		if n := utf8.RuneCountInString(v); n < minLen || n > maxLen {
			return nil, []error{fmt.Errorf("expected %s to be between %d and %d characters, got %d",
				k, minLen, maxLen, n)}
		}
		return nil, nil
	}
}

// validateMinCharLength checks that a string has at least minLen characters.
func validateMinCharLength(minLen int) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		v, ok := i.(string)
		if !ok {
			return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
		}
		if n := utf8.RuneCountInString(v); n < minLen {
			return nil, []error{fmt.Errorf("expected %s to be at least %d characters, got %d", k, minLen, n)}
		}
		return nil, nil
	}
}

// warnOnly turns the errors of a validation into warnings. The value is then reported at plan time
// and still sent to the API, so a configuration that the API accepts keeps working.
func warnOnly(validate func(any, string) ([]string, []error)) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		warns, errs := validate(i, k)
		for _, err := range errs {
			warns = append(warns, err.Error()+"; the API may reject this value")
		}
		return warns, nil
	}
}

// validateKafkaBroker checks that a string is a Kafka broker written as host:port, with no scheme
// prefix and a port between 1 and 65535. The value is not part of an error, because a broker
// written by mistake as a URL may carry credentials.
func validateKafkaBroker(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
	}
	if strings.Contains(v, "://") {
		return nil, []error{fmt.Errorf("expected %s to be host:port without a scheme prefix", k)}
	}
	match := kafkaBrokerRegex.FindStringSubmatch(v)
	if match == nil {
		return nil, []error{fmt.Errorf("expected %s to be host:port", k)}
	}
	// The pattern allows up to five digits, so the conversion cannot fail.
	if port, _ := strconv.Atoi(match[1]); port > 65535 {
		return nil, []error{fmt.Errorf("expected port of %s to be between 1 and 65535, got %d", k, port)}
	}
	return nil, nil
}

// validateServiceAccountJSON checks that a string is the JSON key of a Google Cloud service account:
// a JSON object whose "type" is "service_account" and which has the fields "project_id",
// "private_key_id" and "private_key". The value is a secret, so it is never part of an error.
func validateServiceAccountJSON(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %s to be string", k)}
	}
	if v == "" {
		// An empty value is reported by the length validation.
		return nil, nil
	}

	var creds map[string]any
	if err := json.Unmarshal([]byte(v), &creds); err != nil || creds == nil {
		return nil, []error{fmt.Errorf("expected %s to be a valid JSON object", k)}
	}
	for key := range creds {
		if key != "type" && strings.EqualFold(key, "type") {
			return nil, []error{fmt.Errorf(`expected field "type" of %s to be written in lower case`, k)}
		}
	}
	for _, field := range []string{"type", "project_id", "private_key_id", "private_key"} {
		if _, exists := creds[field]; !exists {
			return nil, []error{fmt.Errorf("expected %s to have the field %q", k, field)}
		}
	}
	if typeVal, isString := creds["type"].(string); !isString || typeVal != "service_account" {
		return nil, []error{fmt.Errorf(`expected field "type" of %s to be "service_account"`, k)}
	}
	return nil, nil
}

// validateMapValueCharLength checks that every value of a string map has between minLen and maxLen
// characters.
func validateMapValueCharLength(minLen, maxLen int) func(any, cty.Path) diag.Diagnostics {
	return func(i any, path cty.Path) diag.Diagnostics {
		values, ok := i.(map[string]any)
		if !ok {
			return diag.Diagnostics{buildPluginErrorWithPath(fmt.Sprintf("expected type to be map, got %T", i), path)}
		}
		var d diag.Diagnostics
		for key, raw := range values {
			v, _ := raw.(string)
			if n := utf8.RuneCountInString(v); n < minLen || n > maxLen {
				summary := fmt.Sprintf("expected value of %q to be between %d and %d characters, got %d",
					key, minLen, maxLen, n)
				d = append(d, buildPluginErrorWithPath(summary, path.Index(cty.StringVal(key))))
			}
		}
		return d
	}
}

// ValidateEmail is Terraform validation helper to verify value is valid email.
func ValidateEmail(i any, path cty.Path) diag.Diagnostics {
	var ret diag.Diagnostics
	v, ok := i.(string)
	if !ok {
		return append(ret, buildPluginErrorWithPath(
			fmt.Sprintf("validateEmail failed, expected string, got %T", i),
			path,
		))
	}

	if l := len(v); l < 2 || l > 254 {
		ret = append(ret, diag.Diagnostic{
			Severity:      diag.Error,
			Summary:       fmt.Sprintf("expected string value betweem 2 and 254 runes but received %d", l),
			AttributePath: path,
		})
	}

	if !emailRegex.MatchString(v) {
		ret = append(ret, diag.Diagnostic{
			Severity:      diag.Error,
			Summary:       "Value is not valid email address",
			AttributePath: path,
		})
	}
	return ret
}

// ValidateGID is Terraform validation helper to verify value is valid gid.
func ValidateGID(i any, path cty.Path) diag.Diagnostics {
	v, ok := i.(string)
	var errSummary string
	switch {
	case !ok:
		errSummary = "expected type to be string"
	case !strings.HasPrefix(v, "gid:"):
		errSummary = "expected to have 'gid:' prefix"
	case len(v) < 22, len(v) > 254:
		errSummary = "expected to have len between 22 and 254 characters"
	default:
		if _, err := base64.RawURLEncoding.DecodeString(v[4:]); err != nil {
			errSummary = "expected to be a valid Raw URL Base64 string with 'gid:' prefix, got " + err.Error()
		}
	}

	if errSummary != "" {
		return diag.Diagnostics{{
			Severity:      diag.Error,
			Detail:        errSummary,
			Summary:       "Invalid ID value",
			AttributePath: path,
		}}
	}
	return nil
}

// ValidateYaml is Terraform validation helper to verify value is valid YAML.
func ValidateYaml(i any, path cty.Path) diag.Diagnostics {
	var ret diag.Diagnostics
	v, ok := i.(string)
	if !ok {
		return append(ret, buildPluginErrorWithPath(
			fmt.Sprintf("validateYaml failed, expected string, got %T", i),
			path,
		))
	}
	var y any
	if err := yaml.Unmarshal([]byte(v), &y); err != nil {
		return diag.Diagnostics{{
			Severity:      diag.Error,
			Summary:       err.Error(),
			AttributePath: path,
		}}
	}
	return nil
}

// DisplayNameDiffSuppress suppress Terraform changes when it contains name returned from API.
func DisplayNameDiffSuppress(k, old, newVal string, d *schema.ResourceData) bool {
	if k == displayNameKey && old == d.Get(nameKey).(string) && newVal == "" {
		return true
	}
	return false
}

// DisplayNameCredentialDiffSuppress suppress Terraform changes when it contains KID returned from API.
func DisplayNameCredentialDiffSuppress(k, old, newVal string, d *schema.ResourceData) bool {
	if k == displayNameKey && old == d.Get(kidKey).(string) && newVal == "" {
		return true
	}
	return false
}

// ExpireTimeDiffSuppress suppresses Terraform changes when the old and new expire_time values
// represent the same instant in different timezone representations. The API normalizes the
// timestamp to UTC, so a config value like "2026-12-31T12:34:56-01:00" comes back as
// "2026-12-31T13:34:56Z" and would otherwise force resource replacement.
func ExpireTimeDiffSuppress(_, old, newVal string, _ *schema.ResourceData) bool {
	// RFC3339Nano parses both plain-second and fractional-second timestamps. (Plain
	// time.RFC3339 also accepts fractional seconds on parse, but Nano makes intent explicit.)
	o, err1 := time.Parse(time.RFC3339Nano, old)
	n, err2 := time.Parse(time.RFC3339Nano, newVal)
	if err1 != nil || err2 != nil {
		return false
	}
	return o.Equal(n)
}

// SuppressYamlDiff verify that 2 YAML strings are the same in value and suppress Terraform changes.
func SuppressYamlDiff(_, old, newVal string, _ *schema.ResourceData) bool {
	var oldMap, newMap map[string]any

	if err := yaml.Unmarshal([]byte(old), &oldMap); err != nil {
		return false
	}

	if err := yaml.Unmarshal([]byte(newVal), &newMap); err != nil {
		return false
	}

	return reflect.DeepEqual(oldMap, newMap)
}

// SuppressDurationDiff compares duration written as string and compare if value is the same or not.
// So values like 1h or 60m is the same.
func SuppressDurationDiff(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	if oldValue == newValue {
		return true
	}
	var oldDur, newDur time.Duration
	var err error

	if oldDur, err = time.ParseDuration(oldValue); err != nil {
		return false
	}
	if newDur, err = time.ParseDuration(newValue); err != nil {
		return false
	}

	return oldDur == newDur
}

func optionalString(data *schema.ResourceData, key string) *string {
	v, ok := data.Get(key).(string)
	if !ok || v == "" {
		return nil
	}
	return &v
}

func updateOptionalString(data *schema.ResourceData, key string) *string {
	if !data.HasChange(key) {
		return nil
	}
	v, ok := data.Get(key).(string)
	if !ok {
		return nil
	}
	return &v
}

func setData(d *diag.Diagnostics, data *schema.ResourceData, attr string, value any) {
	if valOf := reflect.ValueOf(value); value == nil || (valOf.Kind() == reflect.Pointer && valOf.IsNil()) {
		if err := data.Set(attr, nil); err != nil {
			*d = append(*d, diag.Diagnostic{
				Severity:      diag.Error,
				Detail:        err.Error(),
				Summary:       "Cannot add attribute",
				AttributePath: cty.Path{cty.GetAttrStep{Name: attr}},
			})
			return
		}
	}

	if v, ok := value.(time.Time); ok {
		if v.IsZero() {
			return
		}
		value = v.Format(time.RFC3339Nano)
	}

	if err := data.Set(attr, value); err != nil {
		*d = append(*d, diag.Diagnostic{
			Severity:      diag.Error,
			Detail:        err.Error(),
			Summary:       "Cannot add attribute",
			AttributePath: cty.Path{cty.GetAttrStep{Name: attr}},
		})
	}
}

// hasDeleteProtection returns true if resource is protected from deletion.
func hasDeleteProtection(d *diag.Diagnostics, data *schema.ResourceData) bool {
	if v, ok := data.GetOk(deletionProtectionKey); ok && v.(bool) {
		*d = append(*d, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Delete Protection is enabled",
			Detail:   "Cannot destroy instance without setting deletion_protection=false and running `terraform apply`",
		})
		return true
	}
	return false
}

// HasFailed checks if error is not nil and if it is, it will add it to diagnostics.
func HasFailed(d *diag.Diagnostics, err error) bool {
	switch {
	case err == nil:
		return false

	case IsServiceError(err):
		*d = append(*d, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Communication with IndyKite failed, please try again later",
			Detail:   err.Error(),
		})

	case IsNotFoundError(err):
		*d = append(*d, diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  "Resource not found",
			Detail:   err.Error(),
		})

	case IsAuthError(err):
		var restErr *RestError
		_ = errors.As(err, &restErr)
		hint := "Check that the service account credentials are valid and not expired."
		summary := "Authentication with IndyKite failed"
		if restErr.StatusCode == http.StatusForbidden {
			hint = "Check that the service account has permission for this operation."
			summary = "Access to IndyKite denied"
		}
		*d = append(*d, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  summary,
			Detail:   err.Error() + "\n\n" + hint,
		})

	case IsClientError(err):
		*d = append(*d, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "IndyKite API rejected the request",
			Detail:   err.Error(),
		})

	default:
		*d = append(*d, buildPluginError(err.Error()))
	}

	return true
}

func readHasFailed(d *diag.Diagnostics, err error, data *schema.ResourceData) bool {
	if HasFailed(d, err) {
		if IsNotFoundError(err) {
			_ = schema.RemoveFromState(data, nil)
		}
		return true
	}
	return false
}

// rawArrayToTypedArray casts raw data to []any and next to []string.
func rawArrayToTypedArray[T string | []byte](rawData any) []T {
	strArr := make([]T, len(rawData.([]any)))
	if len(strArr) == 0 {
		return nil
	}
	for i, el := range rawData.([]any) {
		strArr[i] = T(el.(string)) // always cast to string and then to type, because Terraform returns string always
	}
	return strArr
}

func buildPluginError(summary string) diag.Diagnostic {
	return diag.Diagnostic{
		Severity: diag.Error,
		Summary:  summary,
		Detail:   "This is IndyKite plugin error, please report this issue to us! Thank you",
	}
}

func buildPluginErrorWithAttrName(summary, attr string) diag.Diagnostic {
	d := buildPluginError(summary)
	d.AttributePath = cty.Path{cty.GetAttrStep{Name: attr}}
	return d
}

// hasNameChanged reports an error when the name of an existing resource is changed. The API does not
// support renaming and ignores the name on update. Partial state mode keeps the prior state, so the
// unapplied rename stays visible in the next plan.
func hasNameChanged(d *diag.Diagnostics, data *schema.ResourceData) bool {
	if !data.HasChange(nameKey) {
		return false
	}
	oldName, _ := data.GetChange(nameKey)
	data.Partial(true)
	*d = append(*d, diag.Diagnostic{
		Severity: diag.Error,
		Summary:  "name cannot be changed after creation",
		Detail: fmt.Sprintf("The API does not support renaming (current name %q). "+
			"Revert the name, or recreate the resource with: terraform apply -replace=<resource address>", oldName),
		AttributePath: cty.Path{cty.GetAttrStep{Name: nameKey}},
	})
	return true
}

func buildPluginErrorWithPath(summary string, path cty.Path) diag.Diagnostic {
	d := buildPluginError(summary)
	d.AttributePath = path
	return d
}

func getMapStringKeys[V any](in map[string]V) []string {
	keys := make([]string, 0, len(in))
	for k := range in {
		keys = append(keys, k)
	}
	// Terraform builds errors based on that and also documentation.
	// To be consistent, we need to sort it.
	sort.Strings(keys)
	return keys
}

// ReverseProtoEnumMap create reverse map, where value is key and key is value of Proto Enum.
func ReverseProtoEnumMap[Key, Value comparable](in map[Key]Value) map[Value]Key {
	reversed := make(map[Value]Key)
	for k, v := range in {
		reversed[v] = k
	}
	return reversed
}

// AuthorizationPolicyStatusTypes defines all supported StatusTypes.
var AuthorizationPolicyStatusTypes = map[string]string{
	"active":   "active",
	"inactive": "inactive",
	"draft":    "draft",
}

// AuthorizationPolicyStatusToAPI maps Terraform status values to API values.
var AuthorizationPolicyStatusToAPI = map[string]string{
	"active":   "ACTIVE",
	"inactive": "INACTIVE",
	"draft":    "DRAFT",
}

// AuthorizationPolicyStatusFromAPI maps API status values to Terraform values.
var AuthorizationPolicyStatusFromAPI = map[string]string{
	"ACTIVE":   "active",
	"INACTIVE": "inactive",
	"DRAFT":    "draft",
}

// KnowledgeQueryStatusTypes defines all supported StatusTypes.
var KnowledgeQueryStatusTypes = map[string]string{
	"active":   "active",
	"inactive": "inactive",
	"draft":    "draft",
}

// KnowledgeQueryStatusToAPI maps Terraform status values to API values.
var KnowledgeQueryStatusToAPI = map[string]string{
	"active":   "ACTIVE",
	"inactive": "INACTIVE",
	"draft":    "DRAFT",
}

// KnowledgeQueryStatusFromAPI maps API status values to Terraform values.
var KnowledgeQueryStatusFromAPI = map[string]string{
	"ACTIVE":   "active",
	"INACTIVE": "inactive",
	"DRAFT":    "draft",
}

// ProtoValidateError tries to define interface for all Proto Validation errors,
// so we can generate better errors back to user.
type ProtoValidateError interface {
	// Field function returns field value.
	Field() string
	// Reason function returns reason value.
	Reason() string
	// Cause function returns cause value.
	Cause() error
	// Key function returns key value.
	Key() bool
	// ErrorName returns error name.
	ErrorName() string
}

// ExternalDataResolverConfigContentType defines all supported ContentTypes and its mapping.
var ExternalDataResolverConfigContentType = map[string]string{
	"json": "json",
}

// TrustScoreProfileScheduleFrequencies defines all supported frequencies for trust score.
var TrustScoreProfileScheduleFrequencies = map[string]string{
	"UPDATE_FREQUENCY_THREE_HOURS":  "UPDATE_FREQUENCY_THREE_HOURS",
	"UPDATE_FREQUENCY_SIX_HOURS":    "UPDATE_FREQUENCY_SIX_HOURS",
	"UPDATE_FREQUENCY_TWELVE_HOURS": "UPDATE_FREQUENCY_TWELVE_HOURS",
	"UPDATE_FREQUENCY_DAILY":        "UPDATE_FREQUENCY_DAILY",
}

// TrustScoreProfileScheduleToAPI maps Terraform schedule values to API values.
var TrustScoreProfileScheduleToAPI = map[string]string{
	"UPDATE_FREQUENCY_THREE_HOURS":  "THREE_HOURS",
	"UPDATE_FREQUENCY_SIX_HOURS":    "SIX_HOURS",
	"UPDATE_FREQUENCY_TWELVE_HOURS": "TWELVE_HOURS",
	"UPDATE_FREQUENCY_DAILY":        "DAILY",
}

// TrustScoreProfileScheduleFromAPI maps API schedule values to Terraform values.
var TrustScoreProfileScheduleFromAPI = map[string]string{
	"THREE_HOURS":  "UPDATE_FREQUENCY_THREE_HOURS",
	"SIX_HOURS":    "UPDATE_FREQUENCY_SIX_HOURS",
	"TWELVE_HOURS": "UPDATE_FREQUENCY_TWELVE_HOURS",
	"DAILY":        "UPDATE_FREQUENCY_DAILY",
}

// TrustScoreDimensionNames defines all supported dimensions names for trust score.
// Note: NAME_INVALID is not included as it's not accepted by the API.
var TrustScoreDimensionNames = map[string]string{
	"NAME_FRESHNESS":    "NAME_FRESHNESS",
	"NAME_COMPLETENESS": "NAME_COMPLETENESS",
	"NAME_VALIDITY":     "NAME_VALIDITY",
	"NAME_ORIGIN":       "NAME_ORIGIN",
	"NAME_VERIFICATION": "NAME_VERIFICATION",
}

// TrustScoreDimensionToAPI maps Terraform dimension names to API values.
var TrustScoreDimensionToAPI = map[string]string{
	"NAME_FRESHNESS":    "FRESHNESS",
	"NAME_COMPLETENESS": "COMPLETENESS",
	"NAME_VALIDITY":     "VALIDITY",
	"NAME_ORIGIN":       "ORIGIN",
	"NAME_VERIFICATION": "VERIFICATION",
}

// TrustScoreDimensionFromAPI maps API dimension names to Terraform values.
var TrustScoreDimensionFromAPI = map[string]string{
	"FRESHNESS":    "NAME_FRESHNESS",
	"COMPLETENESS": "NAME_COMPLETENESS",
	"VALIDITY":     "NAME_VALIDITY",
	"ORIGIN":       "NAME_ORIGIN",
	"VERIFICATION": "NAME_VERIFICATION",
}

func contains[E comparable](arr []E, el E) bool {
	for _, v := range arr {
		if v == el {
			return true
		}
	}
	return false
}
