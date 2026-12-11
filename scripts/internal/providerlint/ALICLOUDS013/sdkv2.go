package ALICLOUDS013

import "go/types"

const sdkv2SchemaImport = "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func sdkv2SchemaMapFamily(value types.Type) schemaFamily {
	pointer, ok := types.Unalias(value).(*types.Pointer)
	if !ok {
		return schemaFamilyUnknown
	}
	if isNamedType(pointer.Elem(), sdkv2SchemaImport, "Schema") {
		return schemaFamilySDKv2
	}
	return schemaFamilyUnknown
}

func isSDKv2SchemaLiteral(expression types.Type) bool {
	return isNamedType(expression, sdkv2SchemaImport, "Schema")
}
