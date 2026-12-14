package expressconnectrouter

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// routeMapAssociationTestWrap mimics the wrapping the create error carries in
// production: the shared retry helper wraps the last failure with the action
// name, which builds the ComplexError level that does not implement
// errors.Unwrap.
func routeMapAssociationTestWrap(err error) error {
	return errs.WrapErrorf(err, "calling %s failed", "CreateRouteMapAssociation")
}

// TestUnitRouteMapAssociationCreateOutcomeUnknown pins the classification a
// failed create relies on before it decides to run the identity
// reconciliation: an explicit rejection (a redirect, a 4xx that could not be
// decoded, a decoded refusal) never reconciles, because the addressed endpoint
// did not perform the action, while anything that leaves the server-side
// effect unsettled still does.
func TestUnitRouteMapAssociationCreateOutcomeUnknown(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "duplicate association proves the write is in effect",
			err: routeMapAssociationTestWrap(&tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("ResourceAlreadyExist.AssociationId"),
				Message:    tea.String("The association already exists."),
			}),
			want: true,
		},
		{
			name: "transient conflict leaves the server mid-operation",
			err: routeMapAssociationTestWrap(&tea.SDKError{
				StatusCode: tea.Int(400),
				Code:       tea.String("Conflict.Lock"),
				Message:    tea.String("The route map is locked by another operation."),
			}),
			want: true,
		},
		{
			name: "decoded server fault does not settle the effect",
			err: routeMapAssociationTestWrap(&tea.SDKError{
				StatusCode: tea.Int(503),
				Code:       tea.String("InternalError"),
				Message:    tea.String("temporary server error"),
			}),
			want: true,
		},
		{
			name: "redirect of a signed request is an explicit rejection",
			err:  routeMapAssociationTestWrap(fmt.Errorf("%w: status 302: a signed rpc request is not followed across a redirect", connectivity.ErrRpcRejectedResponse)),
			want: false,
		},
		{
			name: "undecodable 4xx is an explicit rejection",
			err:  routeMapAssociationTestWrap(fmt.Errorf("%w: status 404: unexpected EOF", connectivity.ErrRpcRejectedResponse)),
			want: false,
		},
		{
			name: "undecodable 5xx keeps the outcome unknown",
			err:  routeMapAssociationTestWrap(fmt.Errorf("%w: status 502: unexpected EOF", connectivity.ErrUnreadableResponse)),
			want: true,
		},
		{
			name: "decoded 4xx refusal with a business code is a rejection",
			err: routeMapAssociationTestWrap(&tea.SDKError{
				StatusCode: tea.Int(404),
				Code:       tea.String("InvalidEcrId.NotFound"),
				Message:    tea.String("The specified ECR does not exist."),
			}),
			want: false,
		},
		{
			name: "decoded 4xx refusal without a business code is a rejection",
			err: routeMapAssociationTestWrap(&tea.SDKError{
				StatusCode: tea.Int(400),
				Message:    tea.String("code: 400, the request was refused request id: r-1"),
			}),
			want: false,
		},
		{
			name: "decoded 2xx business refusal is a rejection",
			err:  routeMapAssociationTestWrap(errs.NewProviderError("OperationDenied", "the operation is denied for this account")),
			want: false,
		},
		{
			name: "transport failure never proves the request was not applied",
			err: routeMapAssociationTestWrap(&url.Error{
				Op:  "Post",
				URL: "https://ecr.aliyuncs.com/",
				Err: stderrors.New("connection reset by peer"),
			}),
			want: true,
		},
		{
			name: "operation deadline keeps earlier attempts unobserved",
			err:  routeMapAssociationTestWrap(context.DeadlineExceeded),
			want: true,
		},
		{
			name: "failure before the transport transmitted nothing",
			err:  routeMapAssociationTestWrap(fmt.Errorf("unable to initialize the ExpressConnectRouter api client: %w", stderrors.New("invalid credential"))),
			want: false,
		},
	}
	for _, tc := range tests {
		if got := routeMapAssociationCreateOutcomeUnknown(tc.err); got != tc.want {
			t.Fatalf("%s: routeMapAssociationCreateOutcomeUnknown = %v, want %v", tc.name, got, tc.want)
		}
	}
	if routeMapAssociationCreateOutcomeUnknown(nil) {
		t.Fatal("a nil error must not be an unknown create outcome")
	}
}
