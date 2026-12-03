package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"relic-backend/internal/config"
	"relic-backend/internal/fabric"
	"relic-backend/internal/handler"
	"relic-backend/internal/ipfs"
)

func main() {
	cfg := config.Load()

	fabricMgr := fabric.NewManager(cfg)
	defer fabricMgr.Close()

	ipfsClient := ipfs.NewClient(cfg.IPFSAPIURL, cfg.IPFSGatewayURL, cfg.LocalUploadDir)
	h := handler.New(cfg, fabricMgr, ipfsClient)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Org"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api/v1")
	{
		api.GET("/health", h.Health)
		api.GET("/identities", h.ListIdentities)
		api.GET("/stats", h.GetStats)

		// 文物全生命周期接口
		api.GET("/relics", h.ListRelics)
		api.POST("/relics", h.RegisterRelic)
		api.GET("/relics/:id", h.GetRelic)
		api.GET("/relics/:id/history", h.GetRelicHistory)
		api.POST("/relics/:id/appraise", h.AppraiseRelic)
		api.POST("/relics/:id/transfer/initiate", h.InitiateTransfer)
		api.POST("/relics/:id/transfer/accept", h.AcceptTransfer)
		api.POST("/relics/:id/transfer/cancel", h.CancelTransfer)
		api.POST("/relics/:id/transfer/direct", h.DirectTransfer)
		api.POST("/relics/:id/media", h.UpdateRelicMedia)

		// 隐私数据集合（PDC）访问演示接口
		api.GET("/relics/:id/private/appraisal", h.ReadAppraisalPrivate)
		api.GET("/relics/:id/private/transfer", h.ReadTransferPrivate)

		// 链下大文件（IPFS）上传、代理访问与防篡改校验
		api.POST("/files/upload", h.UploadFile)
		api.GET("/files/ipfs/:cid", h.GetIPFSFile)
		api.POST("/files/verify", h.VerifyFile)

		// 区块链与交易浏览器（QSCC）
		api.GET("/blockchain/info", h.GetBlockchainInfo)
		api.GET("/blockchain/blocks", h.GetRecentBlocks)
		api.GET("/blockchain/blocks/:number", h.GetBlockByNumber)
		api.GET("/blockchain/tx/:txId", h.GetTransactionByID)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("正在关闭 Fabric 连接并退出服务...")
		fabricMgr.Close()
		os.Exit(0)
	}()

	addr := ":" + cfg.Port
	log.Printf("Fabric 社会文物管理平台后端已启动，监听地址 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}
