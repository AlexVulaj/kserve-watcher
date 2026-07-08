package watcher

import (
	"context"
	"fmt"
	"log/slog"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/tools/cache"

	"github.com/AlexVulaj/kserve-watcher/pkg/kserve"
)

func Run(ctx context.Context, dynClient dynamic.Interface, logger *slog.Logger) error {
	sif := dynamicinformer.NewDynamicSharedInformerFactory(dynClient, 0)

	isvcInformer := sif.ForResource(kserve.InferenceServiceGVR).Informer()
	srInformer := sif.ForResource(kserve.ServingRuntimeGVR).Informer()

	if _, err := isvcInformer.AddEventHandler(&inferenceServiceHandler{logger: logger}); err != nil {
		return fmt.Errorf("adding InferenceService handler: %w", err)
	}
	if _, err := srInformer.AddEventHandler(&servingRuntimeHandler{logger: logger}); err != nil {
		return fmt.Errorf("adding ServingRuntime handler: %w", err)
	}

	logger.Info("starting informers, waiting for initial sync...")
	sif.Start(ctx.Done())

	if !cache.WaitForCacheSync(ctx.Done(), isvcInformer.HasSynced, srInformer.HasSynced) {
		return fmt.Errorf("timed out waiting for caches to sync")
	}

	logger.Info("initial sync complete, watching for events")
	<-ctx.Done()
	sif.Shutdown()

	return nil
}
