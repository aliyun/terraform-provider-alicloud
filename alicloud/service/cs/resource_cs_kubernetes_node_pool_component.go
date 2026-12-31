package cs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"reflect"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func nodePoolComponentsSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"name": {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validators.StringLenAtLeast(1),
				},
				"version": {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validators.StringLenAtLeast(1),
				},
				"config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"custom_config": {
								Type:             schema.TypeString,
								Optional:         true,
								ValidateFunc:     validateNodePoolComponentCustomConfig,
								DiffSuppressFunc: nodePoolComponentConfigDiffSuppress,
							},
						},
					},
				},
			},
		},
	}
}

func validateNodePoolComponentCustomConfig(value interface{}, key string) ([]string, []error) {
	raw, ok := value.(string)
	if !ok {
		return nil, []error{fmt.Errorf("%q must be a string", key)}
	}
	if _, err := parseNodePoolComponentCustomConfig(raw); err != nil {
		return nil, []error{fmt.Errorf("%q: %w", key, err)}
	}
	return nil, nil
}

func nodePoolComponentConfigDiffSuppress(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	oldConfig, err := parseNodePoolComponentCustomConfig(oldValue)
	if err != nil {
		return false
	}
	newConfig, err := parseNodePoolComponentCustomConfig(newValue)
	if err != nil {
		return false
	}
	return nodePoolComponentConfigsEqual(oldConfig, newConfig)
}

type nodePoolComponent struct {
	Name         string
	Version      string
	HasConfig    bool
	CustomConfig map[string]interface{}
}

type nodePoolComponentUpdate struct {
	Old nodePoolComponent
	New nodePoolComponent
}

type nodePoolComponentChanges struct {
	Add    []nodePoolComponent
	Update []nodePoolComponentUpdate
	Remove []string
}

func parseNodePoolComponentCustomConfig(raw string) (map[string]interface{}, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]interface{}{}, nil
	}

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid custom_config JSON: %w", err)
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("invalid custom_config JSON: unexpected trailing data")
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("custom_config must be a JSON object")
	}
	canonical, err := canonicalizeNodePoolComponentValue(object)
	if err != nil {
		return nil, err
	}
	return canonical.(map[string]interface{}), nil
}

func canonicalizeNodePoolComponentValue(value interface{}) (interface{}, error) {
	switch typed := value.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{}, len(typed))
		for key, child := range typed {
			canonical, err := canonicalizeNodePoolComponentValue(child)
			if err != nil {
				return nil, err
			}
			result[key] = canonical
		}
		return result, nil
	case []interface{}:
		result := make([]interface{}, len(typed))
		for i, child := range typed {
			canonical, err := canonicalizeNodePoolComponentValue(child)
			if err != nil {
				return nil, err
			}
			result[i] = canonical
		}
		return result, nil
	case json.Number:
		number, ok := new(big.Rat).SetString(typed.String())
		if !ok {
			return nil, fmt.Errorf("invalid JSON number %q", typed.String())
		}
		return json.Number(number.RatString()), nil
	default:
		return value, nil
	}
}

func nodePoolComponentConfigsEqual(a, b map[string]interface{}) bool {
	return reflect.DeepEqual(a, b)
}

func nodePoolComponentConfigEqual(oldComponent, newComponent nodePoolComponent) bool {
	if oldComponent.HasConfig != newComponent.HasConfig {
		return false
	}
	if !oldComponent.HasConfig {
		return true
	}
	return nodePoolComponentConfigsEqual(oldComponent.CustomConfig, newComponent.CustomConfig)
}

func parseNodePoolComponents(raw interface{}) ([]nodePoolComponent, error) {
	items, err := nodePoolComponentList(raw)
	if err != nil {
		return nil, err
	}
	components := make([]nodePoolComponent, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for index, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("node_components.%d must be an object", index)
		}
		name, _ := itemMap["name"].(string)
		version, _ := itemMap["version"].(string)
		if name == "" {
			return nil, fmt.Errorf("node_components.%d.name must not be empty", index)
		}
		if version == "" {
			return nil, fmt.Errorf("node_components.%d.version must not be empty", index)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("duplicate node component name %q", name)
		}
		seen[name] = struct{}{}

		component := nodePoolComponent{Name: name, Version: version}
		configBlocks, err := nodePoolComponentList(itemMap["config"])
		if err != nil {
			return nil, fmt.Errorf("node_components.%d.config: %w", index, err)
		}
		if len(configBlocks) > 1 {
			return nil, fmt.Errorf("node_components.%d.config must contain at most one block", index)
		}
		if len(configBlocks) == 1 {
			configMap, ok := configBlocks[0].(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("node_components.%d.config must be an object", index)
			}
			customConfigRaw := ""
			if rawValue, exists := configMap["custom_config"]; exists && rawValue != nil {
				customConfig, ok := rawValue.(string)
				if !ok {
					return nil, fmt.Errorf("node_components.%d.config.custom_config must be a string", index)
				}
				customConfigRaw = customConfig
			}
			customConfig, err := parseNodePoolComponentCustomConfig(customConfigRaw)
			if err != nil {
				return nil, fmt.Errorf("node_components.%d.config.custom_config: %w", index, err)
			}
			component.HasConfig = true
			component.CustomConfig = customConfig
		}
		components = append(components, component)
	}
	return components, nil
}

