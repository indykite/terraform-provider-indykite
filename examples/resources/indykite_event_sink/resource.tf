# Sensitive values like passwords and access keys come from variables; set them in
# terraform.tfvars or through TF_VAR_* environment variables.
variable "kafka_password_01" {
  type      = string
  sensitive = true
}

variable "kafka_password_02" {
  type      = string
  sensitive = true
}

variable "azure_event_grid_access_key" {
  type      = string
  sensitive = true
}

variable "azure_service_bus_connection_string" {
  type      = string
  sensitive = true
}

variable "kafka_password" {
  type      = string
  sensitive = true
}

variable "kafka_prod_password" {
  type      = string
  sensitive = true
}

variable "azure_grid_access_key" {
  type      = string
  sensitive = true
}

variable "azure_bus_connection_string" {
  type      = string
  sensitive = true
}

variable "kafka_audit_password" {
  type      = string
  sensitive = true
}

variable "kafka_capture_password" {
  type      = string
  sensitive = true
}

variable "gcp_pubsub_credentials_json" {
  type      = string
  sensitive = true
}

# Prerequisites: resources referenced by the examples below.
resource "indykite_application_space" "my_space" {
  customer_id = "gid:ZXhhbXBsZS1vcmdhbml6YXRpb24"
  name        = "my-project"
  region      = "us-east1"
}


# Original example - comprehensive event sink with all provider types (still valid)
resource "indykite_event_sink" "create-event" {
  name         = "terraform-event-sink"
  display_name = "Terraform event sink"
  description  = "Event sink for terraform"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "kafka-provider-01"
    kafka {
      brokers               = ["kafka-01:9092", "kafka-02:9092"]
      topic                 = "events"
      username              = "my-username"
      password              = var.kafka_password_01
      provider_display_name = "provider-display-name"
    }
  }
  providers {
    provider_name = "kafka-provider-02"
    kafka {
      brokers  = ["kafka-02-01:9092", "kafka-02-02:9092"]
      topic    = "events"
      username = "other-username"
      password = var.kafka_password_02
    }
  }
  providers {
    provider_name = "azuregrid"
    azure_event_grid {
      topic_endpoint = "https://ik-test.eventgrid.azure.net/api/events"
      access_key     = var.azure_event_grid_access_key
    }
  }
  providers {
    provider_name = "azurebus"
    azure_service_bus {
      connection_string   = var.azure_service_bus_connection_string
      queue_or_topic_name = "your-queue"
    }
  }
  routes {
    provider_id     = "kafka-provider-01"
    stop_processing = false
    keys_values_filter {
      event_type = "indykite.audit.config.create"
    }
    route_display_name = "route-display-name"
  }
  routes {
    provider_id     = "kafka-provider-02"
    stop_processing = false
    keys_values_filter {
      key_value_pairs {
        key   = "captureLabel"
        value = "access-granted"
      }
      event_type = "indykite.audit.capture.*"
    }
  }
  routes {
    provider_id     = "azuregrid"
    stop_processing = false
    keys_values_filter {
      event_type = "indykite.audit.config.create"
    }
  }
  routes {
    provider_id     = "azurebus"
    stop_processing = false
    keys_values_filter {
      key_value_pairs {
        key   = "captureLabel"
        value = "access-granted"
      }
      event_type = "indykite.audit.capture.*"
    }
  }
  lifecycle {
    create_before_destroy = true
  }
}

# Example 1: Minimal Kafka event sink with hardcoded project_id
resource "indykite_event_sink" "minimal_kafka" {
  name       = "minimal-kafka-sink"
  project_id = "gid:AAAAAmluZHlraURlgAABDwAAAAA"
  providers {
    provider_name = "kafka-main"
    kafka {
      # Each broker is written as host:port, with no scheme prefix such as kafka://,
      # and a port between 1 and 65535. Brokers must be unique.
      brokers  = ["kafka.example.com:9092"]
      topic    = "indykite-events"
      username = "kafka-user"
      password = var.kafka_password
    }
  }
  routes {
    provider_id = "kafka-main"
    keys_values_filter {
      event_type = "indykite.audit.*"
    }
  }
}

# Example 2: Kafka event sink with reference to application_space
resource "indykite_event_sink" "kafka_with_ref" {
  name         = "kafka-sink-with-ref"
  display_name = "Kafka Sink with Reference"
  description  = "Event sink using application space reference"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "kafka-prod"
    kafka {
      brokers               = ["kafka-01.prod.example.com:9092", "kafka-02.prod.example.com:9092"]
      topic                 = "production-events"
      username              = "prod-user"
      password              = var.kafka_prod_password
      provider_display_name = "Production Kafka"
    }
  }
  routes {
    provider_id        = "kafka-prod"
    stop_processing    = true
    route_display_name = "Production Events Route"
    keys_values_filter {
      event_type = "indykite.audit.*"
    }
  }
}

