# The database password comes from a variable; set it in terraform.tfvars or through
# the TF_VAR_db_password environment variable.
variable "db_password" {
  type      = string
  sensitive = true
}

# Prerequisites: resources referenced by the examples below.
data "indykite_customer" "my_customer" {
  name = "my-organization"
}


# Original example - using customer_id (still valid)
resource "indykite_application_space" "appspace" {
  customer_id    = "gid:ZXhhbXBsZS1vcmdhbml6YXRpb24"
  name           = "my-project"
  display_name   = "Terraform appspace"
  description    = "Application space for terraform configuration"
  region         = "us-east1"
  ikg_size       = "4GB"
  replica_region = "us-west1"
}

# Example 1: Minimal configuration
resource "indykite_application_space" "minimal" {
  customer_id = "gid:AAAAAmluZHlraURlgAABDwAAAAA"
  name        = "minimal-appspace"
  region      = "us-east1"
}

# Example 2: Full configuration
resource "indykite_application_space" "full" {
  customer_id         = "gid:AAAAAmluZHlraURlgAABDwAAAAA"
  name                = "full-appspace"
  display_name        = "Full Application Space"
  description         = "Application space with all optional fields"
  region              = "us-east1"
  ikg_size            = "4GB"
  ikg_schema_version  = "v1" # defaults to v1; cannot be changed after creation
  replica_region      = "us-west1"
  deletion_protection = false
}

# Example 3: Using reference to customer resource
resource "indykite_application_space" "appspace_from_customer" {
  customer_id  = data.indykite_customer.my_customer.id
  name         = "appspace-from-customer"
  display_name = "AppSpace from Customer"
  description  = "Application space created from customer reference"
  region       = "europe-west1"
}

# Example 4: With deletion protection enabled
resource "indykite_application_space" "protected_appspace" {
  customer_id         = data.indykite_customer.my_customer.id
  name                = "protected-appspace"
  display_name        = "Protected Application Space"
  description         = "Application space with deletion protection enabled"
  region              = "us-east1"
  deletion_protection = true
}

# Example 5: With database connection configuration for sandbox
resource "indykite_application_space" "appspace_with_db" {
  customer_id  = data.indykite_customer.my_customer.id
  name         = "appspace-with-db"
  display_name = "AppSpace with DB Connection"
  description  = "Application space with database connection configuration"
  region       = "us-east1"
  db_connection {
    url      = "postgresql://db.example.com:5432/indykite"
    username = "dbuser"
    password = var.db_password
    name     = "indykite"
  }
}

# Example 6: Customer-hosted composite database (one logical IKG federated
# across multiple constituent databases). The composite database and its
# constituents must already exist in Neo4j; alias_mapping maps the logical
# locations used in capture requests to constituent database aliases.
resource "indykite_application_space" "appspace_with_composite_db" {
  customer_id  = data.indykite_customer.my_customer.id
  name         = "appspace-with-composite-db"
  display_name = "AppSpace with Composite DB"
  description  = "Application space backed by a Neo4j composite database"
  region       = "europe-west1"
  db_connection {
    url               = "neo4j://neo4j.example.com:7687"
    username          = "neo4j"
    password          = var.db_password
    name              = "testdb1"
    composite_db_name = "ikcomposite"
    alias_mapping     = "global=testdb1&east=testdb2&west=testdb3"
  }
}

# Example 7: Read the error reported for an application space
# error is empty when there is no error. It holds a code and a message when the application
# space failed to be set up, or when the last update failed, for example because the database
# in db_connection could not be reached. In the second case the application space still uses
# the previous database.
output "appspace_with_db_error" {
  # null when there is no error, otherwise an object with code and message.
  value = one(indykite_application_space.appspace_with_db.error)
}
