import { useEffect, useState } from 'react';
import { ArrowRightLeft, CheckCircle2, RefreshCw, XCircle } from 'lucide-react';
import { api, formatOrgName, formatStatus, formatTime, stripParens } from '../api/client';
import type { OrgKey, Relic } from '../types';

interface TransferPageProps {
  org: OrgKey;
  initialRelicId?: string;
}

export function TransferPage({ org, initialRelicId }: TransferPageProps) {
  const [relics, setRelics] = useState<Relic[]>([]);
  const [selectedId, setSelectedId] = useState(initialRelicId || '');
  const [mode, setMode] = useState<'two-step' | 'direct'>('two-step');
  const [toOrgMsp, setToOrgMsp] = useState(org === 'museumA' ? 'MuseumBMSP' : 'MuseumAMSP');
  const [purpose, setPurpose] = useState('借展');
  const [remark, setRemark] = useState('');

  const [insuranceValue, setInsuranceValue] = useState('');
  const [escortCompany, setEscortCompany] = useState('');
  const [agreementHash, setAgreementHash] = useState('');
  const [confidentialTerms, setConfidentialTerms] = useState('');

  const [receiveRemark, setReceiveRemark] = useState('开箱核验铅封与器物状态完好，已入恒温恒湿库房');
  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const loadRelics = async () => {
    try {
      const list = await api.listRelics(org);
      setRelics(list);
      if (list.length > 0 && !list.some((r) => r.relicId === selectedId)) {
        setSelectedId(
          initialRelicId && list.some((r) => r.relicId === initialRelicId)
            ? initialRelicId
            : list[0].relicId
        );
      }
    } catch {
      // handled below
    }
  };

  useEffect(() => {
    setToOrgMsp(org === 'museumA' ? 'MuseumBMSP' : 'MuseumAMSP');
    void loadRelics();
  }, [org]);

  const handleInitiate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId) return;
    setSubmitting(true);
    setFeedback(null);
    try {
      if (mode === 'direct') {
        const res = await api.directTransfer(org, selectedId, {
          toOrgMsp,
          purpose,
          remark: remark.trim(),
        });
        setFeedback({
          type: 'success',
          text: `直接流转完成，已写入区块 #${res.blockNumber}`,
        });
      } else {
        const hasPriv =
          insuranceValue.trim() || escortCompany.trim() || confidentialTerms.trim();
        const res = await api.initiateTransfer(org, selectedId, {
          toOrgMsp,
          purpose,
          remark: remark.trim(),
          privateAgreement: hasPriv
            ? {
                insuranceValue: insuranceValue.trim(),
                escortCompany: escortCompany.trim(),
                agreementHash: agreementHash.trim(),
                confidentialTerms: confidentialTerms.trim(),
              }
            : undefined,
        });
        const privNote = res.privateBlockNumber
          ? `，保密协议区块 #${res.privateBlockNumber}`
          : '';
        setFeedback({
          type: 'success',
          text: `流转单已上链，区块 #${res.blockNumber}${privNote}`,
        });
      }
      await loadRelics();
    } catch (err) {
      setFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : '发起流转失败',
      });
    } finally {
      setSubmitting(false);
    }
  };

  const handleAccept = async (relicId: string) => {
    setSubmitting(true);
    setFeedback(null);
    try {
      const res = await api.acceptTransfer(org, relicId, receiveRemark.trim());
      setFeedback({
        type: 'success',
        text: `已签收 ${relicId}，区块 #${res.blockNumber}`,
      });
      await loadRelics();
    } catch (err) {
      setFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : '签收失败',
      });
    } finally {
      setSubmitting(false);
    }
  };

  const handleCancel = async (relicId: string) => {
    setSubmitting(true);
    setFeedback(null);
    try {
      const res = await api.cancelTransfer(org, relicId, '计划调整撤销本次流转');
      setFeedback({
        type: 'success',
        text: `已撤销 ${relicId} 流转单，区块 #${res.blockNumber}`,
      });
      await loadRelics();
    } catch (err) {
      setFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : '撤销流转失败',
      });
    } finally {
      setSubmitting(false);
    }
  };

  const inTransitRelics = relics.filter((r) => r.status === 'IN_TRANSIT' && r.pendingTransfer);
  const currentMsp =
    org === 'museumA' ? 'MuseumAMSP' : org === 'museumB' ? 'MuseumBMSP' : 'AppraisalMSP';

  return (
    <div>
      <div className="cds-page-header">
        <div className="cds-page-title-group">
          <h1 className="cds-page-title">跨馆流转与点交工作台</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue">{formatOrgName(currentMsp)}</span>
            <span className="cds-tag cds-tag-neutral mono">{currentMsp}</span>
          </div>
        </div>
        <div className="cds-actions">
          <button type="button" className="cds-btn" onClick={() => void loadRelics()}>
            <RefreshCw size={15} />
            <span>刷新列表</span>
          </button>
        </div>
      </div>

      {feedback && (
        <div
          className={`cds-banner ${
            feedback.type === 'success' ? 'cds-banner-success' : 'cds-banner-error'
          }`}
        >
          <span>{feedback.text}</span>
        </div>
      )}

      <div className="cds-grid-equal">
        <form className="cds-panel" onSubmit={handleInitiate}>
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>发起跨馆流转</span>
            </div>
            <div className="cds-actions">
              <button
                type="button"
                className={`cds-btn cds-btn-sm ${mode === 'two-step' ? 'cds-btn-primary' : ''}`}
                onClick={() => setMode('two-step')}
              >
                两步点交
              </button>
              <button
                type="button"
                className={`cds-btn cds-btn-sm ${mode === 'direct' ? 'cds-btn-primary' : ''}`}
                onClick={() => setMode('direct')}
              >
                一步直转
              </button>
            </div>
          </div>

          <div className="cds-form-grid">
            <div className="cds-field cds-field-full">
              <label className="cds-label">流转文物</label>
              <select
                className="cds-select"
                value={selectedId}
                onChange={(e) => setSelectedId(e.target.value)}
              >
                {relics.map((r) => (
                  <option key={r.relicId} value={r.relicId}>
                    {r.relicId} / {stripParens(r.name)} / {formatOrgName(r.currentOwnerMsp)} /{' '}
                    {formatStatus(r.status).label}
                  </option>
                ))}
              </select>
            </div>

            <div className="cds-field">
              <label className="cds-label">目标接收博物馆</label>
              <select
                className="cds-select"
                value={toOrgMsp}
                onChange={(e) => setToOrgMsp(e.target.value)}
              >
                <option value="MuseumAMSP">广东省博物馆</option>
                <option value="MuseumBMSP">上海博物馆</option>
              </select>
            </div>

            <div className="cds-field">
              <label className="cds-label">流转用途</label>
              <select
                className="cds-select"
                value={purpose}
                onChange={(e) => setPurpose(e.target.value)}
              >
                <option value="借展">借展</option>
                <option value="永久调拨">永久调拨</option>
                <option value="修复协作">修复协作</option>
                <option value="学术研究">学术研究</option>
              </select>
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">公开流转备注</label>
              <input
                className="cds-input"
                placeholder="展览名称、展期或调拨文号"
                value={remark}
                onChange={(e) => setRemark(e.target.value)}
              />
            </div>

            {mode === 'two-step' && (
              <>
                <div className="cds-field">
                  <label className="cds-label">保密投保金额</label>
                  <input
                    className="cds-input"
                    placeholder="例如：RMB 40,000,000"
                    value={insuranceValue}
                    onChange={(e) => setInsuranceValue(e.target.value)}
                  />
                </div>

                <div className="cds-field">
                  <label className="cds-label">保密押运单位</label>
                  <input
                    className="cds-input"
                    placeholder="例如：中保特运武装押运一队"
                    value={escortCompany}
                    onChange={(e) => setEscortCompany(e.target.value)}
                  />
                </div>

                <div className="cds-field cds-field-full">
                  <label className="cds-label">保密协议哈希</label>
                  <input
                    className="cds-input mono"
                    placeholder="交接协议文件 SHA-256 摘要"
                    value={agreementHash}
                    onChange={(e) => setAgreementHash(e.target.value)}
                  />
                </div>

                <div className="cds-field cds-field-full">
                  <label className="cds-label">保密交接条款</label>
                  <textarea
                    className="cds-textarea"
                    placeholder="仅博物馆组织间同步的包装、温湿度与安保条款"
                    value={confidentialTerms}
                    onChange={(e) => setConfidentialTerms(e.target.value)}
                  />
                </div>
              </>
            )}
          </div>

          <div className="cds-actions" style={{ marginTop: 20 }}>
            <button type="submit" className="cds-btn cds-btn-primary" disabled={submitting}>
              <ArrowRightLeft size={15} />
              <span>{submitting ? '正在提交上链' : '签名并发起流转'}</span>
            </button>
          </div>
        </form>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">02</span>
              <span>在途待签收清单</span>
            </div>
            <span className="cds-tag cds-tag-blue mono">{inTransitRelics.length} 件在途</span>
          </div>

          <div className="cds-field" style={{ marginBottom: 16 }}>
            <label className="cds-label">签收核验备注</label>
            <input
              className="cds-input"
              value={receiveRemark}
              onChange={(e) => setReceiveRemark(e.target.value)}
            />
          </div>

          {inTransitRelics.length === 0 ? (
            <div className="cds-empty">当前无待签收的在途流转文物</div>
          ) : (
            <div className="cds-list">
              {inTransitRelics.map((item) => {
                const pt = item.pendingTransfer!;
                return (
                  <div key={item.relicId} className="cds-list-item" style={{ cursor: 'default' }}>
                    <div className="cds-list-row">
                      <span className="cds-item-title">{stripParens(item.name)}</span>
                      <span className="cds-tag cds-tag-blue">{pt.purpose}</span>
                    </div>
                    <div className="cds-kv-grid" style={{ margin: '4px 0 8px' }}>
                      <div className="cds-kv-cell">
                        <div className="cds-kv-key">文物编号</div>
                        <div className="cds-kv-val mono">{item.relicId}</div>
                      </div>
                      <div className="cds-kv-cell">
                        <div className="cds-kv-key">发起时间</div>
                        <div className="cds-kv-val mono">{formatTime(pt.initiatedAt)}</div>
                      </div>
                      <div className="cds-kv-cell">
                        <div className="cds-kv-key">发出机构</div>
                        <div className="cds-kv-val">{formatOrgName(pt.fromOrgMsp, pt.fromOrgName)}</div>
                      </div>
                      <div className="cds-kv-cell">
                        <div className="cds-kv-key">目标接收机构</div>
                        <div className="cds-kv-val">{formatOrgName(pt.toOrgMsp, pt.toOrgName)}</div>
                      </div>
                    </div>
                    <div className="cds-actions">
                      <button
                        type="button"
                        className="cds-btn cds-btn-primary cds-btn-sm"
                        disabled={submitting}
                        onClick={() => void handleAccept(item.relicId)}
                      >
                        <CheckCircle2 size={14} />
                        <span>接收方签收确认</span>
                      </button>
                      <button
                        type="button"
                        className="cds-btn cds-btn-danger cds-btn-sm"
                        disabled={submitting}
                        onClick={() => void handleCancel(item.relicId)}
                      >
                        <XCircle size={14} />
                        <span>发起方撤销</span>
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
