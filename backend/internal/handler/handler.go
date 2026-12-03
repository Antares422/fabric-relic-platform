package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hyperledger/fabric-gateway/pkg/client"
	"google.golang.org/grpc/status"

	"relic-backend/internal/config"
	"relic-backend/internal/fabric"
	"relic-backend/internal/ipfs"
)

type Handler struct {
	cfg    *config.Config
	fabric *fabric.Manager
	ipfs   *ipfs.Client
}

func New(cfg *config.Config, fm *fabric.Manager, ic *ipfs.Client) *Handler {
	return &Handler{
		cfg:    cfg,
		fabric: fm,
		ipfs:   ic,
	}
}

func (h *Handler) currentOrg(c *gin.Context) string {
	org := strings.TrimSpace(c.GetHeader("X-Org"))
	if org == "" {
		org = strings.TrimSpace(c.Query("org"))
	}
	if org == "" {
		org = "museumA"
	}
	return org
}

func okJSON(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    data,
	})
}

func failJSON(c *gin.Context, httpCode int, msg string) {
	c.JSON(httpCode, gin.H{
		"code":    httpCode,
		"message": msg,
	})
}

// extractFabricError 从 Fabric Gateway 错误中提取友好的中文/链码错误原因
func extractFabricError(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	var endorseErr *client.EndorseError
	var submitErr *client.SubmitError
	var commitStatusErr *client.CommitStatusError
	var commitErr *client.CommitError

	msg := err.Error()
	if errors.As(err, &endorseErr) {
		msg = detailFromGRPC(endorseErr)
	} else if errors.As(err, &submitErr) {
		msg = detailFromGRPC(submitErr)
	} else if errors.As(err, &commitStatusErr) {
		msg = detailFromGRPC(commitStatusErr)
	} else if errors.As(err, &commitErr) {
		msg = commitErr.Error()
	} else {
		msg = detailFromGRPC(err)
	}

	httpCode := http.StatusBadRequest
	lower := strings.ToLower(msg)
	if strings.Contains(msg, "权限不足") ||
		strings.Contains(msg, "无权") ||
		strings.Contains(lower, "access denied") ||
		strings.Contains(lower, "does not have read access") ||
		strings.Contains(lower, "creator org unknown") {
		httpCode = http.StatusForbidden
	} else if strings.Contains(msg, "不存在") ||
		strings.Contains(msg, "暂无") ||
		strings.Contains(lower, "no such transaction") ||
		strings.Contains(lower, "not found") {
		httpCode = http.StatusNotFound
	}
	return httpCode, msg
}

func detailFromGRPC(err error) string {
	st := status.Convert(err)
	if st == nil {
		return err.Error()
	}
	var parts []string
	for _, detail := range st.Details() {
		parts = append(parts, fmt.Sprintf("%v", detail))
	}
	if len(parts) > 0 {
		return strings.Join(parts, " | ")
	}
	if st.Message() != "" {
		return st.Message()
	}
	return err.Error()
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	ipfsOK, ipfsVer := h.ipfs.Ping()
	chainInfo, chainErr := h.fabric.GetChainInfo("museumA")

	fabricOK := chainErr == nil
	var height uint64
	if chainInfo != nil {
		height = chainInfo.Height
	}
	resp := gin.H{
		"status":      "ok",
		"fabricReady": fabricOK,
		"blockHeight": height,
		"channelName": h.cfg.ChannelName,
		"ipfsReady":   ipfsOK,
		"ipfsVersion": ipfsVer,
	}
	if chainErr != nil {
		resp["fabricError"] = chainErr.Error()
	}
	okJSON(c, resp)
}

// ListIdentities 返回可切换的联盟链组织身份列表
func (h *Handler) ListIdentities(c *gin.Context) {
	list := make([]config.OrgConfig, 0, len(h.cfg.OrgOrder))
	for _, k := range h.cfg.OrgOrder {
		list = append(list, h.cfg.Orgs[k])
	}
	okJSON(c, list)
}

// GetStats 获取统计看板数据
func (h *Handler) GetStats(c *gin.Context) {
	raw, err := h.fabric.Evaluate(h.currentOrg(c), "GetStats")
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var stats interface{}
	_ = json.Unmarshal(raw, &stats)
	okJSON(c, stats)
}

