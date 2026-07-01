# stratum-factory-gcp-gcs-bucket/outputs.tf

output "bucket_name" {
  description = <<-EOT
    Name of the GCS bucket.
    Type: string. Example: "stratum-dev-cache"
    Pass to the IAM module via the Wrapper for binding access policies.
  EOT
  value       = google_storage_bucket.bucket.name
}

output "bucket_url" {
  description = <<-EOT
    GCS URI of the bucket (gs:// format).
    Type: string. Example: "gs://stratum-dev-cache"
    Use this as the cache root path in bootstrap scripts.
  EOT
  value       = google_storage_bucket.bucket.url
}

output "bucket_self_link" {
  description = <<-EOT
    Self-link URI of the bucket resource.
    Type: string. Example: "https://www.googleapis.com/storage/v1/b/stratum-dev-cache"
  EOT
  value       = google_storage_bucket.bucket.self_link
}
