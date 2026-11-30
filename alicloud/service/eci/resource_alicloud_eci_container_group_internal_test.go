package eci

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
)

func TestUnitBuildEciAcrRegistryInfoRequest(t *testing.T) {
	cases := []struct {
		name string
		in   []interface{}
		want []map[string]interface{}
	}{
		{
			name: "cross-account roles are serialized",
			in: []interface{}{map[string]interface{}{
				"instance_name": "acr",
				"instance_id":   "cri-xxx",
				"domains":       []interface{}{"registry.example.com"},
				"region_id":     "cn-hangzhou",
				"arn_service":   "acs:ram::111:role/eci-side",
				"arn_user":      "acs:ram::222:role/acr-side",
			}},
			want: []map[string]interface{}{{
				"InstanceName": "acr",
				"InstanceId":   "cri-xxx",
				"Domain":       []interface{}{"registry.example.com"},
				"RegionId":     "cn-hangzhou",
				"ArnService":   "acs:ram::111:role/eci-side",
				"ArnUser":      "acs:ram::222:role/acr-side",
			}},
		},
		{
			name: "same-account arn_service only",
			in: []interface{}{map[string]interface{}{
				"instance_name": "",
				"instance_id":   "cri-xxx",
				"domains":       []interface{}{},
				"region_id":     "cn-hangzhou",
				"arn_service":   "acs:ram::111:role/eci-side",
				"arn_user":      "",
			}},
			want: []map[string]interface{}{{
				"InstanceName": "",
				"InstanceId":   "cri-xxx",
				"Domain":       []interface{}{},
				"RegionId":     "cn-hangzhou",
				"ArnService":   "acs:ram::111:role/eci-side",
			}},
		},
		{
			name: "ARNs are omitted when not configured",
			in: []interface{}{map[string]interface{}{
				"instance_name": "acr",
				"instance_id":   "cri-xxx",
				"domains":       []interface{}{},
				"region_id":     "cn-hangzhou",
				"arn_service":   "",
				"arn_user":      "",
			}},
			want: []map[string]interface{}{{
				"InstanceName": "acr",
				"InstanceId":   "cri-xxx",
				"Domain":       []interface{}{},
				"RegionId":     "cn-hangzhou",
			}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := buildEciAcrRegistryInfoRequest(c.in); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %#v, want %#v", got, c.want)
			}
		})
	}
}

func TestUnitEciContainerGroupPrivateIpAddressSchema(t *testing.T) {
	s, ok := ResourceEciContainerGroup().Schema["private_ip_address"]
	if !ok {
		t.Fatal("private_ip_address is not in the schema")
	}
	if !s.Optional || !s.Computed || !s.ForceNew {
		t.Fatalf("private_ip_address must be Optional, Computed and ForceNew, got Optional=%v Computed=%v ForceNew=%v", s.Optional, s.Computed, s.ForceNew)
	}
}

func TestUnitIsEciPrivateIpAddressInUse(t *testing.T) {
	sdkError := func(code string) error {
		return &tea.SDKError{
			StatusCode: tea.Int(400),
			Code:       tea.String(code),
			Message:    tea.String(code),
			Data:       tea.String(""),
		}
	}
	withIp := map[string]interface{}{"PrivateIpAddress": "172.16.0.100"}
	withoutIp := map[string]interface{}{}
	cases := []struct {
		name    string
		request map[string]interface{}
		err     error
		want    bool
	}{
		{"address in use with private_ip_address set", withIp, sdkError("PrivateIpAddress.Already.InUse"), true},
		{"address in use without private_ip_address", withoutIp, sdkError("PrivateIpAddress.Already.InUse"), false},
		{"other error with private_ip_address set", withIp, sdkError("InvalidParameter"), false},
		{"non-SDK error with private_ip_address set", withIp, fmt.Errorf("connection reset"), false},
		{"no error", withIp, nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isEciPrivateIpAddressInUse(c.request, c.err); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
