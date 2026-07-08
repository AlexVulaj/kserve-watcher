package watcher

import (
	"log/slog"

	kservev1alpha1 "github.com/kserve/kserve/pkg/apis/serving/v1alpha1"
	kservev1beta1 "github.com/kserve/kserve/pkg/apis/serving/v1beta1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/cache"

	"github.com/AlexVulaj/kserve-watcher/pkg/extractor"
)

type inferenceServiceHandler struct {
	logger *slog.Logger
}

func (h *inferenceServiceHandler) OnAdd(obj interface{}, _ bool) {
	h.processEvent(obj, "ADDED")
}

func (h *inferenceServiceHandler) OnUpdate(_, newObj interface{}) {
	h.processEvent(newObj, "UPDATED")
}

func (h *inferenceServiceHandler) OnDelete(obj interface{}) {
	if tombstone, ok := obj.(cache.DeletedFinalStateUnknown); ok {
		obj = tombstone.Obj
	}
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		h.logger.Error("unexpected object type on delete")
		return
	}
	h.logger.Info("InferenceService event",
		slog.String("action", "DELETED"),
		slog.String("name", u.GetName()),
		slog.String("namespace", u.GetNamespace()),
	)
}

func (h *inferenceServiceHandler) processEvent(obj interface{}, action string) {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		h.logger.Error("unexpected object type", slog.String("action", action))
		return
	}

	var isvc kservev1beta1.InferenceService
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &isvc); err != nil {
		h.logger.Error("failed to convert InferenceService",
			slog.String("name", u.GetName()),
			slog.String("error", err.Error()),
		)
		return
	}

	info := extractor.ExtractInferenceServiceInfo(&isvc)
	h.logger.Info("InferenceService event",
		slog.String("action", action),
		slog.String("name", info.Name),
		slog.String("namespace", info.Namespace),
		slog.String("modelFormat", info.ModelFormat),
		slog.String("storageURI", info.StorageURI),
		slog.String("runtime", info.Runtime),
		slog.String("gpuRequests", info.GPURequests),
		slog.String("cpuRequests", info.CPURequests),
		slog.String("memoryRequests", info.MemoryRequests),
		slog.String("deploymentMode", info.DeploymentMode),
		slog.Bool("ready", info.Ready),
		slog.String("modelState", info.ModelState),
	)
}

type servingRuntimeHandler struct {
	logger *slog.Logger
}

func (h *servingRuntimeHandler) OnAdd(obj interface{}, _ bool) {
	h.processEvent(obj, "ADDED")
}

func (h *servingRuntimeHandler) OnUpdate(_, newObj interface{}) {
	h.processEvent(newObj, "UPDATED")
}

func (h *servingRuntimeHandler) OnDelete(obj interface{}) {
	if tombstone, ok := obj.(cache.DeletedFinalStateUnknown); ok {
		obj = tombstone.Obj
	}
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		h.logger.Error("unexpected object type on delete")
		return
	}
	h.logger.Info("ServingRuntime event",
		slog.String("action", "DELETED"),
		slog.String("name", u.GetName()),
		slog.String("namespace", u.GetNamespace()),
	)
}

func (h *servingRuntimeHandler) processEvent(obj interface{}, action string) {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		h.logger.Error("unexpected object type", slog.String("action", action))
		return
	}

	var sr kservev1alpha1.ServingRuntime
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &sr); err != nil {
		h.logger.Error("failed to convert ServingRuntime",
			slog.String("name", u.GetName()),
			slog.String("error", err.Error()),
		)
		return
	}

	info := extractor.ExtractServingRuntimeInfo(&sr)
	h.logger.Info("ServingRuntime event",
		slog.String("action", action),
		slog.String("name", info.Name),
		slog.String("namespace", info.Namespace),
		slog.String("containerImage", info.ContainerImage),
		slog.Any("supportedModelFormats", info.SupportedModelFormats),
		slog.String("apiProtocol", info.APIProtocol),
		slog.String("templateName", info.TemplateName),
	)
}