func nodePoolComponentList(raw interface{}) ([]interface{}, error) {
	switch typed := raw.(type) {
	case nil:
		return nil, nil
	case []interface{}:
		return typed, nil
	default:
		return nil, fmt.Errorf("expected a list, got %T", raw)
	}
}

func expandNodePoolComponents(raw interface{}) ([]map[string]interface{}, error) {
	components, err := parseNodePoolComponents(raw)
	if err != nil {
		return nil, err
	}
	return expandParsedNodePoolComponents(components), nil
}

func expandParsedNodePoolComponents(components []nodePoolComponent) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(components))
	for _, component := range components {
		item := map[string]interface{}{
			"name":    component.Name,
			"version": component.Version,
		}
		if component.HasConfig {
			item["config"] = map[string]interface{}{
				"custom_config": component.CustomConfig,
			}
		}
		result = append(result, item)
	}
	return result
}

func diffNodePoolComponents(oldRaw, newRaw interface{}) (nodePoolComponentChanges, error) {
	oldComponents, err := parseNodePoolComponents(oldRaw)
	if err != nil {
		return nodePoolComponentChanges{}, err
	}
	newComponents, err := parseNodePoolComponents(newRaw)
	if err != nil {
		return nodePoolComponentChanges{}, err
	}
	oldByName := make(map[string]nodePoolComponent, len(oldComponents))
	newByName := make(map[string]nodePoolComponent, len(newComponents))
	for _, component := range oldComponents {
		oldByName[component.Name] = component
	}
	for _, component := range newComponents {
		newByName[component.Name] = component
	}

	changes := nodePoolComponentChanges{}
	for _, component := range newComponents {
		oldComponent, exists := oldByName[component.Name]
		if !exists {
			changes.Add = append(changes.Add, component)
			continue
		}
		if oldComponent.Version != component.Version || !nodePoolComponentConfigEqual(oldComponent, component) {
			changes.Update = append(changes.Update, nodePoolComponentUpdate{
				Old: oldComponent,
				New: component,
			})
		}
	}
	for _, component := range oldComponents {
		if _, exists := newByName[component.Name]; !exists {
			changes.Remove = append(changes.Remove, component.Name)
		}
	}
	return changes, nil
}

func nodePoolComponentUpdatePayload(update nodePoolComponentUpdate) map[string]interface{} {
	payload := map[string]interface{}{
		"version": update.New.Version,
	}
	if nodePoolComponentConfigEqual(update.Old, update.New) {
		return payload
	}
	customConfig := update.New.CustomConfig
	if !update.New.HasConfig || customConfig == nil {
		customConfig = map[string]interface{}{}
	}
	payload["config"] = map[string]interface{}{
		"custom_config": customConfig,
	}
	return payload
}

func flattenNodePoolComponents(raw interface{}, managed []nodePoolComponent) ([]map[string]interface{}, error) {
	items, err := nodePoolComponentList(raw)
	if err != nil {
		return nil, err
	}
	remoteByName := make(map[string]map[string]interface{}, len(items))
	for index, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("remote node_components.%d must be an object", index)
		}
		name, _ := itemMap["name"].(string)
		if name != "" {
			remoteByName[name] = itemMap
		}
	}

	result := make([]map[string]interface{}, 0, len(managed))
	for _, component := range managed {
		remote, exists := remoteByName[component.Name]
		if !exists {
			continue
		}
		version, _ := remote["version"].(string)
		item := map[string]interface{}{
			"name":    component.Name,
			"version": version,
		}
		if component.HasConfig {
			customConfig, err := remoteNodePoolComponentCustomConfig(remote["config"])
			if err != nil {
				return nil, fmt.Errorf("node component %q config: %w", component.Name, err)
			}
			item["config"] = []interface{}{map[string]interface{}{
				"custom_config": customConfig,
			}}
		}
		result = append(result, item)
	}
	return result, nil
}

func remoteNodePoolComponentCustomConfig(raw interface{}) (string, error) {
	if raw == nil {
		return "{}", nil
	}
	config, ok := raw.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("expected an object, got %T", raw)
	}
	customConfig, exists := config["custom_config"]
	if !exists || customConfig == nil {
		return "{}", nil
	}
	object, ok := customConfig.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("custom_config must be an object, got %T", customConfig)
	}
	encoded, err := json.Marshal(object)
	if err != nil {
		return "", fmt.Errorf("encode custom_config: %w", err)
	}
	return string(encoded), nil
}

