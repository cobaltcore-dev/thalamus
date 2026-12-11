// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	agentgatewayv1alpha1 "github.com/agentgateway/agentgateway/controller/api/v1alpha1/agentgateway"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
	"github.com/thalamus-ai/provider-native/internal/operator/resources"
	"github.com/thalamus-ai/provider-native/internal/operator/testutil"
)

func newGateway() *gatewayv1.Gateway {
	return &gatewayv1.Gateway{
		Name:      testGatewayName,
		Namespace: testNamespace,
		Spec:      gatewayv1.GatewaySpec{GatewayClassName: "agentgateway"},
	}
}

func newModelListPolicy() *agentgatewayv1alpha1.AgentgatewayPolicy {
	return resources.BuildModelListPolicy(testNamespace, `{"object":"list","data":[]}`)
}

func reconcileModelListOnce(t *testing.T, r *ModelListReconciler) ctrl.Result {
	t.Helper()
	res, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: testGatewayName, Namespace: testNamespace,
	})
	if err != nil {
		t.Fatalf("Reconcile returned error: %v", err)
	}
	return res
}

func mustGetPolicy(t *testing.T, r *ModelListReconciler) *agentgatewayv1alpha1.AgentgatewayPolicy {
	t.Helper()
	return testutil.MustGet(t, r.Client, resources.ModelListPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
}

func mustGetRoute(t *testing.T, r *ModelListReconciler) *gatewayv1.HTTPRoute {
	t.Helper()
	return testutil.MustGet(t, r.Client, resources.ModelListRouteName, testNamespace, &gatewayv1.HTTPRoute{})
}

func mustGetPolicyBody(t *testing.T, r *ModelListReconciler) string {
	t.Helper()
	policy := mustGetPolicy(t, r)
	if policy.Spec.Traffic == nil || policy.Spec.Traffic.DirectResponse == nil {
		return ""
	}
	if dr := policy.Spec.Traffic.DirectResponse; dr.Body != nil {
		return *dr.Body
	}
	return ""
}

func mustAssertOwnedByGateway(t *testing.T, obj client.Object, gateway *gatewayv1.Gateway) {
	t.Helper()
	ref := metav1.GetControllerOf(obj)
	if ref == nil {
		t.Fatalf("%T %q has no controller owner reference", obj, obj.GetName())
	}
	if ref.UID != gateway.UID {
		t.Errorf("%T %q controller owner UID:\ngot:  %s\nwant: %s", obj, obj.GetName(), ref.UID, gateway.UID)
	}
	if ref.Name != gateway.Name {
		t.Errorf("%T %q controller owner name:\ngot:  %s\nwant: %s", obj, obj.GetName(), ref.Name, gateway.Name)
	}
	if ref.BlockOwnerDeletion == nil || *ref.BlockOwnerDeletion {
		t.Errorf("%T %q owner reference must not block owner deletion", obj, obj.GetName())
	}
}

func TestModelListReconcile_NoGateway(t *testing.T) {
	s := testutil.NewScheme(t)
	c := fake.NewClientBuilder().WithScheme(s).Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	testutil.MustNotGet(t, c, resources.ModelListPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
	testutil.MustNotGet(t, c, resources.ModelListRouteName, testNamespace, &gatewayv1.HTTPRoute{})
}

func TestModelListReconcile_DeletingGateway(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	now := metav1.Now()
	gateway.DeletionTimestamp = &now
	gateway.Finalizers = []string{"example.com/test"}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway).Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	testutil.MustNotGet(t, c, resources.ModelListPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
	testutil.MustNotGet(t, c, resources.ModelListRouteName, testNamespace, &gatewayv1.HTTPRoute{})
}

func TestModelListReconcile_NoModels(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway).Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	if body := mustGetPolicyBody(t, r); body != `{"object":"list","data":[]}` {
		t.Errorf("model list policy body:\ngot:  %s\nwant: %s", body, `{"object":"list","data":[]}`)
	}
	route := mustGetRoute(t, r)
	mustAssertOwnedByGateway(t, route, gateway)
	mustAssertOwnedByGateway(t, mustGetPolicy(t, r), gateway)
}

func TestModelListReconcile_OneReadyModel(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	model := testutil.NewModel("tiny-llm", testNamespace)
	model.SetReady(metav1.ConditionTrue, v1alpha1.ModelReasonReady, "")
	c := fake.NewClientBuilder().WithScheme(s).
		WithObjects(gateway).
		WithObjects(model).WithStatusSubresource(model).
		Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	body := mustGetPolicyBody(t, r)
	expected := `{"object":"list","data":[{"id":"arnir0/Tiny-LLM","object":"model","owned_by":"arnir0"}]}`
	if body != expected {
		t.Errorf("model list policy body:\ngot:  %s\nwant: %s", body, expected)
	}
}

func TestModelListReconcile_ArtifactUnavailable(t *testing.T) {
	cases := []struct {
		name        string
		unavailable func(*testing.T, client.Client, string, string)
		wantReason  v1alpha1.ModelArtifactReason
	}{
		{"missing", removeArtifact, v1alpha1.ModelArtifactReasonNotFound},
		{"terminating", markArtifactTerminating, v1alpha1.ModelArtifactReasonTerminating},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model, artifact := testutil.Fixture("tiny-llm", testNamespace).Aliases("tiny").Build()
			r, c := newTestReconciler(t, model, artifact, newGateway())
			listReconciler := &ModelListReconciler{Client: c, Scheme: r.Scheme, GatewayName: testGatewayName, ListenerName: testGatewayListener}
			reconcileModelOnce(t, r, model.Name)
			markDeploymentReady(t, c, model.EngineName())
			markDeploymentReady(t, c, model.EPPName())
			markInferencePoolReady(t, c, model.EngineName())
			markHTTPRouteReady(t, c, model.EngineName())
			reconcileModelOnce(t, r, model.Name)

			tc.unavailable(t, c, artifact.Name, testNamespace)
			reconcileModelOnce(t, r, model.Name)
			updated := testutil.MustGet(t, c, model.Name, testNamespace, &v1alpha1.Model{})
			assertModelCondition(t, updated, v1alpha1.ModelConditionReady, metav1.ConditionTrue, v1alpha1.ModelReasonReady)
			assertModelCondition(t, updated, v1alpha1.ModelConditionArtifactReady, metav1.ConditionFalse, tc.wantReason)
			reconcileModelListOnce(t, listReconciler)
			expected := `{"object":"list","data":[{"id":"tiny","object":"model","owned_by":"arnir0"}]}`
			if body := mustGetPolicyBody(t, listReconciler); body != expected {
				t.Errorf("model list with unavailable artifact: %s, want %s", body, expected)
			}

			testutil.UpdateStatus(t, c, model.EPPName(), testNamespace, &appsv1.Deployment{}, func(dep *appsv1.Deployment) {
				dep.Status.ReadyReplicas = 0
			})
			reconcileModelOnce(t, r, model.Name)
			reconcileModelListOnce(t, listReconciler)
			if body := mustGetPolicyBody(t, listReconciler); body != `{"object":"list","data":[]}` {
				t.Errorf("model list with unhealthy router: %s, want no models", body)
			}
			markDeploymentReady(t, c, model.EPPName())
			reconcileModelOnce(t, r, model.Name)
			reconcileModelListOnce(t, listReconciler)
			if body := mustGetPolicyBody(t, listReconciler); body != expected {
				t.Errorf("model list after router recovery: %s, want %s", body, expected)
			}
		})
	}
}

