data "indykite_application_space" "application_space" {
  customer_id = "gid:ZXhhbXBsZS1vcmdhbml6YXRpb24"
  name        = "my-project"
}

# error is empty when there is no error. Otherwise it holds the code and the message of the
# reason why the application space failed to be set up or updated.
output "application_space_error" {
  value = one(data.indykite_application_space.application_space.error)
}
