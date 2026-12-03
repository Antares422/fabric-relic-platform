import { useEffect, useState } from 'react';
import { RefreshCw, Search } from 'lucide-react';
import { api, formatTime, shortHash } from '../api/client';
import { CopyableHash } from '../components/CopyableHash';
import { Pagination } from '../components/Pagination';
import type { BlockInfo, ChainInfo, OrgKey, TxBrief } from '../types';

interface ExplorerPageProps {
  org: OrgKey;
}

export function ExplorerPage({ org }: ExplorerPageProps) {
  const [chainInfo, setChainInfo] = useState<ChainInfo | null>(null);
  const [blocks, setBlocks] = useState<BlockInfo[]>([]);
  const [selectedBlock, setSelectedBlock] = useState<BlockInfo | null>(null);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(5);
  const [txQuery, setTxQuery] = useState('');
  const [txResult, setTxResult] = useState<TxBrief | null>(null);
  const [txError, setTxError] = useState('');
  const [loading, setLoading] = useState(false);

  const loadChain = async () => {
    setLoading(true);
    try {
      const [info, recent] = await Promise.all([
        api.getChainInfo(org),
        api.getBlocks(org, 50),
      ]);
      setChainInfo(info);
      setBlocks(recent);
      if (recent.length > 0) {
        setSelectedBlock((prev) =>
          prev && recent.some((b) => b.number === prev.number)
            ? recent.find((b) => b.number === prev.number) || recent[0]
            : recent[0]
        );
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadChain();
  }, [org]);

  const lookupTx = async (id: string) => {
    const trimmed = id.trim();
    if (!trimmed) return;
    setTxQuery(trimmed);
    setTxError('');
    setTxResult(null);
    try {
      const res = await api.getTx(org, trimmed);
      setTxResult(res);
    } catch (err) {
      setTxError(err instanceof Error ? err.message : '未查询到该交易');
    }
  };

  const handleSearchTx = async (e: React.FormEvent) => {
    e.preventDefault();
    await lookupTx(txQuery);
  };

  const pagedBlocks = blocks.slice((page - 1) * pageSize, page * pageSize);

  return (
    <div>
      <div className="cds-page-header">
        <div className="cds-page-title-group">
          <h1 className="cds-page-title">实时区块与交易浏览器</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue mono">
              {chainInfo?.channelName || 'relicchannel'}
            </span>
            <span className="cds-tag cds-tag-green">Raft 共识运行中</span>
          </div>
        </div>
        <div className="cds-actions">
          <button
            type="button"
            className="cds-btn"
            onClick={() => void loadChain()}
            disabled={loading}
          >
            <RefreshCw size={15} />
            <span>同步最新区块</span>
          </button>
        </div>
      </div>

      <section className="cds-grid-4">
        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">当前区块高度</span>
            <span className="cds-tag cds-tag-blue mono">HEIGHT</span>
          </div>
          <div className="cds-stat-value">#{chainInfo?.height ?? 0}</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">联盟成员节点</span>
            <span className="cds-tag cds-tag-green mono">3 ORGS</span>
          </div>
          <div className="cds-stat-value">{chainInfo?.organizations?.length ?? 3}</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">链码背书门槛</span>
            <span className="cds-tag cds-tag-neutral">多方共识</span>
          </div>
          <div className="cds-stat-value">2 / 3</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">隐私数据集合</span>
            <span className="cds-tag cds-tag-blue mono">PDC</span>
          </div>
          <div className="cds-stat-value">2</div>
        </div>
      </section>

      <div className="cds-hash-panel">
        <CopyableHash label="最新区块哈希" value={chainInfo?.currentBlockHash} />
        <CopyableHash label="前序区块哈希" value={chainInfo?.previousBlockHash} />
      </div>

      <section className="cds-grid-split-stretch">
        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>最新区块列表</span>
            </div>
            <span className="cds-tag cds-tag-neutral mono">{blocks.length} 个区块</span>
          </div>

          <div className="cds-table-wrap">
            <table className="cds-table">
              <thead>
                <tr>
                  <th>区块号</th>
                  <th>数据哈希</th>
                  <th>交易数</th>
                  <th>状态</th>
                </tr>
              </thead>
              <tbody>
                {pagedBlocks.map((b) => (
                  <tr
                    key={b.number}
                    className={`clickable ${selectedBlock?.number === b.number ? 'selected' : ''}`}
                    onClick={() => setSelectedBlock(b)}
                  >
                    <td className="mono">#{b.number}</td>
                    <td className="mono">{shortHash(b.dataHash, 12, 8)}</td>
                    <td className="mono">{b.txCount}</td>
                    <td>
                      <span className="cds-tag cds-tag-green mono">VALID</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <Pagination
            total={blocks.length}
            page={page}
            pageSize={pageSize}
            pageSizeOptions={[5, 8, 12, 20]}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          />
        </div>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">02</span>
              <span>
                {selectedBlock ? `区块 #${selectedBlock.number} 明细` : '区块交易明细'}
              </span>
            </div>
            {selectedBlock && (
              <span className="cds-tag cds-tag-blue mono">{selectedBlock.txCount} 笔交易</span>
            )}
          </div>

          {selectedBlock && (
            <>
              <div className="cds-hash-panel">
                <CopyableHash label="区块 DataHash" value={selectedBlock.dataHash} />
                <CopyableHash label="前序 PreviousHash" value={selectedBlock.previousHash} />
              </div>

              <div className="cds-table-wrap" style={{ marginBottom: 20 }}>
                <table className="cds-table">
                  <thead>
                    <tr>
                      <th>交易 TxID</th>
                      <th>类型</th>
                      <th>时间</th>
                      <th>验证</th>
                    </tr>
                  </thead>
                  <tbody>
                    {selectedBlock.transactions.map((tx, idx) => (
                      <tr
                        key={tx.txId || idx}
                        className="clickable"
                        onClick={() => {
                          if (tx.txId) {
                            void lookupTx(tx.txId);
                          }
                        }}
                      >
                        <td className="mono">{shortHash(tx.txId || 'GENESIS', 12, 8)}</td>
                        <td className="mono">{tx.type || '-'}</td>
                        <td className="mono">{formatTime(tx.timestamp)}</td>
                        <td>
                          <span
                            className={`cds-tag mono ${
                              tx.valid ? 'cds-tag-green' : 'cds-tag-red'
                            }`}
                          >
                            {tx.validationCode}
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )}

          <div style={{ marginTop: 'auto', paddingTop: 16 }}>
            <div className="cds-panel-header">
              <div className="cds-panel-title">
                <span className="cds-index-chip">03</span>
                <span>按交易 TxID 精准溯源</span>
              </div>
            </div>

            <form
              onSubmit={handleSearchTx}
              style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr) 104px', gap: 8 }}
            >
              <input
                className="cds-input mono"
                placeholder="输入 64 位交易哈希 TxID"
                value={txQuery}
                onChange={(e) => setTxQuery(e.target.value)}
              />
              <button type="submit" className="cds-btn cds-btn-primary">
                <Search size={15} />
                <span>检索</span>
              </button>
            </form>

            {txError && (
              <div className="cds-banner cds-banner-error" style={{ marginTop: 12, marginBottom: 0 }}>
                {txError}
              </div>
            )}

            {txResult && (
              <div className="cds-kv-grid" style={{ marginTop: 12, marginBottom: 0 }}>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">所属通道</div>
                  <div className="cds-kv-val mono">{txResult.channelId}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">验证状态</div>
                  <div className="cds-kv-val mono">{txResult.validationCode}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">交易类型</div>
                  <div className="cds-kv-val mono">{txResult.type}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">上链时间戳</div>
                  <div className="cds-kv-val mono">{formatTime(txResult.timestamp)}</div>
                </div>
              </div>
            )}
          </div>
        </div>
      </section>
    </div>
  );
}
