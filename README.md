# Factory Module: `stratum-factory-gcp-gcs-bucket`

Provisions a GCS bucket for the STRATUM bootstrap cache.

## Purpose

Creates a `google_storage_bucket` (STANDARD class, uniform bucket-level access,
`force_destroy = false`). In the STRATUM dev environment this is the persistent
bootstrap cache `gs://stratum-dev-cache/` (D-ENV-24), storing:
- `images/<vendor>/<version>/` — vrnetlab OCI tarballs (~100 GB)
- `configs/<device-type>/<version>/` — startup configs + Azure sandbox OpenTofu state
- `mlflow/` — Cycle XGBoost/LightGBM model artifacts

The bucket survives dev session teardowns (HotSpot model). Optionally creates
zero-byte prefix marker objects.

## Usage

```hcl
module "dev_gcs_cache" {
  source = "git::https://github.com/apellini/stratum-factory-gcp-gcs-bucket.git?ref=v0.1.0"

  environment           = "dev"
  project_id            = "stratum-dev-sandbox"
  name_prefix           = "stratum-dev"
  bucket_name           = "stratum-dev-cache"
  location              = "EU"
  versioning_enabled    = false
  create_prefix_markers = true
  tags                  = { environment = "dev", managed_by = "opentofu" }
}
```

## Inputs

| Name | Type | Required | Validation | Description |
|------|------|----------|------------|-------------|
| `environment` | `string` | yes | one of `dev`, `stage`, `main` | Deployment environment |
| `project_id` | `string` | yes | non-empty, no whitespace | GCP project ID |
| `name_prefix` | `string` | yes | 3-24 chars, lowercase alphanumeric/hyphens, starts with letter | Resource name prefix |
| `bucket_name` | `string` | yes | 3-63 chars, lowercase alphanumeric/hyphens, starts/ends with alphanumeric | Globally unique GCS bucket name |
| `location` | `string` | optional (default: `EU`) | `EU`, `US`, `ASIA`, or valid GCP region | Bucket location |
| `versioning_enabled` | `bool` | optional (default: `false`) | — | Enable object versioning |
| `create_prefix_markers` | `bool` | optional (default: `false`) | — | Create `images/`, `configs/`, `mlflow/` prefix markers |
| `tags` | `map(string)` | optional | all keys/values non-empty | Labels applied to bucket |

## Outputs

| Name | Type | Description |
|------|------|-------------|
| `bucket_name` | `string` | Name of the bucket (pass to the IAM module) |
| `bucket_url` | `string` | `gs://` URI of the bucket |
| `bucket_self_link` | `string` | Self-link URI of the bucket |

## Factory rules applied

- Stateless — no local state, no remote state reads
- Input-only — all configuration via `variables.tf`; nothing hardcoded
- Strict validation — every variable has a `validation` block
- No secrets — no sensitive values in code or outputs
- Documented for humans and RAG — this README + inline comments

## Release

```hcl
source = "git::https://github.com/apellini/stratum-factory-gcp-gcs-bucket.git?ref=v0.1.0"
```
