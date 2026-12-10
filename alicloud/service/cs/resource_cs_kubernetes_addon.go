package cs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const ResourceAlicloudCSKubernetesAddon = "resourceAlicloudCSKubernetesAddon"

func ResourceCSKubernetesAddon() *schema.Resource {
	return &schema.Resource{
		Create: resourceCSKubernetesAddonCreate,
		Read:   resourceCSKubernetesAddonRead,
		Update: resourceCSKubernetesAddonUpdate,
		Delete: resourceCSKubernetesAddonDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceCSKubernetesAddonImport,
		},
		Identity: &schema.ResourceIdentity{
			SchemaFunc: func() map[string]*schema.Schema {
				return map[string]*schema.Schema{
					// lintignore: S013
					"cluster_id": {Type: schema.TypeString, RequiredForImport: true},
					// lintignore: S013
					"name": {Type: schema.TypeString, RequiredForImport: true},
				}
			},
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(20 * time.Minute),
			Update: schema.DefaultTimeout(20 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"cluster_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"next_version": {
				Type:       schema.TypeString,
				Computed:   true,
				Deprecated: "Field 'next_version' has been deprecated from provider version 1.273.0. Please use 'next_version' of DataSource 'alicloud_cs_kubernetes_addons' to replace it",
			},
			"can_upgrade": {
				Type:       schema.TypeBool,
				Computed:   true,
				Deprecated: "Field 'can_upgrade' has been deprecated from provider version 1.273.0. Please compare 'next_version' and 'current_version' of DataSource 'alicloud_cs_kubernetes_addons' to replace it",
			},
			"required": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"config": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"cleanup_cloud_resources": {
				Type:     schema.TypeBool,
				Optional: true,
			},
		},
	}
}

func resourceCSKubernetesAddonImport(_ context.Context, d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
	if d.Id() != "" {
		return []*schema.ResourceData{d}, nil
	}
	identity, err := d.Identity()
	if err != nil {
		return nil, fmt.Errorf("error getting identity: %w", err)
	}
	clusterID, ok := identity.GetOk("cluster_id")
	if !ok {
		return nil, fmt.Errorf("expected identity to contain key cluster_id")
	}
	name, ok := identity.GetOk("name")
	if !ok {
		return nil, fmt.Errorf("expected identity to contain key name")
	}
	clusterIDString, ok := clusterID.(string)
	if !ok {
		return nil, fmt.Errorf("expected identity key cluster_id to be a string, was: %T", clusterID)
	}
	nameString, ok := name.(string)
	if !ok {
		return nil, fmt.Errorf("expected identity key name to be a string, was: %T", name)
	}
	d.SetId(fmt.Sprintf("%s:%s", clusterIDString, nameString))
	return []*schema.ResourceData{d}, nil
}

func resourceCSKubernetesAddonConfig(config, addonConfig string) (string, error) {
	localConfig := map[string]interface{}{}
	if config != "" {
		if err := json.Unmarshal([]byte(config), &localConfig); err != nil {
			return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "json config parse error", err)
		}
	}
	remoteConfig, err := convert.ConvertJsonStringToMap(addonConfig)
	if err != nil {
		return "", errs.WrapError(err)
	}
	resultMap := remoteConfig
	if config != "" {
		resultMap = mergeConfigValues(localConfig, remoteConfig)
	}
	result, err := json.Marshal(resultMap)
	if err != nil {
		return "", errs.WrapError(err)
	}
	if string(result) == "{}" {
		return "", nil
	}
	return string(result), nil
}

func resourceCSKubernetesAddonRead(d *schema.ResourceData, meta interface{}) error {
	client, err := meta.(*connectivity.AliyunClient).NewRoaCsClient()
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "InitializeClient", err)
	}
	csClient := CsClient{client}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	addon, err := csClient.DescribeCsKubernetesAddon(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "DescribeCsKubernetesAddon", err)
	}

	d.Set("cluster_id", parts[0])
	d.Set("name", addon.ComponentName)
	d.Set("version", addon.Version)
	d.Set("next_version", addon.NextVersion)
	d.Set("can_upgrade", addon.CanUpgrade)
	d.Set("required", addon.Required)
	if addon.Config != "" {
		config, err := resourceCSKubernetesAddonConfig(d.Get("config").(string), addon.Config)
		if err != nil {
			return err
		}
		if config != "" {
			if err := d.Set("config", config); err != nil {
				return errs.WrapError(err)
			}
		}
	}

	identity, err := d.Identity()
	if err != nil {
		return errs.WrapError(err)
	}
	if err := identity.Set("cluster_id", parts[0]); err != nil {
		return errs.WrapError(err)
	}
	if err := identity.Set("name", addon.ComponentName); err != nil {
		return errs.WrapError(err)
	}

	return nil
}

