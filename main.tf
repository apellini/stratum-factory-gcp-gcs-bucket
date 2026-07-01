# stratum-factory-gcp-gcs-bucket/main.tf
#
# FACTORY MODULE — GCS bucket for STRATUM bootstrap cache.
#
# STATELESS & INPUT-ONLY. State owned by the calling Wrapper.
# Consumed by the Wrapper as:
#   source = "git::https://github.com/apellini/stratum-factory-gcp-gcs-bucket.git?ref=v<semver>"

# ── GCS Bucket ────────────────────────────────────────────────────────────────
resource "google_storage_bucket" "bucket" {
  project                     = var.project_id
  name                        = var.bucket_name
  location                    = var.location
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  force_destroy               = false

  versioning {
    enabled = var.versioning_enabled
  }

  labels = merge(var.tags, {
    environment = var.environment
    managed_by  = "opentofu"
  })
}

# ── Optional prefix markers ───────────────────────────────────────────────────
# Zero-byte objects that create the standard STRATUM cache prefixes:
#   images/   — vrnetlab container image tarballs (vendor/version/)
#   configs/  — device startup configs + Azure sandbox OpenTofu state
#   mlflow/   — Cycle XGBoost/LightGBM model artifacts
resource "google_storage_bucket_object" "prefix_images" {
  count   = var.create_prefix_markers ? 1 : 0
  bucket  = google_storage_bucket.bucket.name
  name    = "images/"
  content = " "
}

resource "google_storage_bucket_object" "prefix_configs" {
  count   = var.create_prefix_markers ? 1 : 0
  bucket  = google_storage_bucket.bucket.name
  name    = "configs/"
  content = " "
}

resource "google_storage_bucket_object" "prefix_mlflow" {
  count   = var.create_prefix_markers ? 1 : 0
  bucket  = google_storage_bucket.bucket.name
  name    = "mlflow/"
  content = " "
}
