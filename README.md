# Fabric 社会文物管理平台（联盟链文物溯源与存证系统）

基于 **Hyperledger Fabric 2.5（CCAAS）+ Go 智能合约 + CouchDB + IPFS Kubo + Go Gateway 后端 + React（IBM Carbon）前端** 构建的联盟链文物全生命周期溯源与存证平台。

## 项目特性

- **多组织联盟链架构**：内置 3 个联盟成员组织（`MuseumAMSP` 广东省博物馆、`MuseumBMSP` 上海博物馆、`AppraisalMSP` 国家文物鉴定中心）与 Raft 排序节点（`OrdererMSP`），每组织独立挂载 CouchDB 支持富查询。
- **多方背书与双隐私数据集合（PDC）**：
  - 链码级多方共识背书策略：`OutOf(2, 'MuseumAMSP.peer', 'MuseumBMSP.peer', 'AppraisalMSP.peer')`
  - `appraisalPrivateCollection`：仅 `AppraisalMSP` 可读写（实验室内部估值、光谱检测数据与机密备注）
  - `museumTransferPrivateCollection`：仅 `MuseumAMSP` / `MuseumBMSP` 可读写（跨馆交接保额、押运单位与保密条款），鉴定机构访问自动拦截（HTTP 403）
- **Fabric 2.5 现代 CCAAS 外部链码服务**：链码运行于独立容器 `chaincode.relic.com:9999`，解耦 Peer 与宿主机 Docker Engine 版本（兼容 Docker 29+），支持秒级热更新。
- **全生命周期防篡改溯源**：涵盖博物馆登记、鉴定机构真伪鉴定与定级、跨馆两步点交（发起/签收/撤销）及一步直转，基于 `GetHistoryForKey` 完整追溯历史快照与交易哈希。
- **链上链下结合（IPFS + SHA-256）**：文物高清图像与三维扫描模型存入本地 `IPFS Kubo` 节点，链上仅存 CID 与 SHA-256 摘要，提供在线文件防篡改逐字节比对。
- **IBM Carbon 工业级前端与实时区块浏览器**：支持顶部一键切换 3 个联盟组织真实 X.509 身份，基于系统链码 `qscc` 实时查看通道块高、区块头哈希与交易验证状态。

## 目录结构

```text
relic-platform/
├── docs/                   # 课程题目说明文档（选题 PDF 与任务整理）
├── network/                # 3 组织 Fabric + CouchDB + IPFS 网络配置与编排
│   ├── crypto-config.yaml  # Orderer + MuseumA + MuseumB + Appraisal 证书拓扑
│   ├── configtx.yaml       # Raft 共识 + relicchannel 通道配置
│   ├── collections_config.json # 双 PDC 隐私数据集合配置
│   ├── docker-compose.yaml # 8 容器编排（1 Orderer + 3 Peer + 3 CouchDB + 1 IPFS）
│   └── network.sh          # 一键启停与 CCAAS 链码部署脚本
├── chaincode/relic/        # Go 2.x 文物管理智能合约（支持 CCAAS）
├── backend/                # Go + Gin + Fabric Gateway SDK 后端服务
├── frontend/               # React 19 + TypeScript + Vite 前端（IBM Carbon 风格）
├── config/                 # Fabric Peer/Orderer 默认配置模板
├── scripts/
│   ├── install_fabric.sh   # 一键下载 Fabric 2.5.10 二进制与 Docker 镜像
│   └── e2e_test.sh         # 11 项全链路端到端自动化测试脚本
├── API.md                  # 完整 REST API 接口文档
└── Makefile                # 常用开发运维快捷命令
```

## 快速开始

### 前置条件
- Docker（运行中）
- Go 1.22+
- Node.js 20+

### 一键复现运行

```bash
# 1. 下载 Fabric 2.5.10 二进制工具与所需 Docker 镜像
chmod +x scripts/install_fabric.sh
./scripts/install_fabric.sh

# 2. 一键启动 3 组织联盟链 + CouchDB + IPFS 网络并部署 CCAAS 链码
make all

# 3. 启动 Go 后端服务（监听 http://127.0.0.1:8080）
make backend

# 4. 新开终端启动 React 前端（访问 http://127.0.0.1:5173）
cd frontend && npm install && npm run dev

# 5. 运行端到端全链路自动化测试
make test

# 6. 停止并清理全部容器与账本数据
make down
```

## 文档索引

- 课程题目原文：[docs/区块链技术_选题.pdf](./docs/区块链技术_选题.pdf)
- 题目拆解笔记：[docs/题目.md](./docs/题目.md)
- 后端接口文档：[API.md](./API.md)
