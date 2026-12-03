import { useEffect, useState } from 'react';
import { ArrowRightLeft, Plus, RefreshCw, ShieldCheck } from 'lucide-react';
import {
  api,
  formatAction,
  formatOrgName,
  formatStatus,
  formatTime,
  shortHash,
  stripParens,
} from '../api/client';
import { CopyableHash } from '../components/CopyableHash';
import { Pagination } from '../components/Pagination';
import type {
  HealthInfo,
  NavTab,
  OrgKey,
  PlatformStats,
  Relic,
  RelicHistoryRecord,
} from '../types';

interface OverviewPageProps {
  org: OrgKey;
  health: HealthInfo | null;
  onNavigate: (tab: NavTab, relicId?: string) => void;
  initialRelicId?: string;
}

export function OverviewPage({
  org,
  health,
  onNavigate,
  initialRelicId,
}: OverviewPageProps) {
  const [stats, setStats] = useState<PlatformStats | null>(null);
  const [relics, setRelics] = useState<Relic[]>([]);
  const [selectedId, setSelectedId] = useState<string>(initialRelicId || '');
  const [history, setHistory] = useState<RelicHistoryRecord[]>([]);
  const [keyword, setKeyword] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [ownerFilter, setOwnerFilter] = useState('');
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(5);
  const [historyPage, setHistoryPage] = useState(1);
  const [imgBroken, setImgBroken] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const loadData = async () => {
    setLoading(true);
    setError('');
    try {
      const [statsRes, listRes] = await Promise.all([
        api.getStats(org),
        api.listRelics(org, {
          status: statusFilter || undefined,
          ownerMsp: ownerFilter || undefined,
          keyword: keyword.trim() || undefined,
        }),
      ]);
      setStats(statsRes);
      setRelics(listRes);
      setPage(1);
      if (listRes.length > 0) {
        const exists = listRes.some((r) => r.relicId === selectedId);
        if (!exists) {
          setSelectedId(listRes[0].relicId);
        }
      } else {
        setSelectedId('');
        setHistory([]);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : '加载馆藏数据失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadData();
    }, 220);
    return () => window.clearTimeout(timer);
  }, [org, statusFilter, ownerFilter, keyword]);

  useEffect(() => {
    if (initialRelicId) {
      setSelectedId(initialRelicId);
    }
  }, [initialRelicId]);

  useEffect(() => {
    setImgBroken(false);
    if (!selectedId) {
      setHistory([]);
      return;
    }
    setHistoryPage(1);
    let cancelled = false;
    api
      .getRelicHistory(org, selectedId)
      .then((res) => {
        if (!cancelled) {
          const sorted = [...(res || [])].sort((a, b) =>
            (b.timestamp || '').localeCompare(a.timestamp || '')
          );
          setHistory(sorted);
        }
      })
      .catch(() => {
        if (!cancelled) setHistory([]);
      });
    return () => {
      cancelled = true;
    };
  }, [org, selectedId]);

  const pagedRelics = relics.slice((page - 1) * pageSize, page * pageSize);
  const historyPageSize = 5;
  const pagedHistory = history.slice(
    (historyPage - 1) * historyPageSize,
    historyPage * historyPageSize
  );

  const activeRelic = relics.find((r) => r.relicId === selectedId) || null;
  const activeStatus = activeRelic ? formatStatus(activeRelic.status) : null;
  const authenticatedCount = stats?.byStatus?.AUTHENTICATED ?? 0;

  return (
    <div>
      <div className="cds-page-header">
        <div className="cds-page-title-group">
          <h1 className="cds-page-title">馆藏总览与链上溯源</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue mono">relicchannel</span>
            <span className="cds-tag cds-tag-neutral">多方共识 2 / 3</span>
          </div>
        </div>
        <div className="cds-actions">
          <button type="button" className="cds-btn" onClick={() => void loadData()} disabled={loading}>
            <RefreshCw size={15} />
            <span>刷新账本</span>
          </button>
          <button
            type="button"
            className="cds-btn cds-btn-primary"
            onClick={() => onNavigate('register')}
          >
            <Plus size={15} />
            <span>登记新文物</span>
          </button>
        </div>
      </div>

      {error && <div className="cds-banner cds-banner-error">{error}</div>}

      <section className="cds-grid-4">
        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">在链文物总数</span>
            <span className="cds-tag cds-tag-neutral mono">CouchDB</span>
          </div>
          <div className="cds-stat-value">{stats?.totalRelics ?? 0}</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">已鉴定真品</span>
            <span className="cds-tag cds-tag-green">真品存证</span>
          </div>
          <div className="cds-stat-value">{authenticatedCount}</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">跨馆流转次数</span>
            <span className="cds-tag cds-tag-blue">两步点交</span>
          </div>
          <div className="cds-stat-value">{stats?.totalTransfers ?? 0}</div>
        </div>

        <div className="cds-stat-card">
          <div className="cds-stat-top">
            <span className="cds-stat-label">通道区块高度</span>
            <span className="cds-tag cds-tag-green mono">
              {health?.fabricReady ? 'ONLINE' : 'OFFLINE'}
            </span>
          </div>
          <div className="cds-stat-value">#{health?.blockHeight ?? 0}</div>
        </div>
      </section>

      <section className="cds-grid-split">
        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>馆藏文物检索</span>
            </div>
            <span className="cds-tag cds-tag-neutral mono">{relics.length} 条记录</span>
          </div>

          <form
            className="cds-toolbar"
            onSubmit={(e) => {
              e.preventDefault();
              void loadData();
            }}
          >
            <input
              className="cds-input"
              type="text"
              placeholder="文物编号、名称、朝代"
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
            />
            <select
              className="cds-select"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
            >
              <option value="">全部状态</option>
              <option value="REGISTERED">待权威鉴定</option>
              <option value="AUTHENTICATED">已鉴定真品</option>
              <option value="IN_TRANSIT">跨馆流转中</option>
              <option value="SUSPECTED_FAKE">鉴定存疑</option>
            </select>
            <select
              className="cds-select"
              value={ownerFilter}
              onChange={(e) => setOwnerFilter(e.target.value)}
            >
              <option value="">全部机构</option>
              <option value="MuseumAMSP">广东省博物馆</option>
              <option value="MuseumBMSP">上海博物馆</option>
            </select>
          </form>

          {relics.length === 0 ? (
            <div className="cds-empty">当前筛选条件下无文物记录</div>
          ) : (
            <>
              <div className="cds-list">
                {pagedRelics.map((item) => {
                  const st = formatStatus(item.status);
                  return (
                    <button
                      key={item.relicId}
                      type="button"
                      className={`cds-list-item ${item.relicId === selectedId ? 'active' : ''}`}
                      onClick={() => setSelectedId(item.relicId)}
                    >
                      <div className="cds-list-row">
                        <span className="cds-item-title">{stripParens(item.name)}</span>
                        <span className={`cds-tag cds-tag-${st.tone}`}>{st.label}</span>
                      </div>
                      <div className="cds-item-meta">
                        <span className="mono">{item.relicId}</span>
                        <span>{stripParens(item.era) || '-'}</span>
                        <span>{stripParens(item.category) || '-'}</span>
                        <span>{formatOrgName(item.currentOwnerMsp, item.currentOwnerName)}</span>
                      </div>
                    </button>
                  );
                })}
              </div>

              <Pagination
                total={relics.length}
                page={page}
                pageSize={pageSize}
                pageSizeOptions={[5, 8, 12, 20]}
                onPageChange={setPage}
                onPageSizeChange={(size) => {
                  setPageSize(size);
                  setPage(1);
                }}
              />
            </>
          )}
        </div>

        <div className="cds-panel">
          {!activeRelic ? (
            <div className="cds-empty">未选择文物档案</div>
          ) : (
            <>
              <div className="cds-panel-header">
                <div className="cds-panel-title">
                  <span className="cds-index-chip">02</span>
                  <span>{stripParens(activeRelic.name)}</span>
                </div>
                {activeStatus && (
                  <span className={`cds-tag cds-tag-${activeStatus.tone}`}>
                    {activeStatus.label}
                  </span>
                )}
              </div>

              {activeRelic.imageCid && !imgBroken && (
                <img
                  key={activeRelic.imageCid}
                  className="cds-preview-img"
                  src={`/api/v1/files/ipfs/${encodeURIComponent(activeRelic.imageCid)}`}
                  alt={stripParens(activeRelic.name)}
                  onError={() => setImgBroken(true)}
                />
              )}

              <div className="cds-kv-grid">
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">文物编号</div>
                  <div className="cds-kv-val mono">{activeRelic.relicId}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">年代与类别</div>
                  <div className="cds-kv-val">
                    {stripParens(activeRelic.era) || '-'} / {stripParens(activeRelic.category) || '-'}
                  </div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">材质与尺寸</div>
                  <div className="cds-kv-val">
                    {stripParens(activeRelic.material) || '-'} / {stripParens(activeRelic.dimensions) || '-'}
                  </div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">当前保管机构</div>
                  <div className="cds-kv-val">
                    {formatOrgName(activeRelic.currentOwnerMsp, activeRelic.currentOwnerName)}
                  </div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">初始登记机构</div>
                  <div className="cds-kv-val">
                    {formatOrgName(activeRelic.originMuseumMsp, activeRelic.originMuseumName)}
                  </div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">流转与鉴定次数</div>
                  <div className="cds-kv-val tabular">
                    流转 {activeRelic.transferCount} 次 / 鉴定 {activeRelic.appraisals?.length ?? 0} 次
                  </div>
                </div>
              </div>

              {activeRelic.description && (
                <div className="cds-kv-grid" style={{ gridTemplateColumns: '1fr' }}>
                  <div className="cds-kv-cell">
                    <div className="cds-kv-key">器物描述</div>
                    <div style={{ fontSize: 13, color: 'var(--fg)', lineHeight: 1.6 }}>
                      {stripParens(activeRelic.description)}
                    </div>
                  </div>
                </div>
              )}

              <div className="cds-hash-panel">
                <CopyableHash label="高清图 IPFS CID" value={activeRelic.imageCid} />
                <CopyableHash label="高清图 SHA-256" value={activeRelic.imageHash} />
                {activeRelic.model3dCid && (
                  <CopyableHash label="三维模型 CID" value={activeRelic.model3dCid} />
                )}
                <CopyableHash label="最新交易 TxID" value={activeRelic.lastTxId} />
              </div>

              <div className="cds-panel-header" style={{ marginTop: 20 }}>
                <div className="cds-panel-title">
                  <span className="cds-index-chip">03</span>
                  <span>全生命周期不可篡改历史</span>
                </div>
                <div className="cds-actions">
                  <button
                    type="button"
                    className="cds-btn cds-btn-sm"
                    onClick={() => onNavigate('appraise', activeRelic.relicId)}
                  >
                    <ShieldCheck size={14} />
                    <span>鉴定与隐私</span>
                  </button>
                  <button
                    type="button"
                    className="cds-btn cds-btn-primary cds-btn-sm"
                    onClick={() => onNavigate('transfer', activeRelic.relicId)}
                  >
                    <ArrowRightLeft size={14} />
                    <span>跨馆流转</span>
                  </button>
                </div>
              </div>

              {history.length === 0 ? (
                <div className="cds-empty">暂无历史变更记录</div>
              ) : (
                <>
                  <div className="cds-timeline">
                    {pagedHistory.map((h) => (
                      <div key={h.txId} className="cds-tl-item">
                        <span className="cds-tl-action">
                          {formatAction(h.record?.lastAction || 'UPDATE')}
                        </span>
                        <div className="cds-tl-main">
                          <div className="cds-tl-desc">
                            {formatOrgName(h.record?.lastActorMsp, h.record?.lastActorName)} —{' '}
                            {stripParens(h.record?.lastActionRemark) || '账本状态更新'}
                          </div>
                          <div className="cds-tl-tx">{shortHash(h.txId, 18, 12)}</div>
                        </div>
                        <span className="cds-tl-time">{formatTime(h.timestamp)}</span>
                      </div>
                    ))}
                  </div>
                  {history.length > historyPageSize && (
                    <Pagination
                      total={history.length}
                      page={historyPage}
                      pageSize={historyPageSize}
                      onPageChange={setHistoryPage}
                    />
                  )}
                </>
              )}
            </>
          )}
        </div>
      </section>
    </div>
  );
}
