package polardb

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func polarDBEndpointRawConfigKeys(d *schema.ResourceData) (map[string]struct{}, bool) {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("endpoint_config") {
		return nil, false
	}
	rawEndpointConfig := rawConfig.GetAttr("endpoint_config")
	if !rawEndpointConfig.IsKnown() || rawEndpointConfig.IsNull() || (!rawEndpointConfig.Type().IsMapType() && !rawEndpointConfig.Type().IsObjectType()) {
		return nil, false
	}
	keys := make(map[string]struct{})
	iterator := rawEndpointConfig.ElementIterator()
	for iterator.Next() {
		key, _ := iterator.Element()
		keys[key.AsString()] = struct{}{}
	}
	return keys, true
}

func suppressPolarDBEndpointUnmanagedConfigDiff(k, oldValue, newValue string, d *schema.ResourceData) bool {
	keys, ok := polarDBEndpointRawConfigKeys(d)
	if !ok {
		return false
	}
	if k == "endpoint_config.%" {
		return true
	}
	if !strings.HasPrefix(k, "endpoint_config.") {
		return false
	}
	_, managed := keys[strings.TrimPrefix(k, "endpoint_config.")]
	if !managed {
		return true
	}
	if k == "endpoint_config.NodesWeight" {
		if _, ok := decodePolarDBEndpointJSONObject(oldValue); !ok {
			return false
		}
		if _, ok := decodePolarDBEndpointJSONObject(newValue); !ok {
			return false
		}
		oldConfig, oldErr := normalizePolarDBEndpointConfigJSON(`{"NodesWeight":` + oldValue + `}`)
		newConfig, newErr := normalizePolarDBEndpointConfigJSON(`{"NodesWeight":` + newValue + `}`)
		if oldErr != nil || newErr != nil {
			return false
		}
		equivalent, err := helper.CompareJsonTemplateAreEquivalent(oldConfig, newConfig)
		return err == nil && equivalent
	}
	return false
}

func flattenPolarDBEndpointConfig(config map[string]interface{}) (map[string]interface{}, error) {
	flattened := make(map[string]interface{}, len(config))
	for key, value := range config {
		if _, ok := value.(string); ok {
			flattened[key] = value
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		flattened[key] = string(encoded)
	}
	return flattened, nil
}

func decodePolarDBEndpointJSON(value string, target interface{}) error {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}

func decodePolarDBEndpointJSONObject(value string) (map[string]interface{}, bool) {
	var decoded interface{}
	if err := decodePolarDBEndpointJSON(value, &decoded); err != nil {
		return nil, false
	}
	object, ok := decoded.(map[string]interface{})
	return object, ok
}

func expandPolarDBEndpointConfig(config map[string]interface{}) (map[string]interface{}, error) {
	expanded := make(map[string]interface{}, len(config))
	for key, value := range config {
		if key != "NodesWeight" {
			expanded[key] = value
			continue
		}
		text, ok := value.(string)
		if !ok {
			expanded[key] = value
			continue
		}
		if nodesWeight, ok := decodePolarDBEndpointJSONObject(text); ok {
			expanded[key] = nodesWeight
			continue
		}
		expanded[key] = value
	}
	return expanded, nil
}

func ResourceEndpoint() *schema.Resource {
	return &schema.Resource{
		Create: resourceEndpointCreate,
		Read:   resourceEndpointRead,
		Update: resourceEndpointUpdate,
		Delete: resourceEndpointDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"db_cluster_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"endpoint_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Custom", "Primary", "Cluster", "DynamoDB"}, false),
				Default:      "Custom",
			},
			"nodes": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"read_write_mode": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"ReadWrite", "ReadOnly"}, false),
				Optional:     true,
				Computed:     true,
			},
			"auto_add_new_nodes": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enable", "Disable"}, false),
				Optional:     true,
				Computed:     true,
			},
			// lintignore: S006
			"endpoint_config": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: suppressPolarDBEndpointUnmanagedConfigDiff,
			},
			"scc_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"on", "off"}, false),
			},
			"ssl_enabled": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enable", "Disable", "Update"}, false),
				Optional:     true,
			},
			"ssl_connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"net_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Public", "Private", "Inner"}, false),
			},
			"ssl_expire_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_auto_rotate": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enable", "Disable"}, false),
			},
			"ssl_certificate_url": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"db_endpoint_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"db_endpoint_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"connection_prefix": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile(`^[a-z][a-z0-9\\-]{4,28}[a-z0-9]$`), "The prefix must be 6 to 30 characters in length, and can contain lowercase letters, digits, and hyphens (-),  must start with a letter and end with a digit or letter."),
			},
			"port": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
		},
	}
}

func resourceEndpointCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	clusterId := d.Get("db_cluster_id").(string)
	endpointType := d.Get("endpoint_type").(string)
	dbEndpointDescription := d.Get("db_endpoint_description").(string)
	request := polardb.CreateCreateDBClusterEndpointRequest()
	request.RegionId = client.RegionId
	request.DBClusterId = clusterId
	request.EndpointType = endpointType
	request.DBEndpointDescription = dbEndpointDescription
	if nodes, ok := d.GetOk("nodes"); ok {
		nodes := convert.ExpandStringList(nodes.(*schema.Set).List())
		dbNodes := strings.Join(nodes, ",")
		request.Nodes = dbNodes
	}
	if readWriteMode, ok := d.GetOk("read_write_mode"); ok {
		request.ReadWriteMode = readWriteMode.(string)
	}
	if autoAddNewNodes, ok := d.GetOk("auto_add_new_nodes"); ok {
		request.AutoAddNewNodes = autoAddNewNodes.(string)
	}
	if endpointConfig, ok := d.GetOk("endpoint_config"); ok {
		expanded, err := expandPolarDBEndpointConfig(endpointConfig.(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		encoded, err := json.Marshal(expanded)
		if err != nil {
			return errs.WrapError(err)
		}
		request.EndpointConfig = string(encoded)
	}
	if sccMode, ok := d.GetOk("scc_mode"); ok {
		request.SccMode = strings.ToLower(sccMode.(string))
	}

	enpoints, err := polarDBService.DescribePolarDBInstanceNetInfo(clusterId)
	if err != nil {
		return errs.WrapError(err)
	}
	oldEndpoints := make([]interface{}, 0)
	for _, value := range enpoints {
		oldEndpoints = append(oldEndpoints, value.DBEndpointId)
	}
	oldEndpointIds := schema.NewSet(schema.HashString, oldEndpoints)

	var raw interface{}
	err = retry.Retry(8*time.Minute, func() *retry.RetryError {
		raw, err = client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.CreateDBClusterEndpoint(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OperationDeniedDBStatus) ||
				errs.IsExpectedErrors(err, []string{"ClusterEndpoint.StatusNotValid"}) {
				return retry.RetryableError(err)
			}

			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_endpoint", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	dbEndpointId, err := polarDBService.WaitForPolarDBEndpoints(d, Active, oldEndpointIds, DefaultTimeoutMedium)
	if err != nil {
		return errs.WrapError(err)
	}
	d.SetId(fmt.Sprintf("%s%s%s", clusterId, COLON_SEPARATED, dbEndpointId))

	return resourceEndpointUpdate(d, meta)
}

func resourceEndpointRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}
	parts, errParse := helper.ParseResourceId(d.Id(), 2)
	if errParse != nil {
		return errs.WrapError(errParse)
	}
	dbClusterId := parts[0]
	dbEndpointId := parts[1]
	object, err := polarDBService.DescribePolarDBClusterEndpoint(d.Id())

	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("db_cluster_id", dbClusterId)
	d.Set("db_endpoint_id", dbEndpointId)
	d.Set("endpoint_type", object.EndpointType)
	d.Set("db_endpoint_description", object.DBEndpointDescription)
	nodes := strings.Split(object.Nodes, ",")
	d.Set("nodes", nodes)

	var autoAddNewNodes string
	var readWriteMode string
	if object.EndpointType == "Primary" {
		autoAddNewNodes = "Disable"
		readWriteMode = "ReadWrite"
	} else {
		autoAddNewNodes = object.AutoAddNewNodes
		readWriteMode = object.ReadWriteMode
	}
	d.Set("auto_add_new_nodes", autoAddNewNodes)
	d.Set("read_write_mode", readWriteMode)
	if err := d.Set("scc_mode", strings.ToLower(object.SccMode)); err != nil {
		return errs.WrapError(err)
	}

	managedKeys := make(map[string]struct{})
	hasManagedConfig := false
	documentedConfig := make(map[string]interface{})
	if documented, ok := d.GetOk("endpoint_config"); ok {
		hasManagedConfig = true
		documentedConfig = documented.(map[string]interface{})
		for key := range documentedConfig {
			managedKeys[key] = struct{}{}
		}
	}
	rawKeys, hasRawConfig := polarDBEndpointRawConfigKeys(d)
	if hasRawConfig {
		hasManagedConfig = true
		for key := range rawKeys {
			managedKeys[key] = struct{}{}
		}
	}
	endpointConfig := make(map[string]interface{})
	if object.EndpointConfig != "" {
		if err := decodePolarDBEndpointJSON(object.EndpointConfig, &endpointConfig); err != nil {
			if hasRawConfig && len(rawKeys) > 0 {
				return errs.WrapError(err)
			}
			hasManagedConfig = false
			endpointConfig = make(map[string]interface{}, len(documentedConfig))
			for key, value := range documentedConfig {
				endpointConfig[key] = value
			}
		}
	}
	if endpointConfig == nil {
		endpointConfig = make(map[string]interface{})
	}
	if hasManagedConfig && len(managedKeys) > 0 {
		managedConfig := make(map[string]interface{})
		for key := range managedKeys {
			if value, ok := endpointConfig[key]; ok {
				managedConfig[key] = value
			}
		}
		endpointConfig = managedConfig
	}
	flattenedEndpointConfig, err := flattenPolarDBEndpointConfig(endpointConfig)
	if err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("endpoint_config", flattenedEndpointConfig); err != nil {
		return errs.WrapError(err)
	}

	dbClusterSSL, err := polarDBService.DescribePolarDBClusterSSL(d)

	var sslConnectionString string
	var sslExpireTime string
	var sslEnabled string
	if len(dbClusterSSL.Items) < 1 {
		sslConnectionString = ""
		sslExpireTime = ""
		sslEnabled = ""
	} else if len(dbClusterSSL.Items) == 1 && dbClusterSSL.Items[0].DBEndpointId == "" {
		sslConnectionString = dbClusterSSL.Items[0].SSLConnectionString
		sslExpireTime = dbClusterSSL.Items[0].SSLExpireTime
		sslEnabled = convertPolarDBSSLEnableResponse(dbClusterSSL.Items[0].SSLEnabled)
	} else {
		for _, item := range dbClusterSSL.Items {
			if item.DBEndpointId == dbEndpointId {
				sslConnectionString = item.SSLConnectionString
				sslExpireTime = item.SSLExpireTime
				sslEnabled = convertPolarDBSSLEnableResponse(item.SSLEnabled)
			}
		}
	}
	sslAutoRotate := dbClusterSSL.SSLAutoRotate

	if err := d.Set("ssl_connection_string", sslConnectionString); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("ssl_expire_time", sslExpireTime); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("ssl_auto_rotate", sslAutoRotate); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("ssl_enabled", sslEnabled); err != nil {
		return errs.WrapError(err)
	}
	polarDBService.fillingPolarDBEndpointSslCertificateUrl(sslEnabled, d)

	privateAdress, err := polarDBService.DescribePolarDBConnectionV2(d.Id(), "Private")

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound"}) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("port", privateAdress.Port)
	prefix := strings.Split(privateAdress.ConnectionString, ".")
	d.Set("connection_prefix", prefix[0])

	return nil
}

func resourceEndpointUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	dbClusterId := parts[0]
	dbEndpointId := parts[1]

	if d.HasChanges("nodes", "read_write_mode", "auto_add_new_nodes", "endpoint_config", "scc_mode", "db_endpoint_description") {
		modifyEndpointRequest := polardb.CreateModifyDBClusterEndpointRequest()
		modifyEndpointRequest.RegionId = client.RegionId
		modifyEndpointRequest.DBClusterId = dbClusterId
		modifyEndpointRequest.DBEndpointId = dbEndpointId

		configItem := make(map[string]string)
		if d.HasChange("nodes") {
			nodes := convert.ExpandStringList(d.Get("nodes").(*schema.Set).List())
			dbNodes := strings.Join(nodes, ",")
			modifyEndpointRequest.Nodes = dbNodes
			configItem["Nodes"] = dbNodes
		}
		if d.HasChange("read_write_mode") {
			modifyEndpointRequest.ReadWriteMode = d.Get("read_write_mode").(string)
			configItem["ReadWriteMode"] = d.Get("read_write_mode").(string)
		}
		if d.HasChange("auto_add_new_nodes") {
			modifyEndpointRequest.AutoAddNewNodes = d.Get("auto_add_new_nodes").(string)
			configItem["AutoAddNewNodes"] = d.Get("auto_add_new_nodes").(string)
		}
		if d.HasChange("endpoint_config") {
			endpointConfigValue := d.Get("endpoint_config")
			if keys, ok := polarDBEndpointRawConfigKeys(d); ok {
				currentConfig := endpointConfigValue.(map[string]interface{})
				managedConfig := make(map[string]interface{})
				for key := range keys {
					if value, exists := currentConfig[key]; exists {
						managedConfig[key] = value
					}
				}
				endpointConfigValue = managedConfig
			}
			expandedEndpointConfig, err := expandPolarDBEndpointConfig(endpointConfigValue.(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}
			endpointConfig, err := json.Marshal(expandedEndpointConfig)
			if err != nil {
				return errs.WrapError(err)
			}
			modifyEndpointRequest.EndpointConfig = string(endpointConfig)
			configItem["EndpointConfig"] = string(endpointConfig)
		}
		if d.HasChange("scc_mode") {
			sccMode := strings.ToLower(d.Get("scc_mode").(string))
			modifyEndpointRequest.SccMode = sccMode
			configItem["SccMode"] = sccMode
		}
		if d.HasChange("db_endpoint_description") {
			modifyEndpointRequest.DBEndpointDescription = d.Get("db_endpoint_description").(string)
			configItem["DBEndpointDescription"] = d.Get("db_endpoint_description").(string)
		}
		if err := retry.Retry(8*time.Minute, func() *retry.RetryError {
			raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
				return polarDBClient.ModifyDBClusterEndpoint(modifyEndpointRequest)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"EndpointStatus.NotSupport", "OperationDenied.DBClusterStatus", "MaxscaleCheckResult.Code"}) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(modifyEndpointRequest.GetActionName(), raw, modifyEndpointRequest.RpcRequest, modifyEndpointRequest)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyEndpointRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}

		// wait cluster endpoint config modified
		if err := polarDBService.WaitPolardbEndpointConfigEffect(
			d.Id(), configItem, DefaultTimeoutMedium); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChanges("connection_prefix", "port") {
		request := polardb.CreateModifyDBEndpointAddressRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = parts[0]
		request.DBEndpointId = parts[1]
		object, err := polarDBService.DescribePolarDBConnectionV2(d.Id(), "Private")
		if err != nil {
			return errs.WrapError(err)
		}

		request.NetType = "Private"
		request.ConnectionStringPrefix = d.Get("connection_prefix").(string)
		request.Port = d.Get("port").(string)
		prefix := strings.Split(object.ConnectionString, ".")
		if (request.Port != "" && request.Port != object.Port) || (request.ConnectionStringPrefix != "" && request.ConnectionStringPrefix != prefix[0]) {
			if err := retry.Retry(8*time.Minute, func() *retry.RetryError {
				raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
					return polarDBClient.ModifyDBEndpointAddress(request)
				})
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"EndpointStatus.NotSupport", "OperationDenied.DBClusterStatus", "MaxscaleCheckResult.Code"}) {
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
				return nil
			}); err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}

			// wait instance connection_prefix modify success
			if err := polarDBService.WaitForPolarDBConnectionPrefix(d.Id(), request.ConnectionStringPrefix, request.Port, "Private", DefaultTimeoutMedium); err != nil {
				return errs.WrapError(err)
			}
		}
	}

	if d.HasChanges("ssl_enabled", "ssl_auto_rotate") {
		if d.Get("ssl_enabled") == "" && d.Get("net_type") != "" {
			return errs.WrapErrorf(errs.Error("Need to specify ssl_enabled as Enable or Disable, if you want to modify the net_type."), errs.DefaultErrorMsg, d.Id(), "ModifyDBClusterSSL", errs.ProviderERROR)
		}
		modifySSLRequest := polardb.CreateModifyDBClusterSSLRequest()
		modifySSLRequest.SSLEnabled = d.Get("ssl_enabled").(string)
		modifySSLRequest.NetType = d.Get("net_type").(string)
		modifySSLRequest.DBClusterId = dbClusterId
		modifySSLRequest.DBEndpointId = dbEndpointId
		modifySSLRequest.SSLAutoRotate = d.Get("ssl_auto_rotate").(string)
		if err := retry.Retry(8*time.Minute, func() *retry.RetryError {
			raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
				return polarDBClient.ModifyDBClusterSSL(modifySSLRequest)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"EndpointStatus.NotSupport", "OperationDenied.DBClusterStatus", "MaxscaleCheckResult.Code"}) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(modifySSLRequest.GetActionName(), raw, modifySSLRequest.RpcRequest, modifySSLRequest)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifySSLRequest.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from SSL_MODIFYING to Running
		stateConf := helper.BuildStateConf([]string{"SSLModifying"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(dbClusterId, []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, dbClusterId)
		}
	}
	return resourceEndpointRead(d, meta)
}