type nodePoolComponentOperator interface {
	CreateInstances(d *schema.ResourceData, components []map[string]interface{}, deadline time.Time) error
	UpdateInstance(d *schema.ResourceData, name string, payload map[string]interface{}, deadline time.Time) error
	DeleteInstance(d *schema.ResourceData, name string, deadline time.Time) error
}

func reconcileNodePoolComponents(d *schema.ResourceData, operator nodePoolComponentOperator, oldRaw, newRaw interface{}, deadline time.Time) error {
	changes, err := diffNodePoolComponents(oldRaw, newRaw)
	if err != nil {
		return err
	}
	checkDeadline := func() error {
		if time.Until(deadline) <= 0 {
			return fmt.Errorf("node components update timeout exceeded")
		}
		return nil
	}
	if len(changes.Add) > 0 {
		if err := checkDeadline(); err != nil {
			return err
		}
		if err := operator.CreateInstances(d, expandParsedNodePoolComponents(changes.Add), deadline); err != nil {
			return fmt.Errorf("install node components: %w", err)
		}
	}
	for _, update := range changes.Update {
		if err := checkDeadline(); err != nil {
			return err
		}
		if err := operator.UpdateInstance(d, update.New.Name, nodePoolComponentUpdatePayload(update), deadline); err != nil {
			return fmt.Errorf("update node component %q: %w", update.New.Name, err)
		}
	}
	for _, name := range changes.Remove {
		if err := checkDeadline(); err != nil {
			return err
		}
		if err := operator.DeleteInstance(d, name, deadline); err != nil {
			return fmt.Errorf("uninstall node component %q: %w", name, err)
		}
	}
	return nil
}

type ackNodePoolComponentOperator struct {
	client *tfclient.AliyunClient
}

func (o *ackNodePoolComponentOperator) CreateInstances(d *schema.ResourceData, components []map[string]interface{}, deadline time.Time) error {
	action, err := nodePoolComponentActionPath(d.Id(), "")
	if err != nil {
		return err
	}
	body := map[string]interface{}{"components": components}
	response, err := nodePoolComponentRequest(deadline, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return o.client.RoaPost("CS", "2015-12-15", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return o.waitForTask(d, response, deadline)
}

func (o *ackNodePoolComponentOperator) UpdateInstance(d *schema.ResourceData, name string, payload map[string]interface{}, deadline time.Time) error {
	action, err := nodePoolComponentActionPath(d.Id(), name)
	if err != nil {
		return err
	}
	response, err := nodePoolComponentRequest(deadline, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return o.client.RoaPut("CS", "2015-12-15", action, map[string]*string{}, nil, payload, false)
	})
	logs.AddDebug(action, response, payload)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return o.waitForTask(d, response, deadline)
}

func (o *ackNodePoolComponentOperator) DeleteInstance(d *schema.ResourceData, name string, deadline time.Time) error {
	action, err := nodePoolComponentActionPath(d.Id(), name)
	if err != nil {
		return err
	}
	response, err := nodePoolComponentRequest(deadline, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return o.client.RoaDelete("CS", "2015-12-15", action, map[string]*string{}, nil, nil, false)
	})
	logs.AddDebug(action, response)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return o.waitForTask(d, response, deadline)
}

func nodePoolComponentActionPath(resourceID, name string) (string, error) {
	parts := strings.Split(resourceID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid node pool resource id %q", resourceID)
	}
	action := fmt.Sprintf("/clusters/%s/nodepools/%s/component_instances", parts[0], parts[1])
	if name != "" {
		action += "/" + url.PathEscape(name)
	}
	return action, nil
}

func nodePoolComponentRequest(deadline time.Time, policy helper.RetryPolicy, request func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	timeout := time.Until(deadline)
	if timeout <= 0 {
		return nil, fmt.Errorf("node components update timeout exceeded")
	}
	return helper.RetryWithPolicy(context.Background(), timeout, policy, request)
}

func parseNodePoolComponentTaskID(response map[string]interface{}) (string, error) {
	taskID, ok := response["task_id"].(string)
	if !ok || strings.TrimSpace(taskID) == "" {
		return "", fmt.Errorf("node component response missing task_id")
	}
	return taskID, nil
}

func (o *ackNodePoolComponentOperator) waitForTask(d *schema.ResourceData, response map[string]interface{}, deadline time.Time) error {
	if _, err := parseNodePoolComponentTaskID(response); err != nil {
		return err
	}
	timeout := time.Until(deadline)
	if timeout <= 0 {
		return fmt.Errorf("node components update timeout exceeded")
	}
	ackServiceV2 := AckServiceV2{o.client}
	stateConf := helper.BuildStateConf([]string{}, []string{"success"}, timeout, 5*time.Second, ackServiceV2.DescribeAsyncAckNodepoolStateRefreshFunc(d, response, "$.state", []string{"fail", "failed"}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg+"task detail: %v", d.Id(), jobDetail)
	}
	return nil
}
