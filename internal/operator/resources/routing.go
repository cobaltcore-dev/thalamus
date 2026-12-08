// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	inferencev1 "sigs.k8s.io/gateway-api-inference-extension/api/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	agentgatewayv1alpha1 "github.com/agentgateway/agentgateway/controller/api/v1alpha1/agentgateway"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
)

const (
	GatewayBaseModelHeaderName    = "X-Gateway-Base-Model-Name"
	BodyBasedRoutingPolicyName    = "body-based-routing"
	bodyBasedRoutingCELExpression = "json(request.body).model"
)

// BuildInferencePool returns the InferencePool for the model.
func BuildInferencePool(model *v1alpha1.Model) *inferencev1.InferencePool {
	spec := inferencev1.InferencePoolSpec{
		Selector: inferencev1.LabelSelector{
			MatchLabels: map[inferencev1.LabelKey]inferencev1.LabelValue{
				engineLabel: inferencev1.LabelValue(model.EngineName()),
			},
		},
		TargetPorts: []inferencev1.Port{{Number: engineHTTPPort}},
		EndpointPickerRef: &inferencev1.EndpointPickerRef{
			Name: inferencev1.ObjectName(model.EPPName()),
			Port: &inferencev1.Port{Number: inferencev1.PortNumber(eppGRPCExtProcPort)},
		},
	}

	return &inferencev1.InferencePool{
		Name:      model.EngineName(),
		Namespace: model.Namespace,
		Spec:      spec,
	}
}

// parentRef returns the gateway reference the operator's routes attach to.
func parentRef(gatewayName, namespace, listenerName string) gatewayv1.ParentReference {
	return gatewayv1.ParentReference{
		Name:        gatewayv1.ObjectName(gatewayName),
		Namespace:   new(gatewayv1.Namespace(namespace)),
		SectionName: new(gatewayv1.SectionName(listenerName)),
	}
}

// BuildHTTPRoute returns the HTTPRoute for the model's AgentgatewayBackend,
// so traffic is token-metered by the LLM pipeline. Unmatched paths 404 at the gateway.
func BuildHTTPRoute(model *v1alpha1.Model, identifiers []v1alpha1.Identifier, gatewayName, listenerName string) *gatewayv1.HTTPRoute {
	matches := make([]gatewayv1.HTTPRouteMatch, 0, len(identifiers)*len(modelRoutes))
	for _, identifier := range identifiers {
		for _, r := range modelRoutes {
			matches = append(matches, gatewayv1.HTTPRouteMatch{
				Path: &gatewayv1.HTTPPathMatch{
					Type:  new(gatewayv1.PathMatchExact),
					Value: new(r.path),
				},
				Headers: []gatewayv1.HTTPHeaderMatch{{
					Type:  new(gatewayv1.HeaderMatchExact),
					Name:  GatewayBaseModelHeaderName,
					Value: identifier.Name,
				}},
			})
		}
	}

	return &gatewayv1.HTTPRoute{
		Name:      model.EngineName(),
		Namespace: model.Namespace,
		Spec: gatewayv1.HTTPRouteSpec{
			CommonRouteSpec: gatewayv1.CommonRouteSpec{
				ParentRefs: []gatewayv1.ParentReference{
					parentRef(gatewayName, model.Namespace, listenerName),
				},
			},
			Rules: []gatewayv1.HTTPRouteRule{
				{
					Matches: matches,
					BackendRefs: []gatewayv1.HTTPBackendRef{
						{
							Group: new(gatewayv1.Group(agentgatewayv1alpha1.GroupName)),
							Kind:  new(gatewayv1.Kind("AgentgatewayBackend")),
							Name:  gatewayv1.ObjectName(model.Name),
						},
					},
				},
			},
		},
	}
}

// BuildBodyBasedRoutingPolicy returns the policy setting the header the per-model routes match on.
func BuildBodyBasedRoutingPolicy(gateway *gatewayv1.Gateway, listenerName string) *agentgatewayv1alpha1.AgentgatewayPolicy {
	return &agentgatewayv1alpha1.AgentgatewayPolicy{
		Name:      BodyBasedRoutingPolicyName,
		Namespace: gateway.Namespace,
		Spec: agentgatewayv1alpha1.AgentgatewayPolicySpec{
			TargetRefs: []agentgatewayv1alpha1.LocalPolicyTargetReferenceWithSectionName{
				{
					Group:       gatewayv1.GroupName,
					Kind:        "Gateway",
					Name:        gatewayv1.ObjectName(gateway.Name),
					SectionName: new(gatewayv1.SectionName(listenerName)),
				},
			},
			Traffic: &agentgatewayv1alpha1.Traffic{
				Phase: new(agentgatewayv1alpha1.PolicyPhasePreRouting),
				Transformation: &agentgatewayv1alpha1.TransformationOrConditional{
					Request: &agentgatewayv1alpha1.Transform{
						Set: []agentgatewayv1alpha1.HeaderTransformation{
							{
								Name:  GatewayBaseModelHeaderName,
								Value: bodyBasedRoutingCELExpression,
							},
						},
					},
				},
			},
		},
	}
}
