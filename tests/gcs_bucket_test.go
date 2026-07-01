package gcs_bucket_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// moduleDir returns the path to the OpenTofu module root (one level up from tests/).
func moduleDir() string {
	return ".."
}

// tofuOptions builds terraform.Options configured for OpenTofu with the given vars.
func tofuOptions(t *testing.T, vars map[string]interface{}) *terraform.Options {
	return &terraform.Options{
		TerraformDir:    moduleDir(),
		TerraformBinary: "tofu",
		Vars:            vars,
		NoColor:         true,
	}
}

// printReport emits a human-readable test report.
func printReport(t *testing.T, title string, results map[string]string) {
	t.Helper()
	t.Logf("\n========================================")
	t.Logf("  TEST REPORT: %s", title)
	t.Logf("========================================")
	for name, status := range results {
		t.Logf("  %-50s %s", name, status)
	}
	t.Logf("========================================\n")
}

// validBaseVars returns a minimal set of valid variables.
func validBaseVars() map[string]interface{} {
	return map[string]interface{}{
		"environment": "dev",
		"project_id":  "stratum-dev-sandbox",
		"name_prefix": "stratum-dev",
		"bucket_name": "stratum-dev-cache",
		"location":    "EU",
	}
}

func TestGcsBucketValidate(t *testing.T) {
	t.Parallel()
	results := map[string]string{}

	opts := tofuOptions(t, validBaseVars())

	_, err := terraform.InitE(t, opts)
	require.NoError(t, err, "tofu init should succeed")

	_, err = terraform.RunTerraformCommandE(t, opts, "validate")
	if assert.NoError(t, err, "tofu validate should succeed with valid inputs") {
		results["validate with valid inputs"] = "PASS"
	} else {
		results["validate with valid inputs"] = "FAIL"
	}

	printReport(t, "TestGcsBucketValidate", results)
}

func TestGcsBucketRejectsInvalidEnvironment(t *testing.T) {
	t.Parallel()
	results := map[string]string{}

	vars := validBaseVars()
	vars["environment"] = "production"

	opts := tofuOptions(t, vars)
	_, err := terraform.InitAndPlanE(t, opts)
	if assert.Error(t, err, "plan should fail for invalid environment 'production'") {
		results["reject environment=production"] = "PASS"
	} else {
		results["reject environment=production"] = "FAIL"
	}

	printReport(t, "TestGcsBucketRejectsInvalidEnvironment", results)
}

func TestGcsBucketRejectsInvalidBucketName(t *testing.T) {
	t.Parallel()
	results := map[string]string{}

	vars := validBaseVars()
	vars["bucket_name"] = "INVALID_NAME"

	opts := tofuOptions(t, vars)
	_, err := terraform.InitAndPlanE(t, opts)
	if assert.Error(t, err, "plan should fail for invalid bucket_name 'INVALID_NAME'") {
		results["reject bucket_name=INVALID_NAME"] = "PASS"
	} else {
		results["reject bucket_name=INVALID_NAME"] = "FAIL"
	}

	printReport(t, "TestGcsBucketRejectsInvalidBucketName", results)
}

func TestGcsBucketRejectsInvalidLocation(t *testing.T) {
	t.Parallel()
	results := map[string]string{}

	vars := validBaseVars()
	vars["location"] = "INVALID"

	opts := tofuOptions(t, vars)
	_, err := terraform.InitAndPlanE(t, opts)
	if assert.Error(t, err, "plan should fail for invalid location 'INVALID'") {
		results["reject location=INVALID"] = "PASS"
	} else {
		results["reject location=INVALID"] = "FAIL"
	}

	printReport(t, "TestGcsBucketRejectsInvalidLocation", results)
}

func TestGcsBucketRejectsInvalidNamePrefix(t *testing.T) {
	t.Parallel()
	results := map[string]string{}

	vars := validBaseVars()
	vars["name_prefix"] = "1bad"

	opts := tofuOptions(t, vars)
	_, err := terraform.InitAndPlanE(t, opts)
	if assert.Error(t, err, "plan should fail for invalid name_prefix '1bad'") {
		results["reject name_prefix=1bad"] = "PASS"
	} else {
		results["reject name_prefix=1bad"] = "FAIL"
	}

	printReport(t, "TestGcsBucketRejectsInvalidNamePrefix", results)
}

func TestNoTerraformBinary(t *testing.T) {
	results := map[string]string{}

	tfFiles, err := filepath.Glob(filepath.Join(moduleDir(), "*.tf"))
	require.NoError(t, err, "glob should not fail")
	require.NotEmpty(t, tfFiles, "should find at least one .tf file")

	foundTerraformBinary := false
	for _, f := range tfFiles {
		content, err := os.ReadFile(f)
		require.NoError(t, err, "should be able to read %s", f)
		if strings.Contains(string(content), `"terraform"`) {
			t.Errorf("file %s contains hardcoded \"terraform\" binary reference", f)
			foundTerraformBinary = true
		}
	}

	if !foundTerraformBinary {
		results["no hardcoded terraform binary in .tf files"] = "PASS"
	} else {
		results["no hardcoded terraform binary in .tf files"] = "FAIL"
	}

	printReport(t, "TestNoTerraformBinary", results)
}
