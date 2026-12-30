package consistency

import (
	"time"

	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Owner supplies the code-side facts of one provider snapshot: which
// framework type names are registered under each kind, and the flattened
// schemas of the SDKv2 resources and data sources. Keeping it behind an
// interface lets the check run without building the provider in unit tests
// while the command injects the real registration.
type Owner interface {
	// FrameworkNames returns the framework-native registrations keyed by kind.
	FrameworkNames() map[splitlayout.Kind]map[string]struct{}
	// HasSDKv2Resource reports whether name is registered as an SDKv2 managed
	// resource. The list-resource dispatch guard checks presence only.
	HasSDKv2Resource(name string) bool
	// SDKv2Resource returns the flattened schema of the SDKv2 managed resource
	// registered under name; ok is false when no such resource exists.
	SDKv2Resource(name string) (Schema, bool)
	// SDKv2DataSource returns the flattened schema of the SDKv2 data source
	// registered under name; ok is false when no such data source exists.
	SDKv2DataSource(name string) (Schema, bool)
}

// SDKv2Owner implements Owner from the SDKv2 provider maps and the framework
// registration names.
type SDKv2Owner struct {
	Names          map[splitlayout.Kind]map[string]struct{}
	ResourcesMap   map[string]*schema.Resource
	DataSourcesMap map[string]*schema.Resource
}

// NewSDKv2Owner adapts a provider snapshot to the Owner interface.
func NewSDKv2Owner(names map[splitlayout.Kind]map[string]struct{}, provider *schema.Provider) *SDKv2Owner {
	owner := &SDKv2Owner{Names: names}
	if provider != nil {
		owner.ResourcesMap = provider.ResourcesMap
		owner.DataSourcesMap = provider.DataSourcesMap
	}
	return owner
}

func (o *SDKv2Owner) FrameworkNames() map[splitlayout.Kind]map[string]struct{} {
	if o.Names == nil {
		return map[splitlayout.Kind]map[string]struct{}{}
	}
	return o.Names
}

func (o *SDKv2Owner) HasSDKv2Resource(name string) bool {
	_, ok := o.ResourcesMap[name]
	return ok
}

func (o *SDKv2Owner) SDKv2Resource(name string) (Schema, bool) {
	resource, ok := o.ResourcesMap[name]
	if !ok || resource == nil {
		return nil, false
	}
	flattened := FlattenSDKv2Schema(resource.Schema)
	addSDKv2Timeouts(flattened, resource.Timeouts)
	return flattened, true
}

// addSDKv2Timeouts records the declared operation timeouts as pseudo
// attributes under "timeouts.<op>" so the semantic comparison reads them off
// the flattened schema. compareAttributes skips the timeouts prefix, so the
// legacy-compatible comparison is unaffected. An operation whose duration is
// nil is not declared by the resource and is left out.
func addSDKv2Timeouts(s Schema, timeouts *schema.ResourceTimeout) {
	if timeouts == nil {
		return
	}
	for _, op := range []struct {
		name string
		d    *time.Duration
	}{
		{"create", timeouts.Create},
		{"read", timeouts.Read},
		{"update", timeouts.Update},
		{"delete", timeouts.Delete},
	} {
		if op.d == nil {
			continue
		}
		key := "timeouts." + op.name
		s[key] = Attribute{
			Name:       key,
			Type:       "timeout",
			Default:    op.d.String(),
			HasDefault: true,
		}
	}
}

func (o *SDKv2Owner) SDKv2DataSource(name string) (Schema, bool) {
	resource, ok := o.DataSourcesMap[name]
	if !ok || resource == nil {
		return nil, false
	}
	return FlattenSDKv2Schema(resource.Schema), true
}