// ListRelics 查询文物列表（支持 CouchDB 富查询与关键词过滤）
func (h *Handler) ListRelics(c *gin.Context) {
	org := h.currentOrg(c)
	statusParam := strings.TrimSpace(c.Query("status"))
	ownerMSP := strings.TrimSpace(c.Query("ownerMsp"))
	category := strings.TrimSpace(c.Query("category"))
	era := strings.TrimSpace(c.Query("era"))
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))

	var raw []byte
	var err error
	if statusParam != "" || ownerMSP != "" || category != "" || era != "" {
		raw, err = h.fabric.Evaluate(org, "QueryRelicsByFilter", statusParam, ownerMSP, category, era)
	} else {
		raw, err = h.fabric.Evaluate(org, "QueryAllRelics")
	}
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}

	var relics []map[string]interface{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &relics)
	}
	if relics == nil {
		relics = []map[string]interface{}{}
	}

	if keyword != "" {
		filtered := make([]map[string]interface{}, 0, len(relics))
		for _, r := range relics {
			haystack := strings.ToLower(fmt.Sprintf("%v %v %v %v %v",
				r["relicId"], r["name"], r["era"], r["category"], r["description"]))
			if strings.Contains(haystack, keyword) {
				filtered = append(filtered, r)
			}
		}
		relics = filtered
	}
	okJSON(c, relics)
}

// GetRelic 查询单件文物详情
func (h *Handler) GetRelic(c *gin.Context) {
	id := c.Param("id")
	raw, err := h.fabric.Evaluate(h.currentOrg(c), "QueryRelic", id)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(raw, &relic)
	okJSON(c, relic)
}

// RegisterRelicRequest 文物登记请求
type RegisterRelicRequest struct {
	RelicID     string `json:"relicId" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Era         string `json:"era"`
	Category    string `json:"category"`
	Material    string `json:"material"`
	Dimensions  string `json:"dimensions"`
	Description string `json:"description"`
	ImageHash   string `json:"imageHash"`
	ImageCID    string `json:"imageCid"`
	Model3DHash string `json:"model3dHash"`
	Model3DCID  string `json:"model3dCid"`
}

// RegisterRelic 登记新文物
func (h *Handler) RegisterRelic(c *gin.Context) {
	var req RegisterRelicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failJSON(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}
	res, err := h.fabric.Submit(
		h.currentOrg(c),
		"RegisterRelic",
		req.RelicID,
		req.Name,
		req.Era,
		req.Category,
		req.Material,
		req.Dimensions,
		req.Description,
		req.ImageHash,
		req.ImageCID,
		req.Model3DHash,
		req.Model3DCID,
	)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	okJSON(c, gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	})
}

// AppraisePrivateInput 鉴定机构机密细节（写入 appraisalPrivateCollection）
type AppraisePrivateInput struct {
	InternalValuation string `json:"internalValuation"`
	LabTestMethod     string `json:"labTestMethod"`
	RawSpectrumHash   string `json:"rawSpectrumHash"`
	ConfidentialNotes string `json:"confidentialNotes"`
}

// AppraiseRelicRequest 鉴定请求
type AppraiseRelicRequest struct {
	ExpertName    string                `json:"expertName" binding:"required"`
	ExpertCertNo  string                `json:"expertCertNo"`
	Result        string                `json:"result" binding:"required"` // AUTHENTIC | SUSPECTED_FAKE | NEEDS_FURTHER_TEST
	Grade         string                `json:"grade"`
	EstimatedEra  string                `json:"estimatedEra"`
	Conclusion    string                `json:"conclusion" binding:"required"`
	ReportHash    string                `json:"reportHash"`
	ReportCID     string                `json:"reportCid"`
	PrivateDetail *AppraisePrivateInput `json:"privateDetail,omitempty"`
}

// AppraiseRelic 鉴定机构鉴定文物
func (h *Handler) AppraiseRelic(c *gin.Context) {
	id := c.Param("id")
	org := h.currentOrg(c)
	var req AppraiseRelicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failJSON(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	res, err := h.fabric.Submit(
		org,
		"AppraiseRelic",
		id,
		req.ExpertName,
		req.ExpertCertNo,
		req.Result,
		req.Grade,
		req.EstimatedEra,
		req.Conclusion,
		req.ReportHash,
		req.ReportCID,
	)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}

	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	resp := gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	}

	// 若携带隐私鉴定细节，写入 appraisalPrivateCollection（仅 AppraisalMSP 节点背书与存储）
	if req.PrivateDetail != nil && (req.PrivateDetail.InternalValuation != "" || req.PrivateDetail.LabTestMethod != "" || req.PrivateDetail.ConfidentialNotes != "") {
		privPayload, _ := json.Marshal(map[string]string{
			"relicId":           id,
			"internalValuation": req.PrivateDetail.InternalValuation,
			"labTestMethod":     req.PrivateDetail.LabTestMethod,
			"rawSpectrumHash":   req.PrivateDetail.RawSpectrumHash,
			"confidentialNotes": req.PrivateDetail.ConfidentialNotes,
		})
		privRes, privErr := h.fabric.SubmitPrivate(
			org,
			"SaveAppraisalPrivateDetail",
			map[string][]byte{"appraisal_private": privPayload},
			"AppraisalMSP",
		)
		if privErr != nil {
			code, msg := extractFabricError(privErr)
			failJSON(c, code, "公开鉴定已上链，但写入隐私数据集合失败: "+msg)
			return
		}
		var privObj interface{}
		_ = json.Unmarshal(privRes.Payload, &privObj)
		resp["privateDetail"] = privObj
		resp["privateTxId"] = privRes.TxID
		resp["privateBlockNumber"] = privRes.BlockNumber
	}

	okJSON(c, resp)
}

// TransferPrivateInput 博物馆保密流转协议（写入 museumTransferPrivateCollection）
type TransferPrivateInput struct {
	InsuranceValue    string `json:"insuranceValue"`
	EscortCompany     string `json:"escortCompany"`
	AgreementHash     string `json:"agreementHash"`
	ConfidentialTerms string `json:"confidentialTerms"`
}

// InitiateTransferRequest 发起跨馆流转请求
type InitiateTransferRequest struct {
	ToOrgMSP         string                `json:"toOrgMsp" binding:"required"`
	Purpose          string                `json:"purpose" binding:"required"`
	Remark           string                `json:"remark"`
	PrivateAgreement *TransferPrivateInput `json:"privateAgreement,omitempty"`
}

// InitiateTransfer 发起两步跨馆流转
func (h *Handler) InitiateTransfer(c *gin.Context) {
	id := c.Param("id")
	org := h.currentOrg(c)
	var req InitiateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failJSON(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	res, err := h.fabric.Submit(org, "InitiateTransfer", id, req.ToOrgMSP, req.Purpose, req.Remark)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}

	var relicMap map[string]interface{}
	_ = json.Unmarshal(res.Payload, &relicMap)
	resp := gin.H{
		"relic":       relicMap,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	}

	// 若附带保密交接协议，写入 museumTransferPrivateCollection（仅 MuseumA / MuseumB 可读）
	if req.PrivateAgreement != nil && (req.PrivateAgreement.InsuranceValue != "" || req.PrivateAgreement.EscortCompany != "" || req.PrivateAgreement.ConfidentialTerms != "") {
		transferID := ""
		if pt, ok := relicMap["pendingTransfer"].(map[string]interface{}); ok {
			if tid, ok := pt["transferId"].(string); ok {
				transferID = tid
			}
		}
		orgCfg := h.cfg.Orgs[org]
		privPayload, _ := json.Marshal(map[string]string{
			"relicId":           id,
			"transferId":        transferID,
			"insuranceValue":    req.PrivateAgreement.InsuranceValue,
			"escortCompany":     req.PrivateAgreement.EscortCompany,
			"agreementHash":     req.PrivateAgreement.AgreementHash,
			"confidentialTerms": req.PrivateAgreement.ConfidentialTerms,
		})
		privRes, privErr := h.fabric.SubmitPrivate(
			org,
			"SaveTransferPrivateAgreement",
			map[string][]byte{"transfer_private": privPayload},
			orgCfg.MSPID,
		)
		if privErr != nil {
			code, msg := extractFabricError(privErr)
			failJSON(c, code, "流转单已上链，但写入博物馆保密协议失败: "+msg)
			return
		}
		var privObj interface{}
		_ = json.Unmarshal(privRes.Payload, &privObj)
		resp["privateAgreement"] = privObj
		resp["privateTxId"] = privRes.TxID
		resp["privateBlockNumber"] = privRes.BlockNumber
	}

	okJSON(c, resp)
}

// AcceptTransfer 目标博物馆签收文物
func (h *Handler) AcceptTransfer(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		ReceiveRemark string `json:"receiveRemark"`
	}
	_ = c.ShouldBindJSON(&req)

	res, err := h.fabric.Submit(h.currentOrg(c), "AcceptTransfer", id, req.ReceiveRemark)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	okJSON(c, gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	})
}

// CancelTransfer 发起方撤销流转
func (h *Handler) CancelTransfer(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)

	res, err := h.fabric.Submit(h.currentOrg(c), "CancelTransfer", id, req.Reason)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	okJSON(c, gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	})
}

// DirectTransfer 一步直接流转
func (h *Handler) DirectTransfer(c *gin.Context) {
	id := c.Param("id")
	var req InitiateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failJSON(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}
	res, err := h.fabric.Submit(h.currentOrg(c), "TransferRelic", id, req.ToOrgMSP, req.Purpose, req.Remark)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	okJSON(c, gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	})
}

// UpdateRelicMedia 更新文物高清图/3D模型/附件哈希与 CID
func (h *Handler) UpdateRelicMedia(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		ImageHash   string                 `json:"imageHash"`
		ImageCID    string                 `json:"imageCid"`
		Model3DHash string                 `json:"model3dHash"`
		Model3DCID  string                 `json:"model3dCid"`
		Attachment  map[string]interface{} `json:"attachment,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		failJSON(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}
	attJSON := ""
	if req.Attachment != nil {
		b, _ := json.Marshal(req.Attachment)
		attJSON = string(b)
	}
	res, err := h.fabric.Submit(
		h.currentOrg(c),
		"UpdateRelicMedia",
		id,
		req.ImageHash,
		req.ImageCID,
		req.Model3DHash,
		req.Model3DCID,
		attJSON,
	)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic interface{}
	_ = json.Unmarshal(res.Payload, &relic)
	okJSON(c, gin.H{
		"relic":       relic,
		"txId":        res.TxID,
		"blockNumber": res.BlockNumber,
	})
}

