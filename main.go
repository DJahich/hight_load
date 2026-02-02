package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/net/context"
)

var ctx = context.Background()



type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}



var redisClient *redis.Client

func initRedis() {
	redisClient = redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
}


type SlidingWindow struct {
	size   int
	values []float64
	mu     sync.Mutex
}

func NewSlidingWindow(size int) *SlidingWindow {
	return &SlidingWindow{
		size:   size,
		values: make([]float64, 0, size),
	}
}

func (w *SlidingWindow) Add(value float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.values) >= w.size {
		w.values = w.values[1:]
	}
	w.values = append(w.values, value)
}

func (w *SlidingWindow) Mean() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range w.values {
		sum += v
	}
	return sum / float64(len(w.values))
}

func (w *SlidingWindow) StdDev() float64 {
	mean := w.Mean()
	sum := 0.0
	for _, v := range w.values {
		sum += math.Pow(v-mean, 2)
	}
	if len(w.values) == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(len(w.values)))
}



var (
	requestsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "requests_total",
			Help: "Total HTTP requests",
		},
	)

	anomaliesTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "anomalies_total",
			Help: "Detected anomalies",
		},
	)

	latency = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "request_latency_ms",
			Help:    "Request latency",
			Buckets: prometheus.LinearBuckets(5, 5, 10),
		},
	)
)

func initMetrics() {
	prometheus.MustRegister(requestsTotal)
	prometheus.MustRegister(anomaliesTotal)
	prometheus.MustRegister(latency)
}



var metricChan = make(chan Metric, 10000)



func ingestHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		latency.Observe(float64(time.Since(start).Milliseconds()))
		requestsTotal.Inc()
	}()

	var m Metric
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	metricChan <- m

	redisClient.Set(ctx, "last_rps", m.RPS, 0)

	w.WriteHeader(http.StatusAccepted)
}



func analyticsWorker() {
	window := NewSlidingWindow(50)

	for m := range metricChan {
		window.Add(m.RPS)

		mean := window.Mean()
		std := window.StdDev()

		if std > 0 {
			z := math.Abs((m.RPS - mean) / std)
			if z > 2 {
				anomaliesTotal.Inc()
				log.Printf("ANOMALY detected: RPS=%.2f Z=%.2f\n", m.RPS, z)
			}
		}
	}
}



func main() {
	initRedis()
	initMetrics()

	go analyticsWorker()

	http.HandleFunc("/ingest", ingestHandler)
	http.Handle("/metrics", promhttp.Handler())

	log.Println("Service started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
