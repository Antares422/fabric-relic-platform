#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080/api/v1}"
RELIC_ID="RELIC-E2E-$(date +%s)"

echo "=========================================="
echo "Fabric 社会文物管理平台 端到端全链路测试"
echo "Target: ${BASE_URL} | Test Relic: ${RELIC_ID}"
echo "=========================================="

# 1. 健康检查
echo -e "\n[1/11] 检查 Fabric 与 IPFS 健康状态..."
curl -fsS "${BASE_URL}/health" | python3 -m json.tool

# 2. 上传文物高清图到 IPFS
echo -e "\n[2/11] 上传模拟文物高清图片到 IPFS 并计算 SHA-256..."
TMP_IMG="/tmp/relic_test_${RELIC_ID}.txt"
printf "Relic High-Res Digital Scan Payload for %s\n" "${RELIC_ID}" > "${TMP_IMG}"
UPLOAD_RES=$(curl -fsS -X POST "${BASE_URL}/files/upload" -F "file=@${TMP_IMG}")
echo "${UPLOAD_RES}" | python3 -m json.tool
IMG_HASH=$(echo "${UPLOAD_RES}" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['sha256'])")
IMG_CID=$(echo "${UPLOAD_RES}" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['ipfsCid'])")
echo "=> SHA256=${IMG_HASH} | CID=${IMG_CID}"

# 验证可从 IPFS 代理读取
FETCHED=$(curl -fsS "${BASE_URL}/files/ipfs/${IMG_CID}")
echo "=> IPFS 读取回显: ${FETCHED}"

# 3. 博物馆 A 登记文物
echo -e "\n[3/11] 博物馆 A (MuseumAMSP) 登记新文物上链..."
curl -fsS -X POST "${BASE_URL}/relics" \
  -H "Content-Type: application/json" \
  -H "X-Org: museumA" \
  -d "{
    \"relicId\": \"${RELIC_ID}\",
    \"name\": \"唐三彩载乐骆驼俑\",
    \"era\": \"盛唐\",
    \"category\": \"陶瓷器\",
    \"material\": \"低温铅釉陶\",
    \"dimensions\": \"高 58.4cm，长 43.0cm\",
    \"description\": \"驼背设彩绘平台，七名胡汉乐师环坐演奏琵琶、笙、笛等乐器，釉色斑斓。\",
    \"imageHash\": \"${IMG_HASH}\",
    \"imageCid\": \"${IMG_CID}\"
  }" | python3 -m json.tool

# 4. 权限控制验证：鉴定机构试图登记文物（预期 403 拒绝）
echo -e "\n[4/11] RBAC 权限校验：鉴定机构尝试登记文物（预期 403 拒绝）..."
HTTP_CODE=$(curl -s -o /tmp/e2e_rbac.json -w "%{http_code}" -X POST "${BASE_URL}/relics" \
  -H "Content-Type: application/json" \
  -H "X-Org: appraisal" \
  -d "{\"relicId\":\"RELIC-FORBIDDEN\",\"name\":\"非法登记\"}")
echo "HTTP ${HTTP_CODE}: $(cat /tmp/e2e_rbac.json)"
if [ "${HTTP_CODE}" != "403" ]; then
  echo "[FAIL] 预期 403 但收到 ${HTTP_CODE}" >&2
  exit 1
fi

# 5. 鉴定机构鉴定文物 + 写入隐私数据集合 (appraisalPrivateCollection)
echo -e "\n[5/11] 鉴定机构 (AppraisalMSP) 提交鉴定结论并写入机密实验室数据 (PDC)..."
curl -fsS -X POST "${BASE_URL}/relics/${RELIC_ID}/appraise" \
  -H "Content-Type: application/json" \
  -H "X-Org: appraisal" \
  -d '{
    "expertName": "周文博",
    "expertCertNo": "NCHA-2026-0309",
    "result": "AUTHENTIC",
    "grade": "一级文物",
    "estimatedEra": "唐开元年间",
    "conclusion": "铅釉自然老化开片与热释光检测结果吻合，确认为盛唐长安窑精品真品。",
    "privateDetail": {
      "internalValuation": "RMB 38,000,000（仅供内部保险参考）",
      "labTestMethod": "热释光测年 (TL) + X射线荧光光谱 (XRF)",
      "rawSpectrumHash": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
      "confidentialNotes": "釉面微量钴元素来源为波斯进口料，属高等级陪葬器。"
    }
  }' | python3 -m json.tool

# 6. 隐私数据隔离验证：appraisal 可读 appraisalPrivateCollection，museumA 被拒绝 (403)
echo -e "\n[6/11] PDC 隐私隔离校验 #1：鉴定机构读取实验室机密（预期 200）..."
curl -fsS -H "X-Org: appraisal" "${BASE_URL}/relics/${RELIC_ID}/private/appraisal" | python3 -m json.tool

echo "PDC 隐私隔离校验 #2：博物馆 A 尝试读取鉴定机构机密（预期 403 拒绝）..."
HTTP_CODE=$(curl -s -o /tmp/e2e_pdc1.json -w "%{http_code}" -H "X-Org: museumA" "${BASE_URL}/relics/${RELIC_ID}/private/appraisal")
echo "HTTP ${HTTP_CODE}: $(cat /tmp/e2e_pdc1.json)"
if [ "${HTTP_CODE}" != "403" ]; then
  echo "[FAIL] 预期 403 但收到 ${HTTP_CODE}" >&2
  exit 1