func resourceCSKubernetesAddonCreate(d *schema.ResourceData, meta interface{}) error {
	clusterId := d.Get("cluster_id").(string)
	name := d.Get("name").(string)

	client, err := meta.(*connectivity.AliyunClient).NewRoaCsClient()
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "InitializeClient", err)
	}
	csClient := CsClient{client}

	d.SetId(fmt.Sprintf("%s%s%s", clusterId, COLON_SEPARATED, name))
	addon, err := csClient.DescribeCsKubernetesAddon(d.Id())
	if err != nil {
		if !errs.NotFoundError(err) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "DescribeCsKubernetesAddonStatus", err)
		} else {
			// Addon not installed
			err := csClient.installAddon(d)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "installAddon", err)
			}

			// double check addon installed
			_, err = csClient.DescribeCsKubernetesAddon(d.Id())
			if errs.NotFoundError(err) {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "installAddon", "Unknown Reason. Please check addon config value type first")
			}
		}
	} else {
		// Addon has been installed
		err = updateAddon(csClient, d, addon)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	return resourceCSKubernetesAddonRead(d, meta)
}

func resourceCSKubernetesAddonUpdate(d *schema.ResourceData, meta interface{}) error {
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	clusterId := parts[0]
	addonName := parts[1]

	client, err := meta.(*connectivity.AliyunClient).NewRoaCsClient()
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "InitializeClient", err)
	}
	csClient := CsClient{client}

	addon, err := csClient.GetCsKubernetesAddonInstance(clusterId, addonName)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "DescribeCsKubernetesAddonStatus", err)
	}

	if addon == nil {
		return errs.WrapError(fmt.Errorf("addon %s not found", d.Id()))
	}

	if d.HasChange("version") || d.HasChange("config") {
		err = updateAddon(csClient, d, addon)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	return resourceCSKubernetesAddonRead(d, meta)
}

func resourceCSKubernetesAddonDelete(d *schema.ResourceData, meta interface{}) error {
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	addonName := parts[1]

	client, err := meta.(*connectivity.AliyunClient).NewRoaCsClient()
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "InitializeClient", err)
	}
	csClient := CsClient{client}

	addon, err := csClient.DescribeCsKubernetesAddon(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "DescribeCsKubernetesAddon", err)
	}

	if addon.Required || !helper.InArray("Uninstall", addon.SupportedActions) {
		log.Printf("[DEBUG] Skip delete system addon %s\n", addonName)
		return nil
	}

	err = csClient.uninstallAddon(d)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "uninstallAddon", err)
	}

	return nil
}

func updateAddon(csClient CsClient, d *schema.ResourceData, addon *Component) error {
	updateVersion, updateConfig, err := needUpgrade(d, addon)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "upgradeAddon", err)
	}

	if updateVersion {
		err := csClient.upgradeAddon(d, updateVersion, updateConfig)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "upgradeAddon", err)
		}
	} else if updateConfig {
		err := csClient.updateAddonConfig(d)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "updateAddonConfig", err)
		}
	}

	return nil
}

func needUpgrade(d *schema.ResourceData, c *Component) (updateVersion bool, updateConfig bool, err error) {
	// Is version changed
	version := d.Get("version").(string)
	if version != "" && c.Version != "" && c.Version != version {
		updateVersion = true
	}

	// Is config changed
	if _, ok := d.GetOk("config"); ok {
		localConfig := map[string]interface{}{}
		err := json.Unmarshal([]byte(d.Get("config").(string)), &localConfig)
		if err != nil {
			return false, false, errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "json config parse error", err)
		}

		if c.Config == "" {
			c.Config = "{}"
		}
		remoteConfig := map[string]interface{}{}
		err = json.Unmarshal([]byte(c.Config), &remoteConfig)
		if err != nil {
			return false, false, errs.WrapErrorf(err, errs.DefaultErrorMsg, ResourceAlicloudCSKubernetesAddon, "json config parse error", err)
		}
		// if localConfig is subset of remoteConfig, do not call update to do action
		updateConfig = !isSubset(localConfig, remoteConfig)
	}
	return
}

// return true if oldMap is subset of newMap
func isSubset(oldMap, newMap map[string]interface{}) bool {
	for key, oldVal := range oldMap {
		newVal, exists := newMap[key]
		if !exists {
			return false
		}
		oldValMap, oldValIsMap := oldVal.(map[string]interface{})
		newValMap, newValIsMap := newVal.(map[string]interface{})
		if oldValIsMap && newValIsMap {
			if !isSubset(oldValMap, newValMap) {
				return false
			}
			continue
		}

		if oldValIsMap != newValIsMap || !reflect.DeepEqual(oldVal, newVal) {
			return false
		}
	}
	return true
}

func mergeConfigValues(oldMap, newMap map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	for key, newValue := range newMap {
		if oldValue, exists := oldMap[key]; exists {
			switch oldValueTyped := oldValue.(type) {
			case map[string]interface{}:
				if newMapTyped, ok := newValue.(map[string]interface{}); ok {
					merged[key] = mergeConfigValues(oldValueTyped, newMapTyped)
					continue
				}
			default:
				merged[key] = newValue
			}
		}
	}

	return merged
}
