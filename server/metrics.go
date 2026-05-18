package main

import (
	"net/http"

	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"k8s.io/klog/v2"
)

func startMetricsServer() {
	grpc_prometheus.EnableHandlingTimeHistogram()
	http.Handle("/metrics", promhttp.Handler())
	klog.Info("metrics server listening on :9090")
	if err := http.ListenAndServe(":9090", nil); err != nil {
		klog.Fatalf("metrics server failed: %v", err)
	}
}
