package kserve

import "k8s.io/apimachinery/pkg/runtime/schema"

var (
	InferenceServiceGVR = schema.GroupVersionResource{
		Group:    "serving.kserve.io",
		Version:  "v1beta1",
		Resource: "inferenceservices",
	}

	ServingRuntimeGVR = schema.GroupVersionResource{
		Group:    "serving.kserve.io",
		Version:  "v1alpha1",
		Resource: "servingruntimes",
	}
)
