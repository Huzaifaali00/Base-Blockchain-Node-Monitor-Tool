package main

import (
	"encoding/json"
	"net/http"
	"node-monitor/monitoring"
)



func statusHandler(w http.ResponseWriter , r *http.Request) {
	
	mu := &monitoring.Mu
	latest := monitoring.Latest
	mu.RLock()
	defer mu.RUnlock()
	w.Header().Set("Content-Type","Application.json")
	json.NewEncoder(w).Encode(latest)
}

func main() {
	
	go monitoring.NodeMonitor()
	 http.HandleFunc("/status", statusHandler)
	 http.ListenAndServe(":8080",nil)

}