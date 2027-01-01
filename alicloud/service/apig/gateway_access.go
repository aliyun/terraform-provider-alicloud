package apig

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func expandGatewayAccess(d *schema.ResourceData) map[string]interface{} {
	config := map[string]interface{}{}
	if v, ok := d.GetOk("network_access_config.0.type"); ok {
		config["type"] = v
	}
	if v, ok := d.GetOk("network_access_config.0.endpoint_security_group_id"); ok {
		config["endpointSecurityGroupId"] = v
	}
	if len(config) == 0 {
		return nil
	}
	return config
}

func flattenGatewayAccess(raw map[string]interface{}) []map[string]interface{} {
	access, _ := raw["networkAccessConfig"].(map[string]interface{})
	kind, _ := access["type"].(string)
	if kind == "" {
		return nil
	}
	config := map[string]interface{}{"type": kind}
	id, _ := access["endpointSecurityGroupId"].(string)
	if id == "" {
		link, _ := raw["privateLink"].(map[string]interface{})
		id, _ = link["endpointSecurityGroupId"].(string)
	}
	if id != "" {
		config["endpoint_security_group_id"] = id
	}
	return []map[string]interface{}{config}
}

func readGatewayPrivateLink(d *schema.ResourceData, raw map[string]interface{}) error {
	link, _ := raw["privateLink"].(map[string]interface{})
	domain, _ := link["endpointDomain"].(string)
	stage, _ := link["stage"].(string)
	if err := d.Set("private_link_endpoint_domain", domain); err != nil {
		return err
	}
	return d.Set("private_link_stage", stage)
}
