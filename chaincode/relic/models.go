package main

// 组织 MSP 常量
const (
	MuseumAMSP   = "MuseumAMSP"
	MuseumBMSP   = "MuseumBMSP"
	AppraisalMSP = "AppraisalMSP"
)

// 隐私数据集合名称（需与 collections_config.json 一致）
const (
	AppraisalPrivateCollection      = "appraisalPrivateCollection"
	MuseumTransferPrivateCollection = "museumTransferPrivateCollection"
)

// 文物状态常量
const (
	StatusRegistered    = "REGISTERED"     // 已登记，待鉴定
	StatusAuthenticated = "AUTHENTICATED"  // 鉴定为真品
	StatusSuspectedFake = "SUSPECTED_FAKE" // 鉴定存疑/疑似赝品
	StatusInTransit     = "IN_TRANSIT"     // 跨馆流转中（待接收方签收）
)

// 鉴定记录
type AppraisalRecord struct {
	AppraisalID     string `json:"appraisalId"`
	AppraiserOrgMSP string `json:"appraiserOrgMsp"`
	AppraiserOrg    string `json:"appraiserOrgName"`
	ExpertName      string `json:"expertName"`
	ExpertCertNo    string `json:"expertCertNo"`
	Result          string `json:"result"`      // AUTHENTIC | SUSPECTED_FAKE | NEEDS_FURTHER_TEST
	Grade           string `json:"grade"`       // 一级文物 | 二级文物 | 三级文物 | 一般文物 | 未定级
	EstimatedEra    string `json:"estimatedEra"`
	Conclusion      string `json:"conclusion"`
	ReportHash      string `json:"reportHash"`
	ReportCID       string `json:"reportCid"`
	Timestamp       string `json:"timestamp"`
	TxID            string `json:"txId"`
}

// 待签收的流转信息
type PendingTransfer struct {
	TransferID      string `json:"transferId"`
	FromOrgMSP      string `json:"fromOrgMsp"`
	FromOrgName     string `json:"fromOrgName"`
	ToOrgMSP        string `json:"toOrgMsp"`
	ToOrgName       string `json:"toOrgName"`
	Purpose         string `json:"purpose"` // 借展 | 永久调拨 | 修复协作 | 学术研究
	Remark          string `json:"remark"`
	InitiatedAt     string `json:"initiatedAt"`
	InitiatedTxID   string `json:"initiatedTxId"`
}

// 附件信息（链上仅存哈希与 IPFS CID）
type MediaAttachment struct {
	FileName string `json:"fileName"`
	FileType string `json:"fileType"` // IMAGE | MODEL_3D | REPORT_PDF | OTHER
	SHA256   string `json:"sha256"`
	IPFSCID  string `json:"ipfsCid"`
	Size     int64  `json:"size"`
}

// Relic 公开账本中的文物资产结构
type Relic struct {
	DocType          string            `json:"docType"`
	RelicID          string            `json:"relicId"`
	Name             string            `json:"name"`
	Era              string            `json:"era"`
	Category         string            `json:"category"`
	Material         string            `json:"material"`
	Dimensions       string            `json:"dimensions"`
	Description      string            `json:"description"`
	OriginMuseumMSP  string            `json:"originMuseumMsp"`
	OriginMuseumName string            `json:"originMuseumName"`
	CurrentOwnerMSP  string            `json:"currentOwnerMsp"`
	CurrentOwnerName string            `json:"currentOwnerName"`
	Status           string            `json:"status"`
	ImageHash        string            `json:"imageHash"`
	ImageCID         string            `json:"imageCid"`
	Model3DHash      string            `json:"model3dHash"`
	Model3DCID       string            `json:"model3dCid"`
	Attachments      []MediaAttachment `json:"attachments"`
	Appraisals       []AppraisalRecord `json:"appraisals"`
	PendingTransfer  *PendingTransfer  `json:"pendingTransfer,omitempty" metadata:",optional"`
	TransferCount    int               `json:"transferCount"`
	LastAction       string            `json:"lastAction"`
	LastActorMSP     string            `json:"lastActorMsp"`
	LastActorName    string            `json:"lastActorName"`
	LastActionRemark string            `json:"lastActionRemark"`
	CreatedAt        string            `json:"createdAt"`
	UpdatedAt        string            `json:"updatedAt"`
	LastTxID         string            `json:"lastTxId"`
}

// AppraisalPrivateDetail 存入 appraisalPrivateCollection（仅鉴定机构可见）
type AppraisalPrivateDetail struct {
	RelicID           string `json:"relicId"`
	InternalValuation string `json:"internalValuation"`
	LabTestMethod     string `json:"labTestMethod"`
	RawSpectrumHash   string `json:"rawSpectrumHash"`
	ConfidentialNotes string `json:"confidentialNotes"`
	RecordedByMSP     string `json:"recordedByMsp"`
	UpdatedAt         string `json:"updatedAt"`
	TxID              string `json:"txId"`
}

// TransferPrivateAgreement 存入 museumTransferPrivateCollection（仅博物馆 A/B 可见，鉴定机构不可见）
type TransferPrivateAgreement struct {
	RelicID           string `json:"relicId"`
	TransferID        string `json:"transferId"`
	InsuranceValue    string `json:"insuranceValue"`
	EscortCompany     string `json:"escortCompany"`
	AgreementHash     string `json:"agreementHash"`
	ConfidentialTerms string `json:"confidentialTerms"`
	RecordedByMSP     string `json:"recordedByMsp"`
	UpdatedAt         string `json:"updatedAt"`
	TxID              string `json:"txId"`
}

// RelicHistoryRecord 文物全生命周期历史快照
type RelicHistoryRecord struct {
	TxID      string `json:"txId"`
	Timestamp string `json:"timestamp"`
	IsDelete  bool   `json:"isDelete"`
	Record    *Relic `json:"record,omitempty" metadata:",optional"`
}

// PlatformStats 平台统计指标
type PlatformStats struct {
	TotalRelics      int            `json:"totalRelics"`
	ByStatus         map[string]int `json:"byStatus"`
	ByOwner          map[string]int `json:"byOwner"`
	ByCategory       map[string]int `json:"byCategory"`
	TotalAppraisals  int            `json:"totalAppraisals"`
	TotalTransfers   int            `json:"totalTransfers"`
}
