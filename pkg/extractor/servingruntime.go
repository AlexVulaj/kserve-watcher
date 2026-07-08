package extractor

import (
	kservev1alpha1 "github.com/kserve/kserve/pkg/apis/serving/v1alpha1"

	"github.com/AlexVulaj/kserve-watcher/pkg/model"
)

func ExtractServingRuntimeInfo(sr *kservev1alpha1.ServingRuntime) *model.ServingRuntimeInfo {
	info := &model.ServingRuntimeInfo{
		Name:         sr.Name,
		Namespace:    sr.Namespace,
		APIProtocol:  sr.Annotations["opendatahub.io/apiProtocol"],
		TemplateName: sr.Annotations["opendatahub.io/template-name"],
	}

	if len(sr.Spec.Containers) > 0 {
		info.ContainerImage = sr.Spec.Containers[0].Image
	}

	for _, format := range sr.Spec.SupportedModelFormats {
		info.SupportedModelFormats = append(info.SupportedModelFormats, format.Name)
	}

	return info
}
