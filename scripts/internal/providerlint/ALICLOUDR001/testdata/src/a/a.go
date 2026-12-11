package a

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

const constantKey = "constant_key"

func constantKeys(d *schema.ResourceData) {
	d.Set("literal", nil)
	d.Set(constantKey, nil)
	d.Set("constant_"+"expression", nil)
}

func rangeKeys(d *schema.ResourceData, values map[string]interface{}) {
	for key, value := range values {
		d.Set(key, value)
	}
	for key := range map[string]string{"key": "value"} {
		d.Set(key, nil)
	}
}

func dynamicKeys(d *schema.ResourceData, key string, keys []string) {
	d.Set(key, nil)     // want `ALICLOUDR001: ResourceData.Set\(\) key argument should be string literal or constant, or a string map range key`
	d.Set(keys[0], nil) // want `ALICLOUDR001: ResourceData.Set\(\) key argument should be string literal or constant, or a string map range key`
	var variable = "variable"
	d.Set(variable, nil) // want `ALICLOUDR001: ResourceData.Set\(\) key argument should be string literal or constant, or a string map range key`
}

// lintignore: ALICLOUDR001
func ignored(d *schema.ResourceData, key string) {
	d.Set(key, nil)
}
