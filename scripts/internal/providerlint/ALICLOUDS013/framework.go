package ALICLOUDS013

import (
	"go/types"
	"strings"
)

const (
	frameworkDataSourceSchemaImport = "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	frameworkProviderSchemaImport   = "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	frameworkResourceSchemaImport   = "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	frameworkIdentitySchemaImport   = "github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
)

func frameworkSchemaMapFamily(value types.Type) schemaFamily {
	named, ok := types.Unalias(value).(*types.Named)
	if !ok || named.Obj().Name() != "Attribute" || named.Obj().Pkg() == nil {
		return schemaFamilyUnknown
	}
	switch named.Obj().Pkg().Path() {
	case frameworkDataSourceSchemaImport, frameworkProviderSchemaImport, frameworkResourceSchemaImport:
		return schemaFamilyFramework
	case frameworkIdentitySchemaImport:
		return schemaFamilyFrameworkIdentity
	default:
		return schemaFamilyUnknown
	}
}

func isFrameworkSchemaLiteral(expression types.Type, family schemaFamily) bool {
	named := namedType(expression)
	if named == nil || named.Obj().Pkg() == nil || !strings.HasSuffix(named.Obj().Name(), "Attribute") {
		return false
	}
	importPath := named.Obj().Pkg().Path()
	if family == schemaFamilyFrameworkIdentity {
		return importPath == frameworkIdentitySchemaImport
	}
	switch importPath {
	case frameworkDataSourceSchemaImport, frameworkProviderSchemaImport, frameworkResourceSchemaImport:
		return true
	default:
		return false
	}
}