// GetRelicHistory 查询文物全生命周期不可篡改历史
func (h *Handler) GetRelicHistory(c *gin.Context) {
	id := c.Param("id")
	raw, err := h.fabric.Evaluate(h.currentOrg(c), "GetRelicHistory", id)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var history interface{}
	_ = json.Unmarshal(raw, &history)
	okJSON(c, history)
}

// ReadAppraisalPrivate 读取鉴定机构隐私数据集合
func (h *Handler) ReadAppraisalPrivate(c *gin.Context) {
	id := c.Param("id")
	raw, err := h.fabric.Evaluate(h.currentOrg(c), "ReadAppraisalPrivateDetail", id)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var data interface{}
	_ = json.Unmarshal(raw, &data)
	okJSON(c, data)
}

// ReadTransferPrivate 读取博物馆保密交接协议
func (h *Handler) ReadTransferPrivate(c *gin.Context) {
	id := c.Param("id")
	raw, err := h.fabric.Evaluate(h.currentOrg(c), "ReadTransferPrivateAgreement", id)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var data interface{}
	_ = json.Unmarshal(raw, &data)
	okJSON(c, data)
}

// UploadFile 上传文物大文件到 IPFS 并返回 SHA-256 与 CID
func (h *Handler) UploadFile(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		failJSON(c, http.StatusBadRequest, "请通过表单字段 file 上传文件")
		return
	}
	if fileHeader.Size > 50<<20 {
		failJSON(c, http.StatusRequestEntityTooLarge, "文件不能超过 50MB")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		failJSON(c, http.StatusInternalServerError, "读取上传文件失败: "+err.Error())
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		failJSON(c, http.StatusInternalServerError, "读取文件内容失败: "+err.Error())
		return
	}
	result, err := h.ipfs.Upload(fileHeader.Filename, fileHeader.Header.Get("Content-Type"), data)
	if err != nil {
		failJSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	okJSON(c, result)
}

// GetIPFSFile 代理返回 IPFS 文件内容
func (h *Handler) GetIPFSFile(c *gin.Context) {
	cid := c.Param("cid")
	data, contentType, err := h.ipfs.Get(cid)
	if err != nil {
		failJSON(c, http.StatusNotFound, err.Error())
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Data(http.StatusOK, contentType, data)
}

// VerifyFile 上传文件并与链上文物哈希做防篡改校验
func (h *Handler) VerifyFile(c *gin.Context) {
	relicID := strings.TrimSpace(c.PostForm("relicId"))
	targetField := strings.TrimSpace(c.PostForm("field")) // image | model3d | any
	if targetField == "" {
		targetField = "any"
	}
	if relicID == "" {
		failJSON(c, http.StatusBadRequest, "缺少 relicId 参数")
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		failJSON(c, http.StatusBadRequest, "请上传待校验的文件（字段名 file）")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		failJSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		failJSON(c, http.StatusInternalServerError, err.Error())
		return
	}
	computedHash := ipfs.ComputeSHA256(data)

	raw, err := h.fabric.Evaluate(h.currentOrg(c), "QueryRelic", relicID)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	var relic map[string]interface{}
	_ = json.Unmarshal(raw, &relic)

	imageHash, _ := relic["imageHash"].(string)
	modelHash, _ := relic["model3dHash"].(string)

	matched := false
	matchedField := ""
	switch targetField {
	case "image":
		if imageHash != "" && strings.EqualFold(imageHash, computedHash) {
			matched = true
			matchedField = "imageHash"
		}
	case "model3d":
		if modelHash != "" && strings.EqualFold(modelHash, computedHash) {
			matched = true
			matchedField = "model3dHash"
		}
	default:
		if imageHash != "" && strings.EqualFold(imageHash, computedHash) {
			matched = true
			matchedField = "imageHash"
		} else if modelHash != "" && strings.EqualFold(modelHash, computedHash) {
			matched = true
			matchedField = "model3dHash"
		}
	}

	okJSON(c, gin.H{
		"relicId":       relicID,
		"fileName":      fileHeader.Filename,
		"computedHash":  computedHash,
		"onChainImage":  imageHash,
		"onChainModel":  modelHash,
		"verified":      matched,
		"matchedField":  matchedField,
	})
}

// GetBlockchainInfo 查询联盟链实时状态
func (h *Handler) GetBlockchainInfo(c *gin.Context) {
	info, err := h.fabric.GetChainInfo(h.currentOrg(c))
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	okJSON(c, info)
}

// GetRecentBlocks 查询最近区块列表
func (h *Handler) GetRecentBlocks(c *gin.Context) {
	limit := 10
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	blocks, err := h.fabric.GetRecentBlocks(h.currentOrg(c), limit)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	okJSON(c, blocks)
}

// GetBlockByNumber 查询指定区块号详情
func (h *Handler) GetBlockByNumber(c *gin.Context) {
	numStr := c.Param("number")
	num, err := strconv.ParseUint(numStr, 10, 64)
	if err != nil {
		failJSON(c, http.StatusBadRequest, "无效的区块编号")
		return
	}
	block, err := h.fabric.GetBlockByNumber(h.currentOrg(c), num)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	okJSON(c, block)
}

// GetTransactionByID 根据 TxID 查询链上交易
func (h *Handler) GetTransactionByID(c *gin.Context) {
	txID := c.Param("txId")
	tx, err := h.fabric.GetTransactionByID(h.currentOrg(c), txID)
	if err != nil {
		code, msg := extractFabricError(err)
		failJSON(c, code, msg)
		return
	}
	okJSON(c, tx)
}
