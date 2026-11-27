package monitoring

import (
	"node-monitor/config"
	"sync"
	"time"
)

var Mu sync.RWMutex
var Latest []BlockInfo
var  node = config.Nodes
var result = make([]BlockInfo,0,len(node))
func check(){
	ch := nodePing()
	 for i := 0; i < len(node); i++{
		result = append(result, <-ch)
	 }
	 Mu.Lock()
	 Latest = result
	 defer Mu.Unlock()
}

func NodeMonitor(){
	check()
	ticker := time.NewTicker(10* time.Second)
	defer ticker.Stop()
	for range ticker.C{
		check()
	}
}
