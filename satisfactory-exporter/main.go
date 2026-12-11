package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/justereseau/satisfactory-metrics/satisfactory-exporter/exporter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/promslog"
)

// Define constants
const (
	exporter_name         = "ficsit_remote_monitoring"
	exporter_display_name = "Ficsit Remote Monitoring Exporter"
)

// Define parameters
var (
	listenAddress = flag.String("web.listen-address", "127.0.0.1:9100", "Address to listen on for web interface and telemetry.")
	logLevel      = flag.String("log.level", "info", "Only log messages with the given severity or above. One of: [debug, info, warn, error]")
	frmApiAddress = flag.String("frm.listen-address", "http://localhost:8080", "Address of Ficsit Remote Monitoring webserver")
)

func main() {
	// Get parameters
	flag.Parse()

	logLvl := promslog.NewLevel()
	if err := logLvl.Set(*logLevel); err != nil {
		slog.Error("Invalid log level", "err", err)
		os.Exit(1)
	}
	logger := promslog.New(&promslog.Config{Level: logLvl})

	logger.Info("Starting " + exporter_name + "_exporter.")

	prometheus.MustRegister(version.NewCollector(exporter_name + "_exporter"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>
			<head><title>` + exporter_display_name + `</title></head>
			<body>
			<h1>` + exporter_display_name + `</h1>
			<p><a href='/metrics'>Metrics</a></p>
			</body>
			</html>`))
	})

	http.HandleFunc("/-/healthy", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`ok`))
	})

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logger.Debug("Starting scrape")

		registry := prometheus.NewRegistry()

		// Get enabled collectors from request
		enabledCollectors := r.URL.Query().Get("collect")
		logger.Debug("Enabled collectors", "collectors", enabledCollectors)

		if enabledCollectors == "all" || enabledCollectors == "" {
			enabledCollectors = "production,power,factory_building,vehicle,drone_station,vehicle_station,train,train_station,player"
		}
		for _, collector := range strings.Split(enabledCollectors, ",") {
			switch collector {
			case "production":
				registry.MustRegister(exporter.NewProductionCollector(*frmApiAddress, logger))
			case "power":
				registry.MustRegister(exporter.NewPowerCollector(*frmApiAddress, logger))
			case "factory_building":
				registry.MustRegister(exporter.NewFactoryBuildingCollector(*frmApiAddress, logger))
			case "vehicle":
				registry.MustRegister(exporter.NewVehicleCollector(*frmApiAddress, logger))
			case "drone_station":
				registry.MustRegister(exporter.NewDroneStationCollector(*frmApiAddress, logger))
			case "vehicle_station":
				registry.MustRegister(exporter.NewVehicleStationCollector(*frmApiAddress, logger))
			case "train":
				registry.MustRegister(exporter.NewTrainCollector(*frmApiAddress, logger))
			case "train_station":
				registry.MustRegister(exporter.NewTrainStationCollector(*frmApiAddress, logger))
			case "player":
				registry.MustRegister(exporter.NewPlayerCollector(*frmApiAddress, logger))
			default:
				logger.Warn("Unknown collector", "collector", collector)
			}
		}

		h := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
		h.ServeHTTP(w, r)
		logger.Debug("Scrape done.", "duration", time.Since(start).Seconds())
	})

	logger.Info("Starting to listen.", "address", *listenAddress)
	err := http.ListenAndServe(*listenAddress, nil)
	if err != nil {
		logger.Error("Failed to start http server.", "err", err)
	}
}
