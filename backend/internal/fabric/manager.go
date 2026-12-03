package fabric

import (
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/hash"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/protobuf/proto"

	"relic-backend/internal/config"
)

type orgSession struct {
	cfg      config.OrgConfig
	conn     *grpc.ClientConn
	gateway  *client.Gateway
	network  *client.Network
	contract *client.Contract
	qscc     *client.Contract
}

// Manager 管理所有联盟组织的 Fabric Gateway 连接
type Manager struct {
	cfg      *config.Config
	mu       sync.RWMutex
	sessions map[string]*orgSession
}

// ChainInfoDTO 区块链概要信息
type ChainInfoDTO struct {
	ChannelName       string `json:"channelName"`
	ChaincodeName     string `json:"chaincodeName"`
	Height            uint64 `json:"height"`
	CurrentBlockHash  string `json:"currentBlockHash"`
	PreviousBlockHash string `json:"previousBlockHash"`
	EndorsementPolicy string `json:"endorsementPolicy"`
	Organizations     []config.OrgConfig `json:"organizations"`
}

// TxBriefDTO 区块内交易摘要
type TxBriefDTO struct {
	TxID           string `json:"txId"`
	ChannelID      string `json:"channelId"`
	Type           string `json:"type"`
	Timestamp      string `json:"timestamp"`
	ValidationCode string `json:"validationCode"`
	Valid          bool   `json:"valid"`
}

// BlockDTO 区块详情
type BlockDTO struct {
	Number       uint64       `json:"number"`
	DataHash     string       `json:"dataHash"`
	PreviousHash string       `json:"previousHash"`
	TxCount      int          `json:"txCount"`
	Transactions []TxBriefDTO `json:"transactions"`
}

// SubmitResult 交易提交结果（带真实 TxID 与区块号）
type SubmitResult struct {
	Payload     []byte `json:"-"`
	TxID        string `json:"txId"`
	BlockNumber uint64 `json:"blockNumber"`
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		cfg:      cfg,
		sessions: make(map[string]*orgSession),
	}
}

// Close 关闭所有 gRPC 与 Gateway 连接
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.gateway != nil {
			_ = s.gateway.Close()
		}
		if s.conn != nil {
			_ = s.conn.Close()
		}
	}
	m.sessions = make(map[string]*orgSession)
}

// GetSession 获取或懒加载指定组织的 Gateway 会话
func (m *Manager) getSession(orgKey string) (*orgSession, error) {
	if orgKey == "" {
		orgKey = "museumA"
	}
	m.mu.RLock()
	if s, ok := m.sessions[orgKey]; ok {
		m.mu.RUnlock()
		return s, nil
	}
	m.mu.RUnlock()

	orgCfg, ok := m.cfg.Orgs[orgKey]
	if !ok {
		return nil, fmt.Errorf("未知的联盟组织标识 %q，可选: museumA | museumB | appraisal", orgKey)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[orgKey]; ok {
		return s, nil
	}

	conn, err := newGRPCConnection(orgCfg)
	if err != nil {
		return nil, fmt.Errorf("连接 %s Peer 失败: %w", orgCfg.MSPID, err)
	}

	id, err := newIdentity(orgCfg)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("加载 %s 证书失败: %w", orgCfg.MSPID, err)
	}

	sign, err := newSign(orgCfg)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("加载 %s 私钥失败: %w", orgCfg.MSPID, err)
	}

	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithHash(hash.SHA256),
		client.WithClientConnection(conn),
		client.WithEvaluateTimeout(10*time.Second),
		client.WithEndorseTimeout(20*time.Second),
		client.WithSubmitTimeout(15*time.Second),
		client.WithCommitStatusTimeout(1*time.Minute),
	)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("创建 %s Fabric Gateway 失败: %w", orgCfg.MSPID, err)
	}

	network := gw.GetNetwork(m.cfg.ChannelName)
	session := &orgSession{
		cfg:      orgCfg,
		conn:     conn,
		gateway:  gw,
		network:  network,
		contract: network.GetContract(m.cfg.ChaincodeName),
		qscc:     network.GetContract("qscc"),
	}
	m.sessions[orgKey] = session
	return session, nil
}

// Evaluate 只读查询链码
func (m *Manager) Evaluate(orgKey, fn string, args ...string) ([]byte, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	return s.contract.EvaluateTransaction(fn, args...)
}

