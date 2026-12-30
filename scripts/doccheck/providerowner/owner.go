// Package providerowner builds the consistency owner for the real provider:
// framework type names from the runtime registry and the SDKv2 provider maps.
package providerowner

import (
	providerregistry "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/registry"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/scripts/doccheck/consistency"
	"github.com/aliyun/terraform-provider-alicloud/scripts/internal/splitlayout"
)

// Owner returns the owner adapter backed by the current provider build.
func Owner() consistency.Owner {
	return consistency.NewSDKv2Owner(frameworkRegisteredNames(), sdkv2.Provider())
}

// frameworkRegisteredNames returns the framework-native registrations keyed by
// the kind of entity they name. The kind is part of the identity: a product
// can register one type name as a managed resource and as a data source, and
// the runtime registry carries the kind through the field each registration is
// declared in.
func frameworkRegisteredNames() map[splitlayout.Kind]map[string]struct{} {
	names := make(map[splitlayout.Kind]map[string]struct{})
	for _, kind := range []splitlayout.Kind{
		splitlayout.KindResource,
		splitlayout.KindDataSource,
		splitlayout.KindEphemeral,
		splitlayout.KindListResource,
		splitlayout.KindAction,
	} {
		names[kind] = make(map[string]struct{})
	}
	for _, sp := range providerregistry.ServicePackages() {
		for _, d := range sp.Resources {
			names[splitlayout.KindResource][d.TypeName] = struct{}{}
		}
		for _, d := range sp.DataSources {
			names[splitlayout.KindDataSource][d.TypeName] = struct{}{}
		}
		// Ephemerals, list resources and actions are registered entities too:
		// their names must be recognized, not reported as missing from the
		// SDKv2 provider maps.
		for _, d := range sp.EphemeralResources {
			names[splitlayout.KindEphemeral][d.TypeName] = struct{}{}
		}
		for _, d := range sp.ListResources {
			names[splitlayout.KindListResource][d.TypeName] = struct{}{}
		}
		for _, d := range sp.Actions {
			names[splitlayout.KindAction][d.TypeName] = struct{}{}
		}
	}
	return names
}
