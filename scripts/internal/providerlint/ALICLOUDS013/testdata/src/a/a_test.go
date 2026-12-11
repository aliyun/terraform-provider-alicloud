package a

import sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

var testSchemas = map[string]*sdkschema.Schema{
	"fixture": {Type: sdkschema.TypeString},
}
