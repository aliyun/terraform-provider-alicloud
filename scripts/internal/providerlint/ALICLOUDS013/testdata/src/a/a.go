package a

import (
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var sdkSchemas = map[string]*sdkschema.Schema{
	"identity":          {Type: sdkschema.TypeString, RequiredForImport: true},
	"optional identity": {Type: sdkschema.TypeString, OptionalForImport: true},
	"required":          {Required: true},
	"optional":          {Optional: true},
	"computed":          {Computed: true},
	"explicit":          &sdkschema.Schema{RequiredForImport: true},
	"broken":            {Type: sdkschema.TypeString}, // want "ALICLOUDS013: schema should configure one of Computed, Optional, Required, RequiredForImport, or OptionalForImport"
	// lintignore: ALICLOUDS013
	"ignored": {Type: sdkschema.TypeString},
	// lintignore: S006
	"not ignored": {Type: sdkschema.TypeString}, // want "ALICLOUDS013: schema should configure one of Computed, Optional, Required, RequiredForImport, or OptionalForImport"
}

var resourceAttributes = map[string]fwschema.Attribute{
	"computed": fwschema.StringAttribute{Computed: true},
	"broken":   fwschema.StringAttribute{Description: "missing behavior"}, // want "ALICLOUDS013: schema should configure one of Computed, Optional, or Required"
}

var dataSourceAttributes = map[string]dsschema.Attribute{
	"optional": dsschema.StringAttribute{Optional: true},
}

var providerAttributes = map[string]providerschema.Attribute{
	"required": providerschema.StringAttribute{Required: true},
}

var identityAttributes = map[string]identityschema.Attribute{
	"id":         identityschema.StringAttribute{RequiredForImport: true},
	"optionalId": identityschema.StringAttribute{OptionalForImport: true},
	"broken":     identityschema.StringAttribute{Description: "missing behavior"}, // want "ALICLOUDS013: schema should configure one of Computed, Optional, Required, RequiredForImport, or OptionalForImport"
}

var values = map[string]string{
	"broken": "not a provider schema",
}
