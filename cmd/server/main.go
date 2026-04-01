package main

import (
	"net/http"
	"strconv"
)

type MemStorage struct {
	gauge   map[string]float64
	counter map[string]int64
}

func memHandler(m *MemStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		metricType := r.PathValue("type")
		name := r.PathValue("name")
		value := r.PathValue("value")

		switch metricType {
		case "gauge":
			num, err := strconv.ParseFloat(value, 64)
			if err != nil {
				http.Error(w, "Invalid float value", http.StatusBadRequest)
				return
			}
			m.gauge[name] = float64(num)
		case "counter":
			num, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				http.Error(w, "Invalid integer value", http.StatusBadRequest)
				return
			}
			m.counter[name] += int64(num)
		default:
			http.Error(w, "Bad type", http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func main() {
	m := &MemStorage{
		gauge:   map[string]float64{},
		counter: map[string]int64{},
	}

	mux := http.NewServeMux()
	mux.Handle("/update/{type}/{name}/{value}", memHandler(m))

	err := http.ListenAndServe("localhost:8080", mux)
	if err != nil {
		panic(err)
	}
}
