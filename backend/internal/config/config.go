package config

import (
	"os"
	"path/filepath"
)

// OrgConfig 单个联盟组织的连接与证书配置
type OrgConfig struct {
	Key          string   `json:"key"`
	MSPID        string   `json:"mspId"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	Description  string   `json:"description"`
	PeerEndpoint string   `json:"peerEndpoint"`
	GatewayPeer  string   `json:"gatewayPeer"`
	TLSCertPath  string   `json:"-"`
	CertDir      string   `json:"-"`
	KeyDir       string   `json:"-"`
	Permissions  []string `json:"permissions"`
	PrivateColls []string `json:"privateCollections"`
}

// Config 后端全局配置
type Config struct {
	Port            string
	ChannelName     string
	ChaincodeName   string
	NetworkDir      string
	IPFSAPIURL      string
	IPFSGatewayURL  string
	LocalUploadDir  string
	Orgs            map[string]OrgConfig
	OrgOrder        []string
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func resolveRootDir() string {
	if v := os.Getenv("RELIC_ROOT_DIR"); v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			return abs
		}
		return v
	}
	candidates := []string{".", ".."}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates, exeDir, filepath.Dir(exeDir))
	}
	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(abs, "network", "crypto-config")); err == nil {
			return abs
		}
	}
	abs, _ := filepath.Abs(".")
	return abs
}

func Load() *Config {
	absRoot := resolveRootDir()
	netDir := filepath.Join(absRoot, "network")
	cryptoDir := filepath.Join(netDir, "crypto-config", "peerOrganizations")

	orgs := map[string]OrgConfig{
		"museumA": {
			Key:          "museumA",
			MSPID:        "MuseumAMSP",
			Name:         "广东省博物馆",
			Role:         "MUSEUM",
			Description:  "联盟博物馆机构 A，可登记文物、发起/签收跨馆流转，并查看博物馆间保密交接协议。",
			PeerEndpoint: envOrDefault("MUSEUMA_PEER_ENDPOINT", "localhost:7051"),
			GatewayPeer:  "peer0.museum-a.relic.com",
			TLSCertPath:  filepath.Join(cryptoDir, "museum-a.relic.com", "peers", "peer0.museum-a.relic.com", "tls", "ca.crt"),
			CertDir:      filepath.Join(cryptoDir, "museum-a.relic.com", "users", "Admin@museum-a.relic.com", "msp", "signcerts"),
			KeyDir:       filepath.Join(cryptoDir, "museum-a.relic.com", "users", "Admin@museum-a.relic.com", "msp", "keystore"),
			Permissions:  []string{"登记文物", "发起跨馆流转", "签收流转文物", "上传数字存证", "读写博物馆保密协议", "全生命周期查询"},
			PrivateColls: []string{"museumTransferPrivateCollection"},
		},
		"museumB": {
			Key:          "museumB",
			MSPID:        "MuseumBMSP",
			Name:         "上海博物馆",
			Role:         "MUSEUM",
			Description:  "联盟博物馆机构 B，可登记文物、发起/签收跨馆流转，并查看博物馆间保密交接协议。",
			PeerEndpoint: envOrDefault("MUSEUMB_PEER_ENDPOINT", "localhost:9051"),
			GatewayPeer:  "peer0.museum-b.relic.com",
			TLSCertPath:  filepath.Join(cryptoDir, "museum-b.relic.com", "peers", "peer0.museum-b.relic.com", "tls", "ca.crt"),
			CertDir:      filepath.Join(cryptoDir, "museum-b.relic.com", "users", "Admin@museum-b.relic.com", "msp", "signcerts"),
			KeyDir:       filepath.Join(cryptoDir, "museum-b.relic.com", "users", "Admin@museum-b.relic.com", "msp", "keystore"),
			Permissions:  []string{"登记文物", "发起跨馆流转", "签收流转文物", "上传数字存证", "读写博物馆保密协议", "全生命周期查询"},
			PrivateColls: []string{"museumTransferPrivateCollection"},
		},
		"appraisal": {
			Key:          "appraisal",
			MSPID:        "AppraisalMSP",
			Name:         "国家文物鉴定中心",
			Role:         "APPRAISAL",
			Description:  "权威第三方鉴定机构，负责文物真伪鉴定与定级，并独占访问实验室隐私检测数据集合。",
			PeerEndpoint: envOrDefault("APPRAISAL_PEER_ENDPOINT", "localhost:11051"),
			GatewayPeer:  "peer0.appraisal.relic.com",
			TLSCertPath:  filepath.Join(cryptoDir, "appraisal.relic.com", "peers", "peer0.appraisal.relic.com", "tls", "ca.crt"),
			CertDir:      filepath.Join(cryptoDir, "appraisal.relic.com", "users", "Admin@appraisal.relic.com", "msp", "signcerts"),
			KeyDir:       filepath.Join(cryptoDir, "appraisal.relic.com", "users", "Admin@appraisal.relic.com", "msp", "keystore"),
			Permissions:  []string{"提交鉴定结论与定级", "上传鉴定报告存证", "读写鉴定机构隐私数据", "全生命周期查询"},
			PrivateColls: []string{"appraisalPrivateCollection"},
		},
	}

	return &Config{
		Port:           envOrDefault("PORT", "8080"),
		ChannelName:    envOrDefault("CHANNEL_NAME", "relicchannel"),
		ChaincodeName:  envOrDefault("CHAINCODE_NAME", "relic"),
		NetworkDir:     netDir,
		IPFSAPIURL:     envOrDefault("IPFS_API_URL", "http://127.0.0.1:15001"),
		IPFSGatewayURL: envOrDefault("IPFS_GATEWAY_URL", "http://127.0.0.1:18080"),
		LocalUploadDir: envOrDefault("LOCAL_UPLOAD_DIR", filepath.Join(absRoot, "backend", "uploads")),
		Orgs:           orgs,
		OrgOrder:       []string{"museumA", "museumB", "appraisal"},
	}
}
