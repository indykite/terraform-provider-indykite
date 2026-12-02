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

package indykite_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/indykite/terraform-provider-indykite/indykite"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
)

var _ = Describe("Resource Application Space", func() {
	const resourceName = "indykite_application_space.development"
	const resourceNameSimple = "indykite_application_space.developmentSimple"
	var (
		mockServer *httptest.Server
		provider   *schema.Provider
	)

	BeforeEach(func() {
		provider = indykite.Provider()
	})

	AfterEach(func() {
		if mockServer != nil {
			mockServer.Close()
		}
	})

	It("Test all CRUD Simple", func() {
		turnOffDelProtection := "deletion_protection=false"
		tfConfigDefSimple :=
			`resource "indykite_application_space" "developmentSimple" {
				customer_id = "` + customerID + `"
				name = "acme0"
				display_name = "%s"
				description = "%s"
				region = "europe-west1"
				ikg_size = "4GB"
				%s
			}`

		createTime := time.Now()
		updateTime := time.Now()
		currentState := "initial"

		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				resp := indykite.ApplicationSpaceResponse{
					ID:          appSpaceID,
					CustomerID:  customerID,
					Name:        "acme0",
					DisplayName: "acme0",
					Description: "Just some AppSpace description",
					Region:      "europe-west1",
					IKGSize:     "4GB",
					IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
					CreateTime:  createTime,
					UpdateTime:  updateTime,
				}
				currentState = "after_create"
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodGet && strings.Contains(r.URL.Path, appSpaceID):
				var resp indykite.ApplicationSpaceResponse
				switch currentState {
				case "initial", "after_create":
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme0",
						DisplayName: "acme0",
						Description: "Just some AppSpace description",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  updateTime,
					}
				case "after_update1":
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme0",
						DisplayName: "acme0",
						Description: "Another AppSpace description",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  time.Now(),
					}
				case "after_update2":
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme0",
						DisplayName: "Some new display name",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  time.Now(),
					}
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodPut && strings.Contains(r.URL.Path, appSpaceID):
				var reqBody map[string]any
				_ = json.NewDecoder(r.Body).Decode(&reqBody)

				if reqBody["description"] != nil && strings.Contains(reqBody["description"].(string), "Another") {
					currentState = "after_update1"
				} else {
					currentState = "after_update2"
				}

				var resp indykite.ApplicationSpaceResponse
				if currentState == "after_update1" {
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme0",
						DisplayName: "acme0",
						Description: "Another AppSpace description",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  time.Now(),
					}
				} else {
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme0",
						DisplayName: "Some new display name",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  time.Now(),
					}
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, appSpaceID):
				w.WriteHeader(http.StatusNoContent)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(tfConfigDefSimple, "", "Just some AppSpace description", ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceNameSimple),
					),
				},
				{
					ResourceName:  resourceNameSimple,
					ImportState:   true,
					ImportStateId: appSpaceID,
				},
				{
					Config: fmt.Sprintf(tfConfigDefSimple, "", "Another AppSpace description", ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceNameSimple),
					),
				},
				{
					Config: fmt.Sprintf(tfConfigDefSimple, "Some new display name", "", ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceNameSimple),
					),
				},
				{
					Config:      fmt.Sprintf(tfConfigDefSimple, "Some new display name", "", ""),
					Destroy:     true,
					ExpectError: regexp.MustCompile("Cannot destroy instance"),
				},
				{
					Config: fmt.Sprintf(tfConfigDefSimple, "Some new display name", "", turnOffDelProtection),
				},
			},
		})
	})

	It("Test all CRUD with DB Connection", func() {
		turnOffDelProtection := "deletion_protection=false"
		tfConfigDef :=
			`resource "indykite_application_space" "development" {
					customer_id = "` + customerID + `"
					name = "acme"
					display_name = "%s"
					description = "%s"
					region = "us-east1"
					ikg_size = "4GB"
					replica_region = "us-west1"
					%s
					%s
				}`

		dbConnConfig := `db_connection {
			url = "postgresql://localhost:5432/test"
			username = "testuser"
			password = "testpass"
			name = "testdb"
			composite_db_name = "ikcomposite"
			alias_mapping = "global=testdb1&east=testdb2&west=testdb3"
		}`

		createTime := time.Now()
		updateTime := time.Now()
		currentState := "initial"

		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				resp := indykite.ApplicationSpaceResponse{
					ID:            appSpaceID,
					CustomerID:    customerID,
					Name:          "acme",
					DisplayName:   "acme",
					Description:   "Just some AppSpace description",
					Region:        "us-east1",
					IKGSize:       "4GB",
					ReplicaRegion: "us-west1",
					DBConnection: &indykite.DBConnection{
						URL:             "postgresql://localhost:5432/test",
						Username:        "testuser",
						Password:        "testpass",
						Name:            "testdb",
						CompositeDBName: "ikcomposite",
						AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
					},
					IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
					CreateTime: createTime,
					UpdateTime: updateTime,
				}
				currentState = "after_create"
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodGet && strings.Contains(r.URL.Path, appSpaceID):
				var resp indykite.ApplicationSpaceResponse
				switch currentState {
				case "initial", "after_create":
					resp = indykite.ApplicationSpaceResponse{
						ID:            appSpaceID,
						CustomerID:    customerID,
						Name:          "acme",
						DisplayName:   "acme",
						Description:   "Just some AppSpace description",
						Region:        "us-east1",
						IKGSize:       "4GB",
						ReplicaRegion: "us-west1",
						DBConnection: &indykite.DBConnection{
							URL:             "postgresql://localhost:5432/test",
							Username:        "testuser",
							Password:        "testpass",
							Name:            "testdb",
							CompositeDBName: "ikcomposite",
							AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
						},
						IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime: createTime,
						UpdateTime: updateTime,
					}
				case "after_update1":
					resp = indykite.ApplicationSpaceResponse{
						ID:            appSpaceID,
						CustomerID:    customerID,
						Name:          "acme",
						DisplayName:   "acme",
						Description:   "Another AppSpace description",
						Region:        "us-east1",
						IKGSize:       "4GB",
						ReplicaRegion: "us-west1",
						DBConnection: &indykite.DBConnection{
							URL:             "postgresql://localhost:5432/test",
							Username:        "testuser",
							Password:        "testpass",
							Name:            "testdb",
							CompositeDBName: "ikcomposite",
							AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
						},
						IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime: createTime,
						UpdateTime: time.Now(),
					}
				case "after_update2":
					resp = indykite.ApplicationSpaceResponse{
						ID:            appSpaceID,
						CustomerID:    customerID,
						Name:          "acme",
						DisplayName:   "Some new display name",
						Region:        "us-east1",
						IKGSize:       "4GB",
						ReplicaRegion: "us-west1",
						DBConnection: &indykite.DBConnection{
							URL:             "postgresql://localhost:5432/test",
							Username:        "testuser",
							Password:        "testpass",
							Name:            "testdb",
							CompositeDBName: "ikcomposite",
							AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
						},
						IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime: createTime,
						UpdateTime: time.Now(),
					}
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodPut && strings.Contains(r.URL.Path, appSpaceID):
				var reqBody map[string]any
				_ = json.NewDecoder(r.Body).Decode(&reqBody)

				if reqBody["description"] != nil && strings.Contains(reqBody["description"].(string), "Another") {
					currentState = "after_update1"
				} else {
					currentState = "after_update2"
				}

				var resp indykite.ApplicationSpaceResponse
				if currentState == "after_update1" {
					resp = indykite.ApplicationSpaceResponse{
						ID:            appSpaceID,
						CustomerID:    customerID,
						Name:          "acme",
						DisplayName:   "acme",
						Description:   "Another AppSpace description",
						Region:        "us-east1",
						IKGSize:       "4GB",
						ReplicaRegion: "us-west1",
						DBConnection: &indykite.DBConnection{
							URL:             "postgresql://localhost:5432/test",
							Username:        "testuser",
							Password:        "testpass",
							Name:            "testdb",
							CompositeDBName: "ikcomposite",
							AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
						},
						IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime: createTime,
						UpdateTime: time.Now(),
					}
				} else {
					resp = indykite.ApplicationSpaceResponse{
						ID:            appSpaceID,
						CustomerID:    customerID,
						Name:          "acme",
						DisplayName:   "Some new display name",
						Region:        "us-east1",
						IKGSize:       "4GB",
						ReplicaRegion: "us-west1",
						DBConnection: &indykite.DBConnection{
							URL:             "postgresql://localhost:5432/test",
							Username:        "testuser",
							Password:        "testpass",
							Name:            "testdb",
							CompositeDBName: "ikcomposite",
							AliasMapping:    "global=testdb1&east=testdb2&west=testdb3",
						},
						IKGStatus:  "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime: createTime,
						UpdateTime: time.Now(),
					}
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, appSpaceID):
				w.WriteHeader(http.StatusNoContent)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(tfConfigDef, "", "Just some AppSpace description", dbConnConfig, ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceName),
						resource.TestCheckResourceAttr(
							resourceName, "db_connection.0.composite_db_name", "ikcomposite"),
						resource.TestCheckResourceAttr(
							resourceName, "db_connection.0.alias_mapping", "global=testdb1&east=testdb2&west=testdb3"),
					),
				},
				{
					ResourceName:  resourceName,
					ImportState:   true,
					ImportStateId: appSpaceID,
				},
				{
					Config: fmt.Sprintf(tfConfigDef, "", "Another AppSpace description", dbConnConfig, ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceName),
					),
				},
				{
					Config: fmt.Sprintf(tfConfigDef, "Some new display name", "", dbConnConfig, ""),
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceName),
					),
				},
				{
					Config:      fmt.Sprintf(tfConfigDef, "Some new display name", "", dbConnConfig, ""),
					Destroy:     true,
					ExpectError: regexp.MustCompile("Cannot destroy instance"),
				},
				{
					// composite_db_name and alias_mapping must be configured together
					Config: fmt.Sprintf(tfConfigDef, "", "Just some AppSpace description", `db_connection {
						url = "postgresql://localhost:5432/test"
						username = "testuser"
						password = "testpass"
						name = "testdb"
						composite_db_name = "ikcomposite"
					}`, turnOffDelProtection),
					ExpectError: regexp.MustCompile(
						`(?s)all of\s+` + "`" + `db_connection\.0\.alias_mapping,db_connection\.0\.composite_db_name` +
							"`" + `\s+must be\s+specified`),
				},
				{
					// each location may appear only once in alias_mapping
					Config: fmt.Sprintf(tfConfigDef, "", "Just some AppSpace description", `db_connection {
						url = "postgresql://localhost:5432/test"
						username = "testuser"
						password = "testpass"
						name = "testdb"
						composite_db_name = "ikcomposite"
						alias_mapping = "east=testdb2&east=testdb3"
					}`, turnOffDelProtection),
					ExpectError: regexp.MustCompile(
						`(?s)contains location "east" more than\s+once`),
				},
				{
					// explicitly empty alias_mapping must not satisfy the pairing rule
					Config: fmt.Sprintf(tfConfigDef, "", "Just some AppSpace description", `db_connection {
						url = "postgresql://localhost:5432/test"
						username = "testuser"
						password = "testpass"
						name = "testdb"
						composite_db_name = "ikcomposite"
						alias_mapping = ""
					}`, turnOffDelProtection),
					ExpectError: regexp.MustCompile(`(?s)"db_connection\.0\.alias_mapping" must not be\s+empty`),
				},
				// Keep a valid config as the last step: the test framework
				// destroys with the final step's config, which must plan cleanly.
				{
					Config: fmt.Sprintf(tfConfigDef, "Some new display name", "", dbConnConfig, turnOffDelProtection),
				},
			},
		})
	})

	It("Test ikg_size uses the environment default when omitted", func() {
		var (
			mu           sync.Mutex
			createBodies []map[string]any
			project      map[string]any
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				var body map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
				createBodies = append(createBodies, body)
				project = maps.Clone(body)
				project["id"] = appSpaceID
				project["display_name"] = body["name"]
				project["ikg_status"] = "ACTIVE"
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				if _, ok := body["ikg_size"]; !ok {
					project["ikg_size"] = "2GB" // like the API: the environment default
				}
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil:
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		configDef := `resource "indykite_application_space" "development" {
			customer_id = "` + customerID + `"
			name = "default-size"
			region = "us-east1"
			deletion_protection = false
			%s
		}`
		lastCreate := func(matcher OmegaMatcher) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				mu.Lock()
				defer mu.Unlock()
				return convertOmegaMatcherToError(matcher, createBodies[len(createBodies)-1])
			}
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					// Omitted: not sent, the API default is stored and the next plan is empty.
					Config: fmt.Sprintf(configDef, ""),
					Check: resource.ComposeTestCheckFunc(
						lastCreate(Not(HaveKey("ikg_size"))),
						resource.TestCheckResourceAttr(resourceName, "ikg_size", "2GB"),
					),
				},
				{
					// An explicit size is still sent; changing it replaces the project.
					Config: fmt.Sprintf(configDef, `ikg_size = "4GB"`),
					Check: resource.ComposeTestCheckFunc(
						lastCreate(HaveKeyWithValue("ikg_size", "4GB")),
						resource.TestCheckResourceAttr(resourceName, "ikg_size", "4GB"),
					),
				},
			},
		})
	})

	It("Test ikg_schema_version defaults to v1 when omitted", func() {
		var (
			mu           sync.Mutex
			createBodies []map[string]any
			project      map[string]any
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				var body map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
				createBodies = append(createBodies, body)
				project = maps.Clone(body)
				project["id"] = appSpaceID
				project["ikg_size"] = "2GB"
				project["ikg_status"] = "ACTIVE"
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				if _, ok := body["ikg_schema_version"]; !ok {
					project["ikg_schema_version"] = "v1" // like the API: the default version
				}
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil:
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		configDef := `resource "indykite_application_space" "development" {
			customer_id = "` + customerID + `"
			name = "schema-version"
			region = "us-east1"
			deletion_protection = false
			%s
		}`
		lastCreate := func(matcher OmegaMatcher) resource.TestCheckFunc {
			return func(_ *terraform.State) error {
				mu.Lock()
				defer mu.Unlock()
				return convertOmegaMatcherToError(matcher, createBodies[len(createBodies)-1])
			}
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				// Errors case must be always first
				{
					// v2 is defined by the API but the platform refuses it on create
					Config:      fmt.Sprintf(configDef, `ikg_schema_version = "v2"`),
					ExpectError: regexp.MustCompile(`expected ikg_schema_version to be one of \["v1"\]`),
				},
				{
					Config:      fmt.Sprintf(configDef, `ikg_schema_version = "V1"`),
					ExpectError: regexp.MustCompile(`expected ikg_schema_version to be one of \["v1"\]`),
				},
				{
					// Omitted: not sent, the API default is stored and the next plan is empty.
					Config: fmt.Sprintf(configDef, ""),
					Check: resource.ComposeTestCheckFunc(
						lastCreate(Not(HaveKey("ikg_schema_version"))),
						resource.TestCheckResourceAttr(resourceName, "ikg_schema_version", "v1"),
					),
				},
				{
					// Setting the default explicitly matches the stored value: no replacement.
					Config: fmt.Sprintf(configDef, `ikg_schema_version = "v1"`),
					Check: resource.ComposeTestCheckFunc(
						func(_ *terraform.State) error {
							mu.Lock()
							defer mu.Unlock()
							if len(createBodies) != 1 {
								return fmt.Errorf("expected no replacement, got %d creates", len(createBodies))
							}
							return nil
						},
						resource.TestCheckResourceAttr(resourceName, "ikg_schema_version", "v1"),
					),
				},
			},
		})
	})

	It("Test ikg_schema_version is sent when set", func() {
		var (
			mu         sync.Mutex
			createBody map[string]any
			project    map[string]any
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				Expect(json.NewDecoder(r.Body).Decode(&createBody)).To(Succeed())
				project = maps.Clone(createBody)
				project["id"] = appSpaceID
				project["ikg_size"] = "2GB"
				project["ikg_status"] = "ACTIVE"
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil:
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: `resource "indykite_application_space" "development" {
						customer_id = "` + customerID + `"
						name = "schema-version"
						region = "us-east1"
						ikg_schema_version = "v1"
						deletion_protection = false
					}`,
					Check: resource.ComposeTestCheckFunc(
						func(_ *terraform.State) error {
							mu.Lock()
							defer mu.Unlock()
							return convertOmegaMatcherToError(HaveKeyWithValue("ikg_schema_version", "v1"), createBody)
						},
						resource.TestCheckResourceAttr(resourceName, "ikg_schema_version", "v1"),
					),
				},
			},
		})
	})

	It("Test an API error while waiting for the IKG is reported, not a plugin error", func() {
		var (
			mu         sync.Mutex
			project    map[string]any
			statusRead bool
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				var body map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
				project = maps.Clone(body)
				project["id"] = appSpaceID
				project["ikg_size"] = "2GB"
				project["ikg_status"] = "ACTIVE"
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil && !statusRead:
				// The first status check after create fails as if the credentials expired.
				statusRead = true
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"message":"Invalid ServiceAccount JWT in Authorization header"}`))
			case r.Method == http.MethodGet && project != nil:
				// Later reads succeed, so the test teardown can destroy the application space.
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: `resource "indykite_application_space" "development" {
						customer_id = "` + customerID + `"
						name = "status-error"
						region = "us-east1"
						deletion_protection = false
					}`,
					ExpectError: regexp.MustCompile("Authentication with IndyKite failed"),
				},
			},
		})
	})

	It("Test a failed IKG setup stops the wait and reports the API error", func() {
		var (
			mu      sync.Mutex
			project map[string]any
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				var body map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
				project = maps.Clone(body)
				project["id"] = appSpaceID
				project["ikg_size"] = "2GB"
				project["ikg_status"] = "FAILED"
				project["error"] = map[string]any{
					"code":    4,
					"message": "The specified database does not exist. Please create it first.",
				}
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil:
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		started := time.Now()
		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: `resource "indykite_application_space" "development" {
						customer_id = "` + customerID + `"
						name = "setup-failed"
						region = "us-east1"
						deletion_protection = false
					}`,
					ExpectError: regexp.MustCompile(
						`(?s)Application space setup failed.*The specified database does not exist\.` +
							`\s+Please\s+create\s+it\s+first\.\s+\(error\s+code\s+4\)`),
				},
			},
		})
		// The status never becomes active, so a wait that had not stopped on the failed status would
		// run until the create timeout of 20 minutes.
		Expect(time.Since(started)).To(BeNumerically("<", time.Minute))
	})

	It("Test the error reported by the API is exposed without changing the plan", func() {
		var (
			mu      sync.Mutex
			project map[string]any
		)
		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				var body map[string]any
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
				project = maps.Clone(body)
				project["id"] = appSpaceID
				project["ikg_size"] = "2GB"
				project["ikg_status"] = "ACTIVE"
				project["create_time"] = "2026-10-19T08:00:00Z"
				project["update_time"] = "2026-10-19T08:00:00Z"
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": appSpaceID})
			case r.Method == http.MethodGet && project != nil:
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(project)
			case r.Method == http.MethodDelete:
				project = nil
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		config := `resource "indykite_application_space" "development" {
			customer_id = "` + customerID + `"
			name = "update-error"
			region = "us-east1"
			deletion_protection = false
		}`
		setProjectError := func(apsErr map[string]any) func() {
			return func() {
				mu.Lock()
				defer mu.Unlock()
				if apsErr == nil {
					delete(project, "error")
					return
				}
				project["error"] = apsErr
			}
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					// No error: the attribute is an empty list.
					Config: config,
					Check:  resource.TestCheckResourceAttr(resourceName, "error.#", "0"),
				},
				{
					// The API starts to report an error while the IKG stays active. It is read into
					// the state, and the same configuration still plans cleanly.
					PreConfig: setProjectError(map[string]any{
						"code":    2,
						"message": "Unable to connect to your database.",
					}),
					Config: config,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr(resourceName, "error.#", "1"),
						resource.TestCheckResourceAttr(resourceName, "error.0.code", "2"),
						resource.TestCheckResourceAttr(resourceName, "error.0.message",
							"Unable to connect to your database."),
					),
				},
				{
					// The API stops reporting the error: the attribute is empty again.
					PreConfig: setProjectError(nil),
					Config:    config,
					Check:     resource.TestCheckResourceAttr(resourceName, "error.#", "0"),
				},
			},
		})
	})
})

func testAppSpaceResourceDataExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID != appSpaceID {
			return errors.New("ID does not match")
		}
		attrs := rs.Primary.Attributes

		keys := Keys{
			"id": Equal(appSpaceID),
			"%":  Not(BeEmpty()),

			"customer_id": Equal(customerID),
			"name":        Not(BeEmpty()),
			"region":      Not(BeEmpty()),
			"ikg_size":    Not(BeEmpty()),
			"create_time": Not(BeEmpty()),
			"update_time": Not(BeEmpty()),
		}

		return convertOmegaMatcherToError(MatchKeys(IgnoreExtras, keys), attrs)
	}
}

var _ = Describe("Resource ApplicationSpace Import by Name", func() {
	const resourceName = "indykite_application_space.development"
	var (
		mockServer *httptest.Server
		provider   *schema.Provider
	)

	BeforeEach(func() {
		provider = indykite.Provider()
	})

	AfterEach(func() {
		if mockServer != nil {
			mockServer.Close()
		}
	})

	It("Test import by name with location", func() {
		tfConfigDef :=
			`resource "indykite_application_space" "development" {
				customer_id = "` + customerID + `"
				name = "acme"
				display_name = "ACME"
				description = "Just some AppSpace description"
				region = "europe-west1"
				ikg_size = "4GB"
				deletion_protection = false
			}`

		createTime := time.Now()
		updateTime := time.Now()

		mockServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/projects"):
				resp := indykite.ApplicationSpaceResponse{
					ID:          appSpaceID,
					CustomerID:  customerID,
					Name:        "acme",
					DisplayName: "ACME",
					Description: "Just some AppSpace description",
					Region:      "europe-west1",
					IKGSize:     "4GB",
					IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
					CreateTime:  createTime,
					UpdateTime:  updateTime,
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(resp)

			case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/projects/"):
				// Support both ID and name?location=customerID formats
				// Check if it's a name-based lookup or ID-based lookup
				pathAfterProjects := strings.TrimPrefix(r.URL.Path, "/configs/v1/projects/")
				isNameLookup := strings.Contains(pathAfterProjects, "acme")
				isIDLookup := strings.Contains(pathAfterProjects, appSpaceID)

				var resp indykite.ApplicationSpaceResponse
				if isNameLookup || isIDLookup {
					resp = indykite.ApplicationSpaceResponse{
						ID:          appSpaceID,
						CustomerID:  customerID,
						Name:        "acme",
						DisplayName: "ACME",
						Description: "Just some AppSpace description",
						Region:      "europe-west1",
						IKGSize:     "4GB",
						IKGStatus:   "APP_SPACE_IKG_STATUS_STATUS_ACTIVE",
						CreateTime:  createTime,
						UpdateTime:  updateTime,
					}
					w.WriteHeader(http.StatusOK)
					_ = json.NewEncoder(w).Encode(resp)
				} else {
					w.WriteHeader(http.StatusNotFound)
					_ = json.NewEncoder(w).Encode(map[string]string{"message": "Not Found"})
				}

			case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, appSpaceID):
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]string{})

			default:
				w.WriteHeader(http.StatusNotImplemented)
			}
		}))

		cfgFunc := provider.ConfigureContextFunc
		provider.ConfigureContextFunc = func(ctx context.Context, data *schema.ResourceData) (any, diag.Diagnostics) {
			client := indykite.NewTestRestClient(mockServer.URL+"/configs/v1", mockServer.Client())
			ctx = indykite.WithClient(ctx, client)
			return cfgFunc(ctx, data)
		}

		resource.Test(GinkgoT(), resource.TestCase{
			ProviderFactories: map[string]func() (*schema.Provider, error){
				"indykite": func() (*schema.Provider, error) { return provider, nil },
			},
			Steps: []resource.TestStep{
				{
					Config: tfConfigDef,
					Check: resource.ComposeTestCheckFunc(
						testAppSpaceResourceDataExists(resourceName),
					),
				},
				{
					ResourceName:  resourceName,
					ImportState:   true,
					ImportStateId: "acme?location=" + customerID,
				},
			},
		})
	})
})