// Submit 提交交易并等待区块提交确认，返回真实结果、TxID 与区块号
func (m *Manager) Submit(orgKey, fn string, args ...string) (*SubmitResult, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	proposal, err := s.contract.NewProposal(fn, client.WithArguments(args...))
	if err != nil {
		return nil, err
	}
	txn, err := proposal.Endorse()
	if err != nil {
		return nil, err
	}
	commit, err := txn.Submit()
	if err != nil {
		return nil, err
	}
	status, err := commit.Status()
	if err != nil {
		return nil, err
	}
	if !status.Successful {
		return nil, fmt.Errorf("交易 %s 提交未通过验证，状态码: %d", status.TransactionID, status.Code)
	}
	return &SubmitResult{
		Payload:     txn.Result(),
		TxID:        status.TransactionID,
		BlockNumber: status.BlockNumber,
	}, nil
}

// SubmitPrivate 提交含 Transient Map 的隐私数据交易（指定集合背书组织）
func (m *Manager) SubmitPrivate(orgKey, fn string, transient map[string][]byte, endorsingOrgs ...string) (*SubmitResult, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	opts := []client.ProposalOption{
		client.WithTransient(transient),
	}
	if len(endorsingOrgs) > 0 {
		opts = append(opts, client.WithEndorsingOrganizations(endorsingOrgs...))
	}
	proposal, err := s.contract.NewProposal(fn, opts...)
	if err != nil {
		return nil, err
	}
	txn, err := proposal.Endorse()
	if err != nil {
		return nil, err
	}
	commit, err := txn.Submit()
	if err != nil {
		return nil, err
	}
	status, err := commit.Status()
	if err != nil {
		return nil, err
	}
	if !status.Successful {
		return nil, fmt.Errorf("隐私交易 %s 提交失败，状态码: %d", status.TransactionID, status.Code)
	}
	return &SubmitResult{
		Payload:     txn.Result(),
		TxID:        status.TransactionID,
		BlockNumber: status.BlockNumber,
	}, nil
}

// GetChainInfo 通过 qscc 查询通道实时块高与最新区块哈希
func (m *Manager) GetChainInfo(orgKey string) (*ChainInfoDTO, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	raw, err := s.qscc.EvaluateTransaction("GetChainInfo", m.cfg.ChannelName)
	if err != nil {
		return nil, fmt.Errorf("查询链信息失败: %w", err)
	}
	var info common.BlockchainInfo
	if err := proto.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("解析 BlockchainInfo 失败: %w", err)
	}
	orgs := make([]config.OrgConfig, 0, len(m.cfg.OrgOrder))
	for _, k := range m.cfg.OrgOrder {
		orgs = append(orgs, m.cfg.Orgs[k])
	}
	return &ChainInfoDTO{
		ChannelName:       m.cfg.ChannelName,
		ChaincodeName:     m.cfg.ChaincodeName,
		Height:            info.Height,
		CurrentBlockHash:  hex.EncodeToString(info.CurrentBlockHash),
		PreviousBlockHash: hex.EncodeToString(info.PreviousBlockHash),
		EndorsementPolicy: "OutOf(2, 'MuseumAMSP.peer', 'MuseumBMSP.peer', 'AppraisalMSP.peer')",
		Organizations:     orgs,
	}, nil
}

// GetBlockByNumber 通过 qscc 查询指定编号区块并解析交易明细
func (m *Manager) GetBlockByNumber(orgKey string, blockNum uint64) (*BlockDTO, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	raw, err := s.qscc.EvaluateTransaction("GetBlockByNumber", m.cfg.ChannelName, strconv.FormatUint(blockNum, 10))
	if err != nil {
		return nil, fmt.Errorf("查询区块 #%d 失败: %w", blockNum, err)
	}
	var block common.Block
	if err := proto.Unmarshal(raw, &block); err != nil {
		return nil, fmt.Errorf("解析区块 #%d 失败: %w", blockNum, err)
	}
	return parseBlock(&block), nil
}

