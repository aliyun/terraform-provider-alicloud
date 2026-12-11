// lintignore: ALICLOUDS013
package b

import sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

var schemas = map[string]*sdkschema.Schema{
	"ignored": {Type: sdkschema.TypeString},
}
