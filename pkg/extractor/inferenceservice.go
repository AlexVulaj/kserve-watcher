package extractor

import (
	kservev1beta1 "github.com/kserve/kserve/pkg/apis/serving/v1beta1"
	corev1 "k8s.io/api/core/v1"

	"github.com/AlexVulaj/kserve-watcher/pkg/model"
)

const gpuResourceName corev1.ResourceName = "nvidia.com/gpu"

func ExtractInferenceServiceInfo(isvc *kservev1beta1.InferenceService) *model.InferenceServiceInfo {
	info := &model.InferenceServiceInfo{
		Name:           isvc.Name,
		Namespace:      isvc.Namespace,
		DeploymentMode: isvc.Annotations["serving.kserve.io/deploymentMode"],
	}

	if isvc.Spec.Predictor.Model != nil {
		info.ModelFormat = isvc.Spec.Predictor.Model.ModelFormat.Name
		if isvc.Spec.Predictor.Model.Runtime != nil {
			info.Runtime = *isvc.Spec.Predictor.Model.Runtime
		}
		if isvc.Spec.Predictor.Model.StorageURI != nil {
			info.StorageURI = *isvc.Spec.Predictor.Model.StorageURI
		}

		requests := isvc.Spec.Predictor.Model.Resources.Requests
		if q, ok := requests[corev1.ResourceCPU]; ok {
			info.CPURequests = q.String()
		}
		if q, ok := requests[corev1.ResourceMemory]; ok {
			info.MemoryRequests = q.String()
		}
		if q, ok := requests[gpuResourceName]; ok {
			info.GPURequests = q.String()
		}
	}

	for _, cond := range isvc.Status.Conditions {
		if cond.Type == "Ready" {
			info.Ready = cond.Status == corev1.ConditionTrue
			break
		}
	}

	if isvc.Status.ModelStatus.ModelRevisionStates != nil {
		info.ModelState = string(isvc.Status.ModelStatus.ModelRevisionStates.ActiveModelState)
	}

	return info
}