// GetRecentBlocks 获取最近 N 个区块（倒序）
func (m *Manager) GetRecentBlocks(orgKey string, limit int) ([]*BlockDTO, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	info, err := m.GetChainInfo(orgKey)
	if err != nil {
		return nil, err
	}
	if info.Height == 0 {
		return []*BlockDTO{}, nil
	}
	blocks := make([]*BlockDTO, 0, limit)
	for i := 0; i < limit; i++ {
		if uint64(i) >= info.Height {
			break
		}
		num := info.Height - 1 - uint64(i)
		b, err := m.GetBlockByNumber(orgKey, num)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

// GetTransactionByID 通过 qscc 查询单笔交易详情
func (m *Manager) GetTransactionByID(orgKey, txID string) (*TxBriefDTO, error) {
	s, err := m.getSession(orgKey)
	if err != nil {
		return nil, err
	}
	raw, err := s.qscc.EvaluateTransaction("GetTransactionByID", m.cfg.ChannelName, txID)
	if err != nil {
		return nil, fmt.Errorf("查询交易 %s 失败: %w", txID, err)
	}
	var pt peer.ProcessedTransaction
	if err := proto.Unmarshal(raw, &pt); err != nil {
		return nil, fmt.Errorf("解析交易 %s 失败: %w", txID, err)
	}
	dto := parseEnvelope(pt.TransactionEnvelope, pt.ValidationCode)
	if dto.TxID == "" {
		dto.TxID = txID
	}
	return &dto, nil
}

func parseBlock(block *common.Block) *BlockDTO {
	dto := &BlockDTO{
		Number:       block.Header.Number,
		DataHash:     hex.EncodeToString(block.Header.DataHash),
		PreviousHash: hex.EncodeToString(block.Header.PreviousHash),
		Transactions: make([]TxBriefDTO, 0),
	}

	var txFilter []byte
	if block.Metadata != nil && len(block.Metadata.Metadata) > int(common.BlockMetadataIndex_TRANSACTIONS_FILTER) {
		txFilter = block.Metadata.Metadata[common.BlockMetadataIndex_TRANSACTIONS_FILTER]
	}

	if block.Data != nil {
		for idx, envBytes := range block.Data.Data {
			var env common.Envelope
			if err := proto.Unmarshal(envBytes, &env); err != nil {
				continue
			}
			var code int32
			if idx < len(txFilter) {
				code = int32(txFilter[idx])
			}
			dto.Transactions = append(dto.Transactions, parseEnvelope(&env, code))
		}
	}
	dto.TxCount = len(dto.Transactions)
	return dto
}

func parseEnvelope(env *common.Envelope, validationCode int32) TxBriefDTO {
	codeName := peer.TxValidationCode_name[validationCode]
	if codeName == "" {
		codeName = fmt.Sprintf("CODE_%d", validationCode)
	}
	dto := TxBriefDTO{
		ValidationCode: codeName,
		Valid:          validationCode == int32(peer.TxValidationCode_VALID),
	}
	if env == nil || len(env.Payload) == 0 {
		return dto
	}
	var payload common.Payload
	if err := proto.Unmarshal(env.Payload, &payload); err != nil || payload.Header == nil {
		return dto
	}
	var chHeader common.ChannelHeader
	if err := proto.Unmarshal(payload.Header.ChannelHeader, &chHeader); err != nil {
		return dto
	}
	dto.TxID = chHeader.TxId
	dto.ChannelID = chHeader.ChannelId
	dto.Type = common.HeaderType_name[chHeader.Type]
	if chHeader.Timestamp != nil {
		dto.Timestamp = chHeader.Timestamp.AsTime().UTC().Format(time.RFC3339)
	}
	return dto
}

func newGRPCConnection(orgCfg config.OrgConfig) (*grpc.ClientConn, error) {
	certPEM, err := os.ReadFile(orgCfg.TLSCertPath)
	if err != nil {
		return nil, fmt.Errorf("读取 TLS 证书 %s 失败: %w", orgCfg.TLSCertPath, err)
	}
	cert, err := identity.CertificateFromPEM(certPEM)
	if err != nil {
		return nil, err
	}
	certPool := x509.NewCertPool()
	certPool.AddCert(cert)
	transportCredentials := credentials.NewClientTLSFromCert(certPool, orgCfg.GatewayPeer)
	return grpc.NewClient(orgCfg.PeerEndpoint, grpc.WithTransportCredentials(transportCredentials))
}

func newIdentity(orgCfg config.OrgConfig) (*identity.X509Identity, error) {
	certPEM, err := readFirstFile(orgCfg.CertDir)
	if err != nil {
		return nil, err
	}
	cert, err := identity.CertificateFromPEM(certPEM)
	if err != nil {
		return nil, err
	}
	return identity.NewX509Identity(orgCfg.MSPID, cert)
}

func newSign(orgCfg config.OrgConfig) (identity.Sign, error) {
	keyPEM, err := readFirstFile(orgCfg.KeyDir)
	if err != nil {
		return nil, err
	}
	privateKey, err := identity.PrivateKeyFromPEM(keyPEM)
	if err != nil {
		return nil, err
	}
	return identity.NewPrivateKeySign(privateKey)
}

func readFirstFile(dirPath string) ([]byte, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录 %s 失败: %w", dirPath, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			return os.ReadFile(filepath.Join(dirPath, entry.Name()))
		}
	}
	return nil, fmt.Errorf("目录 %s 下没有可用文件", dirPath)
}
