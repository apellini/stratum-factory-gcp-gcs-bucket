# stratum-factory-gcp-gcs-bucket/variables.tf
#
# FACTORY pattern: all configuration received as input. NOTHING is hardcoded.

variable "environment" {
  description = "Deployment environment. Must be one of the approved environment names."
  type        = string

  validation {
    condition     = contains(["dev", "stage", "main"], var.environment)
    error_message = "environment must be one of: dev, stage, main."
  }
}

variable "project_id" {
  description = "GCP project ID that owns the bucket."
  type        = string

  validation {
    condition     = length(var.project_id) > 0 && !can(regex("\\s", var.project_id))
    error_message = "project_id must be a non-empty string with no whitespace."
  }
}

variable "name_prefix" {
  description = "Prefix applied to non-bucket resources. 3–24 lowercase alphanumeric or hyphens, starts with a letter."
  type        = string

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{2,23}$", var.name_prefix))
    error_message = "name_prefix must be 3–24 chars, start with a letter, lowercase alphanumeric or hyphens only."
  }
}

variable "bucket_name" {
  description = "GCS bucket name. Must be globally unique, 3–63 chars, lowercase letters/numbers/hyphens, starts and ends with alphanumeric."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$", var.bucket_name))
    error_message = "bucket_name must be 3–63 chars, lowercase alphanumeric or hyphens, start and end with alphanumeric."
  }
}

variable "location" {
  description = "GCS bucket location. Use EU, US, ASIA for multi-region or a GCP region (e.g. europe-west1) for regional."
  type        = string
  default     = "EU"

  validation {
    condition     = can(regex("^(EU|US|ASIA|[a-z]+-[a-z]+[0-9]+)$", var.location))
    error_message = "location must be EU, US, ASIA, or a valid GCP region (e.g. europe-west1)."
  }
}

variable "versioning_enabled" {
  description = "Enable object versioning on the bucket. Recommended for bootstrap cache to protect against accidental deletion."
  type        = bool
  default     = false
}

variable "create_prefix_markers" {
  description = "If true, creates zero-byte prefix marker objects for images/, configs/, and mlflow/ prefixes."
  type        = bool
  default     = false
}

variable "tags" {
  description = "Map of labels to apply to the bucket. Keys and values must be non-empty strings."
  type        = map(string)
  default     = {}

  validation {
    condition     = alltrue([for k, v in var.tags : length(k) > 0 && length(v) > 0])
    error_message = "All tag keys and values must be non-empty strings."
  }
}
