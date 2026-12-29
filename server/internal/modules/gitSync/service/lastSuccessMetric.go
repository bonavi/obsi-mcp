package service

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// lastSuccessTimestamp — время последнего прохода без ошибок. До первого успеха равно нулю,
// поэтому алерт сработает и на сервер, который ни разу не синхронизировался
var lastSuccessTimestamp = promauto.NewGauge(prometheus.GaugeOpts{ //nolint:exhaustruct
	Name: "obsi_mcp_git_last_success_timestamp_seconds",
	Help: "Время последнего прохода коммита и синхронизации без ошибок",
})