# Example 3: Azure Event Grid sink
resource "indykite_event_sink" "azure_grid" {
  name         = "azure-event-grid-sink"
  display_name = "Azure Event Grid Sink"
  description  = "Event sink for Azure Event Grid"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "azure-grid-prod"
    azure_event_grid {
      # The topic endpoint must be an https URL.
      topic_endpoint = "https://my-topic.eventgrid.azure.net/api/events"
      access_key     = var.azure_grid_access_key
    }
  }
  routes {
    provider_id = "azure-grid-prod"
    keys_values_filter {
      event_type = "indykite.audit.config.*"
    }
  }
}

# Example: Google Cloud Pub/Sub sink
# project_id is the ID of the Google Cloud project, 6 to 30 characters: lowercase letters,
# digits and hyphens, starting with a letter and ending with a letter or digit.
# credentials_json is the JSON key of a service account, for example the content of the key
# file downloaded from Google Cloud. It must have "type": "service_account" and the fields
# "project_id", "private_key_id" and "private_key":
#   {
#     "type": "service_account",
#     "project_id": "my-gcp-project",
#     "private_key_id": "<key-id>",
#     "private_key": "<private-key-in-pem-format>",
#     "client_email": "event-sink@my-gcp-project.iam.gserviceaccount.com"
#   }
resource "indykite_event_sink" "gcp_pubsub" {
  name         = "gcp-pubsub-sink"
  display_name = "GCP Pub/Sub Sink"
  description  = "Event sink for Google Cloud Pub/Sub"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "gcp-pubsub"
    pubsub {
      project_id            = "my-gcp-project"
      topic_name            = "indykite-events"
      credentials_json      = var.gcp_pubsub_credentials_json
      provider_display_name = "GCP Pub/Sub"
    }
  }
  routes {
    provider_id = "gcp-pubsub"
    keys_values_filter {
      event_type = "indykite.audit.config.*"
    }
  }
}

# Example 4: Azure Service Bus sink
resource "indykite_event_sink" "azure_bus" {
  name         = "azure-service-bus-sink"
  display_name = "Azure Service Bus Sink"
  description  = "Event sink for Azure Service Bus"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "azure-bus-prod"
    azure_service_bus {
      connection_string   = var.azure_bus_connection_string
      queue_or_topic_name = "indykite-events"
    }
  }
  routes {
    provider_id = "azure-bus-prod"
    keys_values_filter {
      event_type = "indykite.audit.capture.*"
    }
  }
}

# Example 5: Event sink with multiple routes and filters
resource "indykite_event_sink" "multi_route" {
  name         = "multi-route-sink"
  display_name = "Multi-Route Event Sink"
  description  = "Event sink with multiple routes and complex filtering"
  project_id   = indykite_application_space.my_space.id
  providers {
    provider_name = "kafka-audit"
    kafka {
      brokers  = ["kafka.example.com:9092"]
      topic    = "audit-events"
      username = "audit-user"
      password = var.kafka_audit_password
    }
  }
  providers {
    provider_name = "kafka-capture"
    kafka {
      brokers  = ["kafka.example.com:9092"]
      topic    = "capture-events"
      username = "capture-user"
      password = var.kafka_capture_password
    }
  }
  routes {
    provider_id        = "kafka-audit"
    stop_processing    = false
    route_display_name = "Audit Events"
    keys_values_filter {
      event_type = "indykite.audit.config.*"
    }
  }
  routes {
    provider_id        = "kafka-capture"
    stop_processing    = true
    route_display_name = "Capture Events with Label"
    keys_values_filter {
      key_value_pairs {
        key   = "captureLabel"
        value = "important"
      }
      event_type = "indykite.audit.capture.*"
    }
  }
}

# Note: The project_id parameter accepts an Application Space ID. location is deprecated, use project_id instead.
# You must define at least one provider (kafka, azure_event_grid, azure_service_bus, or pubsub).
# Kafka brokers are written as host:port, the Azure Event Grid topic endpoint must be https, and
# Pub/Sub credentials_json must be a service account key. A value that does not follow these
# rules is reported as a warning at plan time, and the API may reject it at apply time.
# A broker or endpoint written as a loopback address is refused. One written as a private address
# is refused, unless the deployment allows its range.
# You must define at least one route that references a provider_id.
# The event sink will automatically populate app_space_id and customer_id as computed fields.
# Use lifecycle.create_before_destroy = true to avoid downtime during updates.