func TestModelListReconcile_Aliases(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	model := testutil.Fixture("tiny-llm", testNamespace).Aliases("tiny", "tiny-latest").BuildModel()
	model.SetReady(metav1.ConditionTrue, v1alpha1.ModelReasonReady, "")
	c := fake.NewClientBuilder().WithScheme(s).
		WithObjects(gateway).
		WithObjects(model).WithStatusSubresource(model).
		Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	body := mustGetPolicyBody(t, r)
	expected := `{"object":"list","data":[{"id":"tiny","object":"model","owned_by":"arnir0"},{"id":"tiny-latest","object":"model","owned_by":"arnir0"}]}`
	if body != expected {
		t.Errorf("model list policy body:\ngot:  %s\nwant: %s", body, expected)
	}
}

func TestModelListReconcile_OnlyReadyModelsListed(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	ready := testutil.Fixture("ready", testNamespace).Base("hf://org/ready-model").BuildModel()
	ready.SetReady(metav1.ConditionTrue, v1alpha1.ModelReasonReady, "")
	creating := testutil.Fixture("creating", testNamespace).Base("hf://org/creating-model").BuildModel()
	creating.SetReady(metav1.ConditionFalse, v1alpha1.ModelReasonEngineNotReady, "")
	c := fake.NewClientBuilder().WithScheme(s).
		WithObjects(gateway).
		WithObjects(ready, creating).WithStatusSubresource(ready, creating).
		Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	body := mustGetPolicyBody(t, r)
	expected := `{"object":"list","data":[{"id":"org/ready-model","object":"model","owned_by":"org"}]}`
	if body != expected {
		t.Errorf("model list policy body:\ngot:  %s\nwant: %s", body, expected)
	}
}

func TestModelListReconcile_ReappliesModifiedPolicy(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	policy := newModelListPolicy()
	policy.Spec.Traffic.DirectResponse.Headers = nil
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway, policy).Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)

	fixed := mustGetPolicy(t, r)
	dr := fixed.Spec.Traffic.DirectResponse
	var header *agentgatewayv1alpha1.DirectResponseHeader
	for i := range dr.Headers {
		if dr.Headers[i].Name == "Content-Type" {
			header = &dr.Headers[i]
		}
	}
	if header == nil {
		t.Fatal("Content-Type header not found after reconcile")
	}
	if header.Value != "'application/json'" {
		t.Errorf("Content-Type header value:\ngot:  %q\nwant: %q", header.Value, "'application/json'")
	}
	if status := dr.StatusCode; status == nil || *status != int32(200) {
		t.Errorf("directResponse status:\ngot:  %v\nwant: 200", status)
	}
}

func TestModelListReconcile_RecreatesDeletedRoute(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway).Build()
	r := &ModelListReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileModelListOnce(t, r)
	if err := r.Delete(context.Background(), mustGetRoute(t, r)); err != nil {
		t.Fatalf("delete route: %v", err)
	}
	reconcileModelListOnce(t, r)

	route := mustGetRoute(t, r)
	mustAssertOwnedByGateway(t, route, gateway)
}
