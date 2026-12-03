# 后端 REST API 文档

- Base URL: `http://localhost:8080/api/v1`
- 统一响应格式：
  ```json
  { "code": 0, "message": "success", "data": { ... } }
  ```
- **联盟组织身份切换**：在任意请求头中传入 `X-Org`（或查询参数 `?org=`），可选值：
  - `museumA`（默认）— 广东省博物馆（`MuseumAMSP`）
  - `museumB` — 上海博物馆（`MuseumBMSP`）
  - `appraisal` — 国家文物鉴定中心（`AppraisalMSP`）

---

## 1. 系统与身份

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/health` | 检查 Fabric 链高、通道名与 IPFS 节点状态 |
| `GET` | `/identities` | 返回 3 个可切换的联盟链组织身份、权限列表与 PDC 范围 |
| `GET` | `/stats` | 平台统计看板（文物总数、状态分布、所属机构分布、鉴定/流转总次数） |

---

## 2. 文物全生命周期

| 方法 | 路径 | 权限要求 (`X-Org`) | 说明 |
| :--- | :--- | :--- | :--- |
| `GET` | `/relics` | 任意组织 | 列表查询，支持 `?status=&ownerMsp=&category=&era=&keyword=`（走 CouchDB 富查询） |
| `POST` | `/relics` | `museumA` / `museumB` | 登记新文物上链 |
| `GET` | `/relics/:id` | 任意组织 | 查询单件文物详情 |
| `GET` | `/relics/:id/history` | 任意组织 | 查询文物全生命周期不可篡改变更历史（`GetHistoryForKey`） |
| `POST` | `/relics/:id/appraise` | `appraisal` | 鉴定机构提交鉴定结论并更新状态；支持附带 `privateDetail` 写入 `appraisalPrivateCollection` |
| `POST` | `/relics/:id/transfer/initiate` | 当前持有博物馆 | 发起跨馆流转（进入 `IN_TRANSIT`）；支持附带 `privateAgreement` 写入 `museumTransferPrivateCollection` |
| `POST` | `/relics/:id/transfer/accept` | 流转目标博物馆 | 签收文物，完成保管权/所有权变更 |
| `POST` | `/relics/:id/transfer/cancel` | 流转发起博物馆 | 撤销尚未签收的流转单 |
| `POST` | `/relics/:id/transfer/direct` | 当前持有博物馆 | 一步直接跨馆流转（快速演示用） |
| `POST` | `/relics/:id/media` | 当前持有博物馆 / 鉴定机构 | 追加高清图、3D 扫描模型或附件的 SHA-256 与 IPFS CID |

---

## 3. 隐私数据集合（PDC）

| 方法 | 路径 | 有权访问的组织 | 说明 |
| :--- | :--- | :--- | :--- |
| `GET` | `/relics/:id/private/appraisal` | 仅 `appraisal` | 读取实验室机密检测数据与内部估值（其他组织返回 `403`） |
| `GET` | `/relics/:id/private/transfer` | `museumA` / `museumB` | 读取博物馆间保密交接协议、保险额与押运信息（鉴定机构返回 `403`） |

---

## 4. 链下大文件存储（IPFS）与防篡改校验

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `POST` | `/files/upload` | `multipart/form-data`（字段 `file`），上传到 IPFS Kubo 并返回 `sha256`、`ipfsCid`、`previewUrl` |
| `GET` | `/files/ipfs/:cid` | 代理获取 IPFS 文件内容（前端可直接预览图片/下载模型与报告） |
| `POST` | `/files/verify` | `multipart/form-data`（字段 `relicId`、`file`、可选 `field=image\|model3d\|any`），比对文件 SHA-256 与链上哈希是否一致 |

---

## 5. 区块链与交易浏览器（QSCC）

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/blockchain/info` | 当前区块高度、最新区块哈希、前序哈希、背书策略与 3 组织信息 |
| `GET` | `/blockchain/blocks?limit=10` | 最近 N 个区块的区块头哈希与交易明细 |
| `GET` | `/blockchain/blocks/:number` | 指定区块号详情 |
| `GET` | `/blockchain/tx/:txId` | 按 TxID 溯源交易类型、通道、时间戳与 `VALID` 验证状态 |
