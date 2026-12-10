package cs

import "testing"

func TestUnitCSKubernetesAddonConfig(t *testing.T) {
	tests := []struct {
		name         string
		localConfig  string
		remoteConfig string
		want         string
	}{
		{
			name:         "empty local config uses remote config",
			localConfig:  "",
			remoteConfig: `{"MemoryRequest":"500Mi","CpuRequest":"250m"}`,
			want:         `{"CpuRequest":"250m","MemoryRequest":"500Mi"}`,
		},
		{
			name:         "non-empty local config keeps merge semantics",
			localConfig:  `{"MemoryRequest":"1Gi"}`,
			remoteConfig: `{"MemoryRequest":"500Mi","CpuRequest":"250m"}`,
			want:         `{"MemoryRequest":"500Mi"}`,
		},
		{
			name:         "explicit empty object is preserved",
			localConfig:  `{}`,
			remoteConfig: `{"MemoryRequest":"500Mi"}`,
			want:         "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resourceCSKubernetesAddonConfig(tt.localConfig, tt.remoteConfig)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("unexpected config: got %q, want %q", got, tt.want)
			}
		})
	}
}