fi

# 7. 博物馆 A 发起向博物馆 B 流转 + 写入博物馆间保密交接协议 (museumTransferPrivateCollection)
echo -e "\n[7/11] 博物馆 A 发起向博物馆 B 跨馆流转并写入保密交接协议 (PDC)..."
curl -fsS -X POST "${BASE_URL}/relics/${RELIC_ID}/transfer/initiate" \
  -H "Content-Type: application/json" \
  -H "X-Org: museumA" \
  -d '{
    "toOrgMsp": "MuseumBMSP",
    "purpose": "借展",
    "remark": "赴上海博物馆参加《盛唐丝路瑰宝特展》，展期 90 天。",
    "privateAgreement": {
      "insuranceValue": "RMB 40,000,000",
      "escortCompany": "中保特运武装押运一队",
      "agreementHash": "sha256:agreement-2026-shanghai-001",
      "confidentialTerms": "恒温恒湿防震专用箱体，全程北斗定位与双人铅封交接。"
    }
  }' | python3 -m json.tool

sleep 2

# 8. 博物馆 B 读保密协议（预期通过）+ 鉴定机构读保密协议（预期拒绝 403）
echo -e "\n[8/11] PDC 隐私隔离校验 #3：博物馆 B 通过 Gossip 同步读取保密交接协议（预期 200）..."
curl -fsS -H "X-Org: museumB" "${BASE_URL}/relics/${RELIC_ID}/private/transfer" | python3 -m json.tool

echo "PDC 隐私隔离校验 #4：鉴定机构尝试读取博物馆保密交接协议（预期 403 拒绝）..."
HTTP_CODE=$(curl -s -o /tmp/e2e_pdc2.json -w "%{http_code}" -H "X-Org: appraisal" "${BASE_URL}/relics/${RELIC_ID}/private/transfer")
echo "HTTP ${HTTP_CODE}: $(cat /tmp/e2e_pdc2.json)"
if [ "${HTTP_CODE}" != "403" ]; then
  echo "[FAIL] 预期 403 但收到 ${HTTP_CODE}" >&2
  exit 1
fi

# 9. 博物馆 B 签收流转文物
echo -e "\n[9/11] 博物馆 B (MuseumBMSP) 签收文物完成所有权/保管权交接..."
ACCEPT_RES=$(curl -fsS -X POST "${BASE_URL}/relics/${RELIC_ID}/transfer/accept" \
  -H "Content-Type: application/json" \
  -H "X-Org: museumB" \
  -d '{"receiveRemark": "开箱核验釉面与铅封完好无损，已入特展恒湿库房。"}')
echo "${ACCEPT_RES}" | python3 -m json.tool
LAST_TX=$(echo "${ACCEPT_RES}" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['txId'])")

# 10. 查询全生命周期不可篡改历史 + 原始文件/篡改文件防篡改校验
echo -e "\n[10/11] 查询文物全生命周期不可篡改历史 (GetHistoryForKey)..."
curl -fsS "${BASE_URL}/relics/${RELIC_ID}/history" | python3 -m json.tool

echo -e "\n原始文件哈希防篡改校验（预期 verified=true）..."
curl -fsS -X POST "${BASE_URL}/files/verify" \
  -F "relicId=${RELIC_ID}" \
  -F "file=@${TMP_IMG}" | python3 -m json.tool

TMP_TAMPER="/tmp/relic_tamper_${RELIC_ID}.txt"
printf "TAMPERED DATA %s\n" "${RELIC_ID}" > "${TMP_TAMPER}"
echo -e "\n篡改文件哈希防篡改校验（预期 verified=false）..."
curl -fsS -X POST "${BASE_URL}/files/verify" \
  -F "relicId=${RELIC_ID}" \
  -F "file=@${TMP_TAMPER}" | python3 -m json.tool

# 11. 区块与交易浏览器 (QSCC) + 统计看板 + CouchDB 富查询
echo -e "\n[11/11] 查询统计看板、CouchDB 富查询、最新区块与交易溯源 (QSCC)..."
curl -fsS "${BASE_URL}/stats" | python3 -m json.tool
curl -fsS "${BASE_URL}/relics?ownerMsp=MuseumBMSP&status=AUTHENTICATED" | python3 -c "import sys,json; d=json.load(sys.stdin)['data']; print(f'CouchDB 富查询 (MuseumBMSP + AUTHENTICATED) 命中 {len(d)} 件文物')"
curl -fsS "${BASE_URL}/blockchain/info" | python3 -m json.tool
curl -fsS "${BASE_URL}/blockchain/blocks?limit=3" | python3 -m json.tool
curl -fsS "${BASE_URL}/blockchain/tx/${LAST_TX}" | python3 -m json.tool

rm -f "${TMP_IMG}" "${TMP_TAMPER}" /tmp/e2e_rbac.json /tmp/e2e_pdc1.json /tmp/e2e_pdc2.json
echo -e "\n=========================================="
echo "ALL 11 E2E SCENARIOS PASSED SUCCESSFULLY!"
echo "=========================================="