func resourceEndpointDelete(d *schema.ResourceData, meta interface{}) error {
	// DynamoDB type endpoint does not support deletion
	if v, ok := d.GetOk("endpoint_type"); ok && v.(string) == "DynamoDB" {
		return nil
	}

	client := meta.(*client.AliyunClient)
	polarDBService := Service{client}

	parts, errParse := helper.ParseResourceId(d.Id(), 2)
	if errParse != nil {
		return errs.WrapError(errParse)
	}
	object, err := polarDBService.DescribePolarDBClusterEndpoint(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if object.EndpointType != "Custom" {
		return errs.WrapErrorf(errs.Error("%s type endpoint can not be deleted.", object.EndpointType), errs.DefaultErrorMsg, d.Id(), "DeleteDBClusterEndpoint", errs.ProviderERROR)
	}

	request := polardb.CreateDeleteDBClusterEndpointRequest()
	request.RegionId = client.RegionId
	request.DBClusterId = parts[0]
	request.DBEndpointId = parts[1]

	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.DeleteDBClusterEndpoint(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationDenied.DBClusterStatus", "EndpointStatus.NotSupport", "ClusterEndpoint.StatusNotValid", "MaxscaleCheckResult.Code"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound", "InvalidCurrentConnectionString.NotFound", "AtLeastOneNetTypeExists"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	endpointIds := schema.NewSet(schema.HashString, make([]interface{}, 0))
	dbEndpoint, err := polarDBService.WaitForPolarDBEndpoints(d, Deleted, endpointIds, DefaultTimeoutMedium)
	if dbEndpoint != "" || err != nil {
		return errs.WrapErrorf(err, errs.DeleteTimeoutMsg, d.Id(), request.GetActionName(), errs.ProviderERROR)
	}
	return nil
}

func convertPolarDBSSLEnableResponse(source string) string {
	switch source {
	case "Enabled":
		return "Enable"
	}
	return "Disable"
}
