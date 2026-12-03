package main

import (
	"log"
	"os"

	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func main() {
	chaincode, err := contractapi.NewChaincode(&RelicContract{})
	if err != nil {
		log.Panicf("创建文物管理链码失败: %v", err)
	}

	// Fabric 2.5 CCAAS（外部链码服务）模式
	if addr := os.Getenv("CHAINCODE_SERVER_ADDRESS"); addr != "" {
		ccid := os.Getenv("CHAINCODE_ID")
		if ccid == "" {
			log.Panic("CCAAS 模式必须设置 CHAINCODE_ID 环境变量")
		}
		server := &shim.ChaincodeServer{
			CCID:     ccid,
			Address:  addr,
			CC:       chaincode,
			TLSProps: shim.TLSProperties{Disabled: true},
		}
		log.Printf("文物管理链码 CCAAS 服务启动: addr=%s ccid=%s", addr, ccid)
		if err := server.Start(); err != nil {
			log.Panicf("启动 CCAAS 链码服务失败: %v", err)
		}
		return
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("启动文物管理链码失败: %v", err)
	}
}
