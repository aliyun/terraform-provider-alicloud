package sae

import (
	"errors"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func loadBalancerNlbUnitListener() loadBalancerNlbListenerModel {
	return loadBalancerNlbListenerModel{
		Port:       types.Int64Value(80),
		TargetPort: types.Int64Value(8080),
		Protocol:   types.StringValue("TCP"),
		CertIds:    types.StringValue(""),
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbListenerGoneFromDescribe(t *testing.T) {
	listener := loadBalancerNlbUnitListener()
	describeErr := errors.New("Forbidden.RAM: the operator is not authorized to call DescribeApplicationNlbs")

	t.Run("describe error is not treated as gone", func(t *testing.T) {
		gone, err := loadBalancerNlbListenerGoneFromDescribe(nil, false, describeErr, listener)
		assert.False(t, gone)
		assert.Equal(t, describeErr, err)
	})

	t.Run("not found application is gone", func(t *testing.T) {
		notFound := errs.GetNotFoundErrorFromString("SAE:Application app-not-exists is not found")
		gone, err := loadBalancerNlbListenerGoneFromDescribe(nil, false, notFound, listener)
		assert.True(t, gone)
		assert.NoError(t, err)
	})

	t.Run("missing binding is gone", func(t *testing.T) {
		gone, err := loadBalancerNlbListenerGoneFromDescribe(nil, false, nil, listener)
		assert.True(t, gone)
		assert.NoError(t, err)
	})

	instance := map[string]interface{}{
		"Listeners": map[string]interface{}{
			"TCP:80": map[string]interface{}{
				"Port":       float64(80),
				"Protocol":   "TCP",
				"TargetPort": float64(8080),
				"Status":     "Bounded",
			},
		},
	}

	t.Run("present listener is not gone", func(t *testing.T) {
		gone, err := loadBalancerNlbListenerGoneFromDescribe(instance, true, nil, listener)
		assert.False(t, gone)
		assert.NoError(t, err)
	})

	t.Run("absent listener is gone", func(t *testing.T) {
		other := listener
		other.Port = types.Int64Value(90)
		other.Protocol = types.StringValue("UDP")
		gone, err := loadBalancerNlbListenerGoneFromDescribe(instance, true, nil, other)
		assert.True(t, gone)
		assert.NoError(t, err)
	})

	t.Run("unexpected listeners shape returns an error", func(t *testing.T) {
		malformed := map[string]interface{}{"Listeners": "not-a-map"}
		gone, err := loadBalancerNlbListenerGoneFromDescribe(malformed, true, nil, listener)
		assert.False(t, gone)
		assert.Error(t, err)
	})

	t.Run("unreadable listener entry returns an error", func(t *testing.T) {
		malformed := map[string]interface{}{
			"Listeners": map[string]interface{}{"TCP:80": "not-a-listener"},
		}
		gone, err := loadBalancerNlbListenerGoneFromDescribe(malformed, true, nil, listener)
		assert.False(t, gone)
		assert.Error(t, err)
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbUnbindVerificationError(t *testing.T) {
	listener := loadBalancerNlbUnitListener()
	unbindErr := errors.New("UnbindNlb returned Success=false: code InternalError")

	t.Run("verification without an error keeps the unbind failure", func(t *testing.T) {
		err := loadBalancerNlbUnbindVerificationError(unbindErr, nil, listener, "app-test")
		assert.Equal(t, unbindErr, err)
	})

	t.Run("verification error is recorded next to the unbind failure", func(t *testing.T) {
		checkErr := errors.New("the description of NLB instance nlb-test has unexpected type string")
		err := loadBalancerNlbUnbindVerificationError(unbindErr, checkErr, listener, "app-test")
		assert.ErrorIs(t, err, unbindErr)
		assert.Contains(t, err.Error(), checkErr.Error())
		assert.Contains(t, err.Error(), "TCP:80")
		assert.Contains(t, err.Error(), "app-test")
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbListenersValidator(t *testing.T) {
	base := loadBalancerNlbUnitListener()

	udp := base
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)

	t.Run("unique listeners pass", func(t *testing.T) {
		assert.NoError(t, validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{base, udp}))
	})

	t.Run("duplicate protocol and port are rejected", func(t *testing.T) {
		duplicate := base
		duplicate.TargetPort = types.Int64Value(9090)
		err := validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{base, duplicate})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "TCP:80")
	})

	t.Run("cert ids outside TCPSSL are rejected", func(t *testing.T) {
		withCert := base
		withCert.CertIds = types.StringValue("cert-test")
		err := validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{withCert})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "TCPSSL")
	})

	t.Run("cert ids on TCPSSL pass", func(t *testing.T) {
		tcpssl := base
		tcpssl.Protocol = types.StringValue("TCPSSL")
		tcpssl.Port = types.Int64Value(443)
		tcpssl.CertIds = types.StringValue("cert-test")
		assert.NoError(t, validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{tcpssl}))
	})

	t.Run("unsupported protocol is rejected before any unbind", func(t *testing.T) {
		invalid := base
		invalid.Protocol = types.StringValue("HTTP")
		err := validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{invalid})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "HTTP")
	})

	t.Run("out of range port is rejected", func(t *testing.T) {
		invalid := base
		invalid.Port = types.Int64Value(70000)
		err := validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{invalid})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "65535")
	})

	t.Run("out of range target port is rejected", func(t *testing.T) {
		invalid := base
		invalid.TargetPort = types.Int64Value(-1)
		err := validateLoadBalancerNlbListeners([]loadBalancerNlbListenerModel{invalid})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "65535")
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDataSourceListeners(t *testing.T) {
	t.Run("missing listeners is an empty list", func(t *testing.T) {
		listeners, err := loadBalancerNlbDataSourceListeners(map[string]interface{}{})
		assert.NoError(t, err)
		assert.Empty(t, listeners)
	})

	t.Run("null listeners is an empty list", func(t *testing.T) {
		listeners, err := loadBalancerNlbDataSourceListeners(map[string]interface{}{"Listeners": nil})
		assert.NoError(t, err)
		assert.Empty(t, listeners)
	})

	t.Run("unexpected listeners shape is an error", func(t *testing.T) {
		listeners, err := loadBalancerNlbDataSourceListeners(map[string]interface{}{"Listeners": "not-a-map"})
		assert.Nil(t, listeners)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Listeners")
	})

	t.Run("listeners are sorted and parsed", func(t *testing.T) {
		instance := map[string]interface{}{
			"Listeners": map[string]interface{}{
				"UDP:90": map[string]interface{}{
					"Port":       float64(90),
					"Protocol":   "UDP",
					"Status":     "Bounded",
					"TargetPort": float64(9090),
				},
				"TCP:80": map[string]interface{}{
					"Port":       float64(80),
					"Protocol":   "TCP",
					"Status":     "Bounded",
					"TargetPort": float64(8080),
					"CertIds":    "cert-test",
				},
			},
		}
		listeners, err := loadBalancerNlbDataSourceListeners(instance)
		assert.NoError(t, err)
		assert.Len(t, listeners, 2)
		assert.Equal(t, "TCP", listeners[0].Protocol.ValueString())
		assert.EqualValues(t, 80, listeners[0].Port.ValueInt64())
		assert.EqualValues(t, 8080, listeners[0].TargetPort.ValueInt64())
		assert.Equal(t, "cert-test", listeners[0].CertIds.ValueString())
		assert.Equal(t, "UDP", listeners[1].Protocol.ValueString())
		assert.EqualValues(t, 90, listeners[1].Port.ValueInt64())
	})
}
