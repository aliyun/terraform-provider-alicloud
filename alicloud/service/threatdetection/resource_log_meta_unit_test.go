package threatdetection

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitLogMetaNameValidation(t *testing.T) {
	validate := resourceAliCloudThreatDetectionLogMeta().Schema["log_meta_name"].ValidateFunc
	require.NotNil(t, validate)

	for _, name := range []string{
		"aegis-log-client",
		"aegis-file-protect-log",
		"aegis-log-bin-module",
		"aegis-log-file-event",
		"aegis-log-regedit",
		"aegis-log-windows-event",
		"sas-agentless-log",
		"sas-unknown-threat-detect-log",
	} {
		_, errs := validate(name, "log_meta_name")
		assert.Empty(t, errs, name)
	}

	_, errs := validate("not-a-log-type", "log_meta_name")
	assert.NotEmpty(t, errs)
}
