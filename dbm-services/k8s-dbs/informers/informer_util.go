package informers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/tools/cache"
)

// DoStart 启动 Informer 具体实现
func DoStart(
	ctx context.Context,
	resourceGVR schema.GroupVersionResource,
	factory dynamicinformer.DynamicSharedInformerFactory,
	handler cache.ResourceEventHandler,
	informerName string,
) error {
	slog.Info(fmt.Sprintf("Starting %s Informer...", informerName), "resource", resourceGVR.String())
	genericInformer := factory.ForResource(resourceGVR)
	informer := genericInformer.Informer()
	_, err := informer.AddEventHandler(handler)
	// 添加事件处理器
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("%s: failed to add event handler", informerName))
	}

	// 启动 informer（异步）
	go informer.Run(ctx.Done())

	// 设计缓存同步超时
	syncCtx, syncCancel := context.WithTimeout(ctx, 60*time.Second)
	defer syncCancel()

	// 等待缓存同步
	if !cache.WaitForCacheSync(syncCtx.Done(), informer.HasSynced) {
		if errors.Is(syncCtx.Err(), context.DeadlineExceeded) {
			slog.Error(fmt.Sprintf("%s cache sync timed out", informerName),
				"timeout", "60s",
				"resource", resourceGVR.String(),
			)
			return fmt.Errorf("%s: cache sync timed out after 60 seconds", informerName)
		}
		return errors.Wrap(ctx.Err(), "ClusterInformer context cancelled while waiting for cache sync")
	}

	slog.Info(fmt.Sprintf("%s Informer started and cache synced successfully", informerName),
		"resource", resourceGVR.String())

	// 健康检查 goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if !informer.HasSynced() {
					slog.Warn(fmt.Sprintf("%s cache lost sync", informerName),
						"resource", resourceGVR.String(),
					)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// 等待终止信号
	<-ctx.Done()
	slog.Info(fmt.Sprintf("Shutting down %s Informer...", informerName), "resource", resourceGVR.String())
	return nil
}
