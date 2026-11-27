package config

import (
	"log"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

type Node struct {
	RpcName string
	Client  *ethclient.Client
}

var PublicRpc string
var AlchemyRpc string
var PublicClient *ethclient.Client
var AlchemyClient *ethclient.Client
var Nodes []Node

func init(){
 err := godotenv.Load()
 if err != nil{
	log.Fatal("Cant load .env")
 }
PublicRpc = os.Getenv("PUBLIC_RPC")
AlchemyRpc = os.Getenv("ALCHEMY_RPC")

PublicClient,_ = ethclient.Dial(PublicRpc)
AlchemyClient,_ = ethclient.Dial(AlchemyRpc)

Nodes = []Node{
		{RpcName: "public" , Client : PublicClient},
		{RpcName: "alchemy" , Client : AlchemyClient},
	};

}