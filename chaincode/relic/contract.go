package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// RelicContract 文物溯源与存证智能合约
type RelicContract struct {
	contractapi.Contract
}

func orgDisplayName(mspID string) string {
	switch mspID {
	case MuseumAMSP:
		return "广东省博物馆（MuseumA）"
	case MuseumBMSP:
		return "上海博物馆（MuseumB）"
	case AppraisalMSP:
		return "国家文物鉴定中心（Appraisal）"
	default:
		return mspID
	}
}

func isMuseumOrg(mspID string) bool {
	return mspID == MuseumAMSP || mspID == MuseumBMSP
}

func getTxTimestamp(ctx contractapi.TransactionContextInterface) string {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil || ts == nil {
		return time.Now().UTC().Format(time.RFC3339)
	}
	return time.Unix(ts.Seconds, int64(ts.Nanos)).UTC().Format(time.RFC3339)
}

func (c *RelicContract) getRelic(ctx contractapi.TransactionContextInterface, relicID string) (*Relic, error) {
	if strings.TrimSpace(relicID) == "" {
		return nil, fmt.Errorf("文物编号 relicId 不能为空")
	}
	data, err := ctx.GetStub().GetState(relicID)
	if err != nil {
		return nil, fmt.Errorf("读取世界状态失败: %w", err)
	}
	if data == nil {
		return nil, fmt.Errorf("文物 %s 不存在", relicID)
	}
	var relic Relic
	if err := json.Unmarshal(data, &relic); err != nil {
		return nil, fmt.Errorf("反序列化文物数据失败: %w", err)
	}
	return &relic, nil
}

func (c *RelicContract) putRelic(ctx contractapi.TransactionContextInterface, relic *Relic) error {
	data, err := json.Marshal(relic)
	if err != nil {
		return fmt.Errorf("序列化文物数据失败: %w", err)
	}
	return ctx.GetStub().PutState(relic.RelicID, data)
}

// InitLedger 初始化演示数据（幂等）
func (c *RelicContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()

	samples := []Relic{
		{
			DocType:          "relic",
			RelicID:          "RELIC-2026-001",
			Name:             "青花缠枝莲纹梅瓶",
			Era:              "明永乐",
			Category:         "陶瓷器",
			Material:         "瓷质（苏麻离青料）",
			Dimensions:       "高 38.2cm，口径 6.1cm，足径 12.8cm",
			Description:      "小口短颈丰肩敛腹，通体绘青花缠枝莲纹，青料发色浓艳带铁锈斑，胎质洁白细腻。",
			OriginMuseumMSP:  MuseumAMSP,
			OriginMuseumName: orgDisplayName(MuseumAMSP),
			CurrentOwnerMSP:  MuseumAMSP,
			CurrentOwnerName: orgDisplayName(MuseumAMSP),
			Status:           StatusAuthenticated,
			ImageHash:        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			ImageCID:         "",
			Attachments:      []MediaAttachment{},
			Appraisals: []AppraisalRecord{
				{
					AppraisalID:     "APR-2026-001",
					AppraiserOrgMSP: AppraisalMSP,
					AppraiserOrg:    orgDisplayName(AppraisalMSP),
					ExpertName:      "张明远",
					ExpertCertNo:    "NCHA-2026-0081",
					Result:          "AUTHENTIC",
					Grade:           "一级文物",
					EstimatedEra:    "明永乐（1403-1424）",
					Conclusion:      "经热释光测年及釉面显微特征比对，确认为明代永乐时期景德镇御窑厂官窑真品。",
					Timestamp:       now,
					TxID:            txID,
				},
			},
			TransferCount:    0,
			LastAction:       "INIT_LEDGER",
			LastActorMSP:     MuseumAMSP,
			LastActorName:    orgDisplayName(MuseumAMSP),
			LastActionRemark: "系统初始化示例馆藏文物",
			CreatedAt:        now,
			UpdatedAt:        now,
			LastTxID:         txID,
		},
		{
			DocType:          "relic",
			RelicID:          "RELIC-2026-002",
			Name:             "西周兽面纹青铜鼎",
			Era:              "西周早期",
			Category:         "青铜器",
			Material:         "青铜（铜锡铅合金）",
			Dimensions:       "通高 26.5cm，口径 21.4cm，重 4.35kg",
			Description:      "立耳深腹圜底三柱足，腹部饰高浮雕兽面纹并填云雷纹地，内壁铸铭文十二字。",
			OriginMuseumMSP:  MuseumBMSP,
			OriginMuseumName: orgDisplayName(MuseumBMSP),
			CurrentOwnerMSP:  MuseumBMSP,
			CurrentOwnerName: orgDisplayName(MuseumBMSP),
			Status:           StatusRegistered,
			ImageHash:        "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92",
			ImageCID:         "",
			Attachments:      []MediaAttachment{},
			Appraisals:       []AppraisalRecord{},
			TransferCount:    0,
			LastAction:       "INIT_LEDGER",
			LastActorMSP:     MuseumBMSP,
			LastActorName:    orgDisplayName(MuseumBMSP),
			LastActionRemark: "系统初始化待鉴定青铜器文物",
			CreatedAt:        now,
			UpdatedAt:        now,
			LastTxID:         txID,
		},
		{
			DocType:          "relic",
			RelicID:          "RELIC-2026-003",
			Name:             "南宋龙泉窑粉青釉凤耳瓶",
			Era:              "南宋",
			Category:         "陶瓷器",
			Material:         "青瓷",
			Dimensions:       "高 25.8cm，口径 9.2cm，底径 8.6cm",
			Description:      "盘口长颈折肩筒腹，颈两侧贴塑凤形双耳，通体施粉青厚釉，釉色滋润如玉。",
			OriginMuseumMSP:  MuseumAMSP,
			OriginMuseumName: orgDisplayName(MuseumAMSP),
			CurrentOwnerMSP:  MuseumBMSP,
			CurrentOwnerName: orgDisplayName(MuseumBMSP),
			Status:           StatusAuthenticated,
			ImageHash:        "4b227777d4dd1fc61c6f884f48641d02b4d121d3fd328cb08b5531fcacdabf8a",
			ImageCID:         "",
			Attachments:      []MediaAttachment{},
			Appraisals: []AppraisalRecord{
				{
					AppraisalID:     "APR-2026-002",
					AppraiserOrgMSP: AppraisalMSP,
					AppraiserOrg:    orgDisplayName(AppraisalMSP),
					ExpertName:      "林致远",
					ExpertCertNo:    "NCHA-2026-0112",
					Result:          "AUTHENTIC",
					Grade:           "一级文物",
					EstimatedEra:    "南宋中晚期",
					Conclusion:      "釉质、胎骨及器型完全符合南宋龙泉窑大窑精品特征，保存完好。",
					Timestamp:       now,
					TxID:            txID,
				},
			},
			TransferCount:    1,
			LastAction:       "ACCEPT_TRANSFER",
			LastActorMSP:     MuseumBMSP,
			LastActorName:    orgDisplayName(MuseumBMSP),
			LastActionRemark: "由广东省博物馆借展流转至上海博物馆并完成签收",
			CreatedAt:        now,
			UpdatedAt:        now,
			LastTxID:         txID,
		},
	}

	for i := range samples {
		existing, err := ctx.GetStub().GetState(samples[i].RelicID)
		if err != nil {
			return err
		}
		if existing != nil {
			continue
		}
		if err := c.putRelic(ctx, &samples[i]); err != nil {
			return err
		}
	}
	return nil
}

// RegisterRelic 博物馆登记新文物（仅 MuseumAMSP / MuseumBMSP 可调用）
func (c *RelicContract) RegisterRelic(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	name string,
	era string,
	category string,
	material string,
	dimensions string,
	description string,
	imageHash string,
	imageCID string,
	model3DHash string,
	model3DCID string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if !isMuseumOrg(mspID) {
		return nil, fmt.Errorf("权限不足: 仅博物馆组织可登记文物，当前身份为 %s", mspID)
	}
	if strings.TrimSpace(relicID) == "" || strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("文物编号 relicId 和名称 name 不能为空")
	}

	existing, err := ctx.GetStub().GetState(relicID)
	if err != nil {
		return nil, fmt.Errorf("检查文物是否存在失败: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("文物编号 %s 已存在，禁止重复登记", relicID)
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	orgName := orgDisplayName(mspID)

	relic := &Relic{
		DocType:          "relic",
		RelicID:          relicID,
		Name:             name,
		Era:              era,
		Category:         category,
		Material:         material,
		Dimensions:       dimensions,
		Description:      description,
		OriginMuseumMSP:  mspID,
		OriginMuseumName: orgName,
		CurrentOwnerMSP:  mspID,
		CurrentOwnerName: orgName,
		Status:           StatusRegistered,
		ImageHash:        imageHash,
		ImageCID:         imageCID,
		Model3DHash:      model3DHash,
		Model3DCID:       model3DCID,
		Attachments:      []MediaAttachment{},
		Appraisals:       []AppraisalRecord{},
		TransferCount:    0,
		LastAction:       "REGISTER",
		LastActorMSP:     mspID,
		LastActorName:    orgName,
		LastActionRemark: fmt.Sprintf("%s 首次登记文物上链", orgName),
		CreatedAt:        now,
		UpdatedAt:        now,
		LastTxID:         txID,
	}

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]string{
		"event":    "RelicRegistered",
		"relicId":  relicID,
		"ownerMsp": mspID,
		"txId":     txID,
	})
	_ = ctx.GetStub().SetEvent("RelicRegistered", eventPayload)

	return relic, nil
}

// AppraiseRelic 鉴定机构对文物进行鉴定并更新状态（仅 AppraisalMSP 可调用）
func (c *RelicContract) AppraiseRelic(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	expertName string,
	expertCertNo string,
	result string,
	grade string,
	estimatedEra string,
	conclusion string,
	reportHash string,
	reportCID string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if mspID != AppraisalMSP {
		return nil, fmt.Errorf("权限不足: 仅鉴定机构（%s）可提交鉴定结论，当前身份为 %s", AppraisalMSP, mspID)
	}

	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.Status == StatusInTransit {
		return nil, fmt.Errorf("文物 %s 当前处于流转中（IN_TRANSIT），请等待签收后再鉴定", relicID)
	}

	normalizedResult := strings.ToUpper(strings.TrimSpace(result))
	switch normalizedResult {
	case "AUTHENTIC":
		relic.Status = StatusAuthenticated
	case "SUSPECTED_FAKE":
		relic.Status = StatusSuspectedFake
	case "NEEDS_FURTHER_TEST":
		relic.Status = StatusRegistered
	default:
		return nil, fmt.Errorf("无效的鉴定结论 %q，允许值: AUTHENTIC | SUSPECTED_FAKE | NEEDS_FURTHER_TEST", result)
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	orgName := orgDisplayName(mspID)

	record := AppraisalRecord{
		AppraisalID:     fmt.Sprintf("APR-%s-%d", relicID, len(relic.Appraisals)+1),
		AppraiserOrgMSP: mspID,
		AppraiserOrg:    orgName,
		ExpertName:      expertName,
		ExpertCertNo:    expertCertNo,
		Result:          normalizedResult,
		Grade:           grade,
		EstimatedEra:    estimatedEra,
		Conclusion:      conclusion,
		ReportHash:      reportHash,
		ReportCID:       reportCID,
		Timestamp:       now,
		TxID:            txID,
	}

	relic.Appraisals = append(relic.Appraisals, record)
	if strings.TrimSpace(estimatedEra) != "" && strings.TrimSpace(relic.Era) == "" {
		relic.Era = estimatedEra
	}
	relic.LastAction = "APPRAISE"
	relic.LastActorMSP = mspID
	relic.LastActorName = orgName
	relic.LastActionRemark = fmt.Sprintf("专家 %s 完成鉴定，结论：%s（%s）", expertName, normalizedResult, grade)
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]string{
		"event":   "RelicAppraised",
		"relicId": relicID,
		"result":  normalizedResult,
		"grade":   grade,
		"txId":    txID,
	})
	_ = ctx.GetStub().SetEvent("RelicAppraised", eventPayload)

	return relic, nil
}

// InitiateTransfer 当前持有博物馆发起跨馆流转（两步流转第一步）
func (c *RelicContract) InitiateTransfer(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	toOrgMSP string,
	purpose string,
	remark string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if !isMuseumOrg(mspID) {
		return nil, fmt.Errorf("权限不足: 仅博物馆组织可发起流转，当前身份为 %s", mspID)
	}
	if !isMuseumOrg(toOrgMSP) {
		return nil, fmt.Errorf("目标组织 %s 不是合法的博物馆组织（允许 %s / %s）", toOrgMSP, MuseumAMSP, MuseumBMSP)
	}

	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.CurrentOwnerMSP != mspID {
		return nil, fmt.Errorf("权限不足: 文物 %s 当前归属于 %s，无法由 %s 发起流转", relicID, relic.CurrentOwnerMSP, mspID)
	}
	if relic.Status == StatusInTransit {
		return nil, fmt.Errorf("文物 %s 已处于流转中，请勿重复发起", relicID)
	}
	if toOrgMSP == relic.CurrentOwnerMSP {
		return nil, fmt.Errorf("目标博物馆不能与当前持有博物馆相同")
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	fromName := orgDisplayName(mspID)
	toName := orgDisplayName(toOrgMSP)

	relic.Status = StatusInTransit
	relic.PendingTransfer = &PendingTransfer{
		TransferID:    fmt.Sprintf("TRF-%s-%d", relicID, relic.TransferCount+1),
		FromOrgMSP:    mspID,
		FromOrgName:   fromName,
		ToOrgMSP:      toOrgMSP,
		ToOrgName:     toName,
		Purpose:       purpose,
		Remark:        remark,
		InitiatedAt:   now,
		InitiatedTxID: txID,
	}
	relic.LastAction = "INITIATE_TRANSFER"
	relic.LastActorMSP = mspID
	relic.LastActorName = fromName
	relic.LastActionRemark = fmt.Sprintf("发起流转至 %s（用途：%s）", toName, purpose)
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]string{
		"event":   "TransferInitiated",
		"relicId": relicID,
		"fromMsp": mspID,
		"toMsp":   toOrgMSP,
		"txId":    txID,
	})
	_ = ctx.GetStub().SetEvent("TransferInitiated", eventPayload)

	return relic, nil
}

// AcceptTransfer 目标博物馆签收流转文物（两步流转第二步）
func (c *RelicContract) AcceptTransfer(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	receiveRemark string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.Status != StatusInTransit || relic.PendingTransfer == nil {
		return nil, fmt.Errorf("文物 %s 当前没有待签收的流转单", relicID)
	}
	if relic.PendingTransfer.ToOrgMSP != mspID {
		return nil, fmt.Errorf("权限不足: 该流转单指定接收方为 %s，当前身份为 %s", relic.PendingTransfer.ToOrgMSP, mspID)
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	fromName := relic.PendingTransfer.FromOrgName
	toName := orgDisplayName(mspID)

	relic.CurrentOwnerMSP = mspID
	relic.CurrentOwnerName = toName
	relic.TransferCount++
	relic.PendingTransfer = nil
	relic.Status = restorePostTransferStatus(relic)
	relic.LastAction = "ACCEPT_TRANSFER"
	relic.LastActorMSP = mspID
	relic.LastActorName = toName
	if strings.TrimSpace(receiveRemark) != "" {
		relic.LastActionRemark = fmt.Sprintf("%s 签收来自 %s 的文物：%s", toName, fromName, receiveRemark)
	} else {
		relic.LastActionRemark = fmt.Sprintf("%s 完成点交并签收来自 %s 的文物", toName, fromName)
	}
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]string{
		"event":      "TransferAccepted",
		"relicId":    relicID,
		"newOwner":   mspID,
		"txId":       txID,
	})
	_ = ctx.GetStub().SetEvent("TransferAccepted", eventPayload)

	return relic, nil
}

// CancelTransfer 发起方取消尚未签收的流转
func (c *RelicContract) CancelTransfer(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	reason string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.Status != StatusInTransit || relic.PendingTransfer == nil {
		return nil, fmt.Errorf("文物 %s 当前未处于流转中", relicID)
	}
	if relic.PendingTransfer.FromOrgMSP != mspID {
		return nil, fmt.Errorf("权限不足: 仅发起方 %s 可撤销流转", relic.PendingTransfer.FromOrgMSP)
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	orgName := orgDisplayName(mspID)

	relic.PendingTransfer = nil
	relic.Status = restorePostTransferStatus(relic)
	relic.LastAction = "CANCEL_TRANSFER"
	relic.LastActorMSP = mspID
	relic.LastActorName = orgName
	relic.LastActionRemark = fmt.Sprintf("撤销流转：%s", reason)
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}
	return relic, nil
}

// TransferRelic 一步直接流转（便于快速演示）
func (c *RelicContract) TransferRelic(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	toOrgMSP string,
	purpose string,
	remark string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if !isMuseumOrg(mspID) || !isMuseumOrg(toOrgMSP) {
		return nil, fmt.Errorf("流转双方必须均为合法博物馆组织")
	}
	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.CurrentOwnerMSP != mspID {
		return nil, fmt.Errorf("权限不足: 文物 %s 当前归属于 %s", relicID, relic.CurrentOwnerMSP)
	}
	if relic.Status == StatusInTransit {
		return nil, fmt.Errorf("文物 %s 当前处于流转中，请先完成签收或撤销流转", relicID)
	}
	if toOrgMSP == mspID {
		return nil, fmt.Errorf("目标博物馆不能与当前持有博物馆相同")
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	fromName := orgDisplayName(mspID)
	toName := orgDisplayName(toOrgMSP)

	relic.CurrentOwnerMSP = toOrgMSP
	relic.CurrentOwnerName = toName
	relic.PendingTransfer = nil
	relic.TransferCount++
	relic.Status = restorePostTransferStatus(relic)
	relic.LastAction = "DIRECT_TRANSFER"
	relic.LastActorMSP = mspID
	relic.LastActorName = fromName
	relic.LastActionRemark = fmt.Sprintf("%s 直接流转至 %s（用途：%s；备注：%s）", fromName, toName, purpose, remark)
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}
	return relic, nil
}

// UpdateRelicMedia 更新或追加文物链下大文件存证（高清图 / 3D 扫描模型 / 附件）
func (c *RelicContract) UpdateRelicMedia(
	ctx contractapi.TransactionContextInterface,
	relicID string,
	imageHash string,
	imageCID string,
	model3DHash string,
	model3DCID string,
	attachmentJSON string,
) (*Relic, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	relic, err := c.getRelic(ctx, relicID)
	if err != nil {
		return nil, err
	}
	if relic.CurrentOwnerMSP != mspID && mspID != AppraisalMSP {
		return nil, fmt.Errorf("权限不足: 仅当前保管博物馆或鉴定机构可追加数字存证")
	}

	if strings.TrimSpace(imageHash) != "" {
		relic.ImageHash = imageHash
	}
	if strings.TrimSpace(imageCID) != "" {
		relic.ImageCID = imageCID
	}
	if strings.TrimSpace(model3DHash) != "" {
		relic.Model3DHash = model3DHash
	}
	if strings.TrimSpace(model3DCID) != "" {
		relic.Model3DCID = model3DCID
	}
	if strings.TrimSpace(attachmentJSON) != "" {
		var att MediaAttachment
		if err := json.Unmarshal([]byte(attachmentJSON), &att); err != nil {
			return nil, fmt.Errorf("附件 JSON 解析失败: %w", err)
		}
		relic.Attachments = append(relic.Attachments, att)
	}

	now := getTxTimestamp(ctx)
	txID := ctx.GetStub().GetTxID()
	relic.LastAction = "UPDATE_MEDIA"
	relic.LastActorMSP = mspID
	relic.LastActorName = orgDisplayName(mspID)
	relic.LastActionRemark = "更新链下大文件（高清图/3D模型/附件）IPFS CID 与 SHA-256 存证"
	relic.UpdatedAt = now
	relic.LastTxID = txID

	if err := c.putRelic(ctx, relic); err != nil {
		return nil, err
	}
	return relic, nil
}

// SaveAppraisalPrivateDetail 通过 Transient Map 写入鉴定机构隐私数据集合（仅 AppraisalMSP 可读写）
func (c *RelicContract) SaveAppraisalPrivateDetail(ctx contractapi.TransactionContextInterface) (*AppraisalPrivateDetail, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if mspID != AppraisalMSP {
		return nil, fmt.Errorf("权限不足: 仅鉴定机构可写入隐私鉴定细节")
	}

	transientMap, err := ctx.GetStub().GetTransient()
	if err != nil {
		return nil, fmt.Errorf("读取 Transient Map 失败: %w", err)
	}
	raw, ok := transientMap["appraisal_private"]
	if !ok || len(raw) == 0 {
		return nil, fmt.Errorf("缺少 Transient 字段 appraisal_private")
	}

	var detail AppraisalPrivateDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return nil, fmt.Errorf("解析隐私鉴定数据失败: %w", err)
	}
	if strings.TrimSpace(detail.RelicID) == "" {
		return nil, fmt.Errorf("隐私鉴定数据缺少 relicId")
	}

	detail.RecordedByMSP = mspID
	detail.UpdatedAt = getTxTimestamp(ctx)
	detail.TxID = ctx.GetStub().GetTxID()

	bytesToStore, err := json.Marshal(&detail)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutPrivateData(AppraisalPrivateCollection, detail.RelicID, bytesToStore); err != nil {
		return nil, fmt.Errorf("写入隐私数据集合失败: %w", err)
	}
	return &detail, nil
}

// ReadAppraisalPrivateDetail 读取鉴定机构隐私数据（非 AppraisalMSP 节点访问将被 Fabric 拒绝）
func (c *RelicContract) ReadAppraisalPrivateDetail(ctx contractapi.TransactionContextInterface, relicID string) (*AppraisalPrivateDetail, error) {
	data, err := ctx.GetStub().GetPrivateData(AppraisalPrivateCollection, relicID)
	if err != nil {
		return nil, fmt.Errorf("读取鉴定隐私数据失败（无权访问或节点未授权）: %w", err)
	}
	if data == nil {
		return nil, fmt.Errorf("文物 %s 暂无隐私鉴定详情", relicID)
	}
	var detail AppraisalPrivateDetail
	if err := json.Unmarshal(data, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

// SaveTransferPrivateAgreement 通过 Transient Map 写入博物馆间保密交接协议（仅 MuseumA / MuseumB 可读写）
func (c *RelicContract) SaveTransferPrivateAgreement(ctx contractapi.TransactionContextInterface) (*TransferPrivateAgreement, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("获取调用者 MSP 身份失败: %w", err)
	}
	if !isMuseumOrg(mspID) {
		return nil, fmt.Errorf("权限不足: 仅博物馆组织可写入保密流转协议")
	}

	transientMap, err := ctx.GetStub().GetTransient()
	if err != nil {
		return nil, fmt.Errorf("读取 Transient Map 失败: %w", err)
	}
	raw, ok := transientMap["transfer_private"]
	if !ok || len(raw) == 0 {
		return nil, fmt.Errorf("缺少 Transient 字段 transfer_private")
	}

	var agreement TransferPrivateAgreement
	if err := json.Unmarshal(raw, &agreement); err != nil {
		return nil, fmt.Errorf("解析保密流转协议失败: %w", err)
	}
	if strings.TrimSpace(agreement.RelicID) == "" {
		return nil, fmt.Errorf("保密流转协议缺少 relicId")
	}

	agreement.RecordedByMSP = mspID
	agreement.UpdatedAt = getTxTimestamp(ctx)
	agreement.TxID = ctx.GetStub().GetTxID()

	bytesToStore, err := json.Marshal(&agreement)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutPrivateData(MuseumTransferPrivateCollection, agreement.RelicID, bytesToStore); err != nil {
		return nil, fmt.Errorf("写入博物馆隐私集合失败: %w", err)
	}
	return &agreement, nil
}

// ReadTransferPrivateAgreement 读取博物馆保密流转协议（AppraisalMSP 访问将被 Fabric 拒绝）
func (c *RelicContract) ReadTransferPrivateAgreement(ctx contractapi.TransactionContextInterface, relicID string) (*TransferPrivateAgreement, error) {
	data, err := ctx.GetStub().GetPrivateData(MuseumTransferPrivateCollection, relicID)
	if err != nil {
		return nil, fmt.Errorf("读取博物馆保密协议失败（当前组织无权查看）: %w", err)
	}
	if data == nil {
		return nil, fmt.Errorf("文物 %s 暂无保密流转协议", relicID)
	}
	var agreement TransferPrivateAgreement
	if err := json.Unmarshal(data, &agreement); err != nil {
		return nil, err
	}
	return &agreement, nil
}

// QueryRelic 查询单件文物详情
func (c *RelicContract) QueryRelic(ctx contractapi.TransactionContextInterface, relicID string) (*Relic, error) {
	return c.getRelic(ctx, relicID)
}

// QueryAllRelics 查询账本中全部文物
func (c *RelicContract) QueryAllRelics(ctx contractapi.TransactionContextInterface) ([]*Relic, error) {
	iter, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, fmt.Errorf("范围查询失败: %w", err)
	}
	defer iter.Close()

	relics := make([]*Relic, 0)
	for iter.HasNext() {
		kv, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var relic Relic
		if err := json.Unmarshal(kv.Value, &relic); err != nil {
			continue
		}
		if relic.DocType == "relic" {
			relics = append(relics, &relic)
		}
	}
	return relics, nil
}

// QueryRelicsByFilter 使用 CouchDB 富查询按条件筛选文物
func (c *RelicContract) QueryRelicsByFilter(
	ctx contractapi.TransactionContextInterface,
	status string,
	ownerMSP string,
	category string,
	era string,
) ([]*Relic, error) {
	selector := map[string]interface{}{
		"docType": "relic",
	}
	if strings.TrimSpace(status) != "" {
		selector["status"] = status
	}
	if strings.TrimSpace(ownerMSP) != "" {
		selector["currentOwnerMsp"] = ownerMSP
	}
	if strings.TrimSpace(category) != "" {
		selector["category"] = category
	}
	if strings.TrimSpace(era) != "" {
		selector["era"] = era
	}

	queryBytes, err := json.Marshal(map[string]interface{}{"selector": selector})
	if err != nil {
		return nil, err
	}

	iter, err := ctx.GetStub().GetQueryResult(string(queryBytes))
	if err != nil {
		return nil, fmt.Errorf("CouchDB 富查询失败: %w", err)
	}
	defer iter.Close()

	relics := make([]*Relic, 0)
	for iter.HasNext() {
		kv, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var relic Relic
		if err := json.Unmarshal(kv.Value, &relic); err != nil {
			continue
		}
		relics = append(relics, &relic)
	}
	return relics, nil
}

// GetRelicHistory 获取文物不可篡改的全生命周期变更历史
func (c *RelicContract) GetRelicHistory(ctx contractapi.TransactionContextInterface, relicID string) ([]*RelicHistoryRecord, error) {
	if strings.TrimSpace(relicID) == "" {
		return nil, fmt.Errorf("文物编号 relicId 不能为空")
	}
	iter, err := ctx.GetStub().GetHistoryForKey(relicID)
	if err != nil {
		return nil, fmt.Errorf("获取历史记录失败: %w", err)
	}
	defer iter.Close()

	history := make([]*RelicHistoryRecord, 0)
	for iter.HasNext() {
		mod, err := iter.Next()
		if err != nil {
			return nil, err
		}
		entry := &RelicHistoryRecord{
			TxID:     mod.TxId,
			IsDelete: mod.IsDelete,
		}
		if mod.Timestamp != nil {
			entry.Timestamp = time.Unix(mod.Timestamp.Seconds, int64(mod.Timestamp.Nanos)).UTC().Format(time.RFC3339)
		}
		if !mod.IsDelete && len(mod.Value) > 0 {
			var r Relic
			if err := json.Unmarshal(mod.Value, &r); err == nil {
				entry.Record = &r
			}
		}
		history = append(history, entry)
	}
	return history, nil
}

// GetStats 统计文物总览数据
func (c *RelicContract) GetStats(ctx contractapi.TransactionContextInterface) (*PlatformStats, error) {
	relics, err := c.QueryAllRelics(ctx)
	if err != nil {
		return nil, err
	}
	stats := &PlatformStats{
		TotalRelics: len(relics),
		ByStatus:    map[string]int{},
		ByOwner:     map[string]int{},
		ByCategory:  map[string]int{},
	}
	for _, r := range relics {
		stats.ByStatus[r.Status]++
		stats.ByOwner[r.CurrentOwnerMSP]++
		if r.Category != "" {
			stats.ByCategory[r.Category]++
		}
		stats.TotalAppraisals += len(r.Appraisals)
		stats.TotalTransfers += r.TransferCount
	}
	return stats, nil
}

func restorePostTransferStatus(relic *Relic) string {
	if len(relic.Appraisals) == 0 {
		return StatusRegistered
	}
	latest := relic.Appraisals[len(relic.Appraisals)-1]
	switch latest.Result {
	case "AUTHENTIC":
		return StatusAuthenticated
	case "SUSPECTED_FAKE":
		return StatusSuspectedFake
	default:
		return StatusRegistered
	}
}
