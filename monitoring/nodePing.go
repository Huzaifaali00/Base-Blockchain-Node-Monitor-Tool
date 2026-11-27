package monitoring

import (
	"context"
	"log"
	"node-monitor/config"
	"sync"
	"time"
)

type BlockInfo struct{
	RpcNode string `json:"rpcnode"`
	Block uint64 `json:"block"`
	TxTime time.Duration `json:"txtime"`
	Err error`json:"err"`
}

var wg sync.WaitGroup

func nodePing() <- chan BlockInfo {
	node := config.Nodes
ch := make(chan BlockInfo, len(node))
 ctx,cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
wg.Add(len(node))
	for _,n := range node {
		if config.PublicClient == nil{
			log.Fatal("PublicClient is nil")
		}
	go func(n config.Node) {
	 r := BlockInfo{RpcNode: n.RpcName}
	 block1,err := n.Client.HeaderByNumber(ctx,nil)
	 if err != nil{
		r.Err = err
	 }else{
	 blockAge := time.Since(time.Unix(int64(block1.Time),0))
	 r.Block = block1.Number.Uint64(); r.TxTime = blockAge;
	 ch <- r
	}
	 wg.Done()
	}(n)
	}
	wg.Wait()
	
	return ch
}



