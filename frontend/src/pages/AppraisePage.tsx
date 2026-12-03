import { useEffect, useState } from 'react';
import { Lock, RefreshCw, ShieldCheck } from 'lucide-react';
import { api, ApiError, formatOrgName, formatStatus, stripParens } from '../api/client';
import type {
  AppraisalPrivateDetail,
  OrgKey,
  Relic,
  TransferPrivateAgreement,
} from '../types';

interface AppraisePageProps {
  org: OrgKey;
  initialRelicId?: string;
}

interface PdcState<T> {
  status: 'idle' | 'ok' | 'forbidden' | 'empty' | 'error';
  data?: T;
  message?: string;
}

export function AppraisePage({ org, initialRelicId }: AppraisePageProps) {
  const [relics, setRelics] = useState<Relic[]>([]);
  const [selectedId, setSelectedId] = useState(initialRelicId || '');
  const [expertName, setExpertName] = useState('张明远');
  const [expertCertNo, setExpertCertNo] = useState('NCHA-2026-0309');
  const [result, setResult] = useState('AUTHENTIC');
  const [grade, setGrade] = useState('一级文物');
  const [estimatedEra, setEstimatedEra] = useState('');
  const [conclusion, setConclusion] = useState('');

  const [internalValuation, setInternalValuation] = useState('');
  const [labTestMethod, setLabTestMethod] = useState('热释光测年与 X 射线荧光光谱分析');
  const [rawSpectrumHash, setRawSpectrumHash] = useState('');
  const [confidentialNotes, setConfidentialNotes] = useState('');

  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const [pdcAppraisal, setPdcAppraisal] = useState<PdcState<AppraisalPrivateDetail>>({ status: 'idle' });
  const [pdcTransfer, setPdcTransfer] = useState<PdcState<TransferPrivateAgreement>>({ status: 'idle' });

  const loadRelics = async () => {
    try {
      const list = await api.listRelics(org);
      setRelics(list);
      if (list.length > 0 && !list.some((r) => r.relicId === selectedId)) {
        setSelectedId(initialRelicId && list.some((r) => r.relicId === initialRelicId) ? initialRelicId : list[0].relicId);
      }
    } catch {
      // handled on submit
    }
  };

  const loadPdc = async (relicId: string) => {
    if (!relicId) return;
    try {
      const data = await api.readAppraisalPrivate(org, relicId);
      setPdcAppraisal({ status: 'ok', data });
    } catch (e) {
      if (e instanceof ApiError && e.status === 403) {
        setPdcAppraisal({ status: 'forbidden', message: e.message });
      } else if (e instanceof ApiError && e.status === 404) {
        setPdcAppraisal({ status: 'empty', message: e.message });
      } else {
        setPdcAppraisal({ status: 'error', message: e instanceof Error ? e.message : '读取失败' });
      }
    }

    try {
      const data = await api.readTransferPrivate(org, relicId);
      setPdcTransfer({ status: 'ok', data });
    } catch (e) {
      if (e instanceof ApiError && e.status === 403) {
        setPdcTransfer({ status: 'forbidden', message: e.message });
      } else if (e instanceof ApiError && e.status === 404) {
        setPdcTransfer({ status: 'empty', message: e.message });
      } else {
        setPdcTransfer({ status: 'error', message: e instanceof Error ? e.message : '读取失败' });
      }
    }
  };

  useEffect(() => {
    void loadRelics();
  }, [org]);

  useEffect(() => {
    if (selectedId) {
      void loadPdc(selectedId);
    }
  }, [org, selectedId]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId) return;
    setSubmitting(true);
    setFeedback(null);
    try {
      const hasPrivate =
        internalValuation.trim() || labTestMethod.trim() || confidentialNotes.trim();
      const res = await api.appraiseRelic(org, selectedId, {
        expertName: expertName.trim(),
        expertCertNo: expertCertNo.trim(),
        result,
        grade,
        estimatedEra: estimatedEra.trim(),
        conclusion: conclusion.trim(),
        reportHash: '',
        reportCid: '',
        privateDetail: hasPrivate
          ? {
              internalValuation: internalValuation.trim(),
              labTestMethod: labTestMethod.trim(),
              rawSpectrumHash: rawSpectrumHash.trim(),
              confidentialNotes: confidentialNotes.trim(),
            }
          : undefined,
      });
      const privNote = res.privateBlockNumber ? `，隐私集合区块 #${res.privateBlockNumber}` : '';
      setFeedback({
        type: 'success',
        text: `鉴定结论已写入区块 #${res.blockNumber}${privNote}`,
      });
      await loadRelics();
      await loadPdc(selectedId);
    } catch (err) {
      setFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : '提交鉴定失败',
      });
    } finally {
      setSubmitting(false);
    }
  };

  const currentMsp =
    org === 'museumA' ? 'MuseumAMSP' : org === 'museumB' ? 'MuseumBMSP' : 'AppraisalMSP';

  return (
    <div>
      <div className="cds-page-header">
        <div className="cds-page-title-group">
          <h1 className="cds-page-title">权威鉴定与隐私数据集合</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue">{formatOrgName(currentMsp)}</span>
            <span className="cds-tag cds-tag-neutral mono">{currentMsp}</span>
          </div>
        </div>
        <div className="cds-actions">
          <button
            type="button"
            className="cds-btn"
            onClick={() => selectedId && void loadPdc(selectedId)}
          >
            <RefreshCw size={15} />
            <span>重新读取隐私集合</span>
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

      <form className="cds-grid-2" onSubmit={handleSubmit}>
        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>公开鉴定结论提交</span>
            </div>
            <span className="cds-tag cds-tag-neutral mono">AppraisalMSP</span>
          </div>

          <div className="cds-form-grid">
            <div className="cds-field cds-field-full">
              <label className="cds-label">目标文物</label>
              <select
                className="cds-select"
                value={selectedId}
                onChange={(e) => setSelectedId(e.target.value)}
              >
                {relics.map((r) => (
                  <option key={r.relicId} value={r.relicId}>
                    {r.relicId} / {stripParens(r.name)} / {formatStatus(r.status).label}
                  </option>
                ))}
              </select>
            </div>

            <div className="cds-field">
              <label className="cds-label">主鉴专家</label>
              <input
                className="cds-input"
                required
                value={expertName}
                onChange={(e) => setExpertName(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">专家资格编号</label>
              <input
                className="cds-input mono"
                value={expertCertNo}
                onChange={(e) => setExpertCertNo(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">真伪结论</label>
              <select
                className="cds-select"
                value={result}
                onChange={(e) => setResult(e.target.value)}
              >
                <option value="AUTHENTIC">真品</option>
                <option value="SUSPECTED_FAKE">存疑或疑似赝品</option>
                <option value="NEEDS_FURTHER_TEST">待进一步检测</option>
              </select>
            </div>

            <div className="cds-field">
              <label className="cds-label">文物定级</label>
              <select
                className="cds-select"
                value={grade}
                onChange={(e) => setGrade(e.target.value)}
              >
                <option value="一级文物">一级文物</option>
                <option value="二级文物">二级文物</option>
                <option value="三级文物">三级文物</option>
                <option value="一般文物">一般文物</option>
                <option value="未定级">未定级</option>
              </select>
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">断代意见</label>
              <input
                className="cds-input"
                placeholder="例如：明永乐时期"
                value={estimatedEra}
                onChange={(e) => setEstimatedEra(e.target.value)}
              />
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">公开鉴定评语</label>
              <textarea
                className="cds-textarea"
                required
                placeholder="器型、釉质、胎骨及年代综合评定结论"
                value={conclusion}
                onChange={(e) => setConclusion(e.target.value)}
              />
            </div>
          </div>

          <div className="cds-actions" style={{ marginTop: 20 }}>
            <button type="submit" className="cds-btn cds-btn-primary" disabled={submitting}>
              <ShieldCheck size={15} />
              <span>{submitting ? '正在背书提交' : '签名并提交鉴定结论'}</span>
            </button>
          </div>
        </div>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">02</span>
              <span>实验室隐私数据集合写入</span>
            </div>
            <span className="cds-tag cds-tag-blue mono">appraisalPrivateCollection</span>
          </div>

          <div className="cds-form-grid">
            <div className="cds-field cds-field-full">
              <label className="cds-label">内部参考估值</label>
              <input
                className="cds-input"
                placeholder="例如：RMB 38,000,000"
                value={internalValuation}
                onChange={(e) => setInternalValuation(e.target.value)}
              />
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">实验室检测方法</label>
              <input
                className="cds-input"
                value={labTestMethod}
                onChange={(e) => setLabTestMethod(e.target.value)}
              />
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">原始光谱数据哈希</label>
              <input
                className="cds-input mono"
                placeholder="SHA-256 摘要"
                value={rawSpectrumHash}
                onChange={(e) => setRawSpectrumHash(e.target.value)}
              />
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">机密备注</label>
              <textarea
                className="cds-textarea"
                placeholder="仅鉴定机构节点本地私有存储的补充检测记录"
                value={confidentialNotes}
                onChange={(e) => setConfidentialNotes(e.target.value)}
              />
            </div>
          </div>
        </div>
      </form>

      <section className="cds-grid-2 cds-section-gap">
        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <Lock size={15} />
              <span className="mono">appraisalPrivateCollection</span>
            </div>
            {pdcAppraisal.status === 'ok' && (
              <span className="cds-tag cds-tag-green mono">HTTP 200 已授权</span>
            )}
            {pdcAppraisal.status === 'forbidden' && (
              <span className="cds-tag cds-tag-red mono">HTTP 403 已隔离</span>
            )}
            {pdcAppraisal.status === 'empty' && (
              <span className="cds-tag cds-tag-neutral mono">HTTP 404 暂无数据</span>
            )}
          </div>

          {pdcAppraisal.status === 'ok' && pdcAppraisal.data ? (
            <div className="cds-kv-grid" style={{ marginBottom: 0 }}>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">内部估值</div>
                <div className="cds-kv-val">{stripParens(pdcAppraisal.data.internalValuation) || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">检测方法</div>
                <div className="cds-kv-val">{stripParens(pdcAppraisal.data.labTestMethod) || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">光谱数据哈希</div>
                <div className="cds-kv-val mono">{pdcAppraisal.data.rawSpectrumHash || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">机密备注</div>
                <div className="cds-kv-val">{stripParens(pdcAppraisal.data.confidentialNotes) || '-'}</div>
              </div>
            </div>
          ) : (
            <div className="cds-empty">{pdcAppraisal.message || '当前文物无实验室隐私数据'}</div>
          )}
        </div>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <Lock size={15} />
              <span className="mono">museumTransferPrivateCollection</span>
            </div>
            {pdcTransfer.status === 'ok' && (
              <span className="cds-tag cds-tag-green mono">HTTP 200 已授权</span>
            )}
            {pdcTransfer.status === 'forbidden' && (
              <span className="cds-tag cds-tag-red mono">HTTP 403 已隔离</span>
            )}
            {pdcTransfer.status === 'empty' && (
              <span className="cds-tag cds-tag-neutral mono">HTTP 404 暂无数据</span>
            )}
          </div>

          {pdcTransfer.status === 'ok' && pdcTransfer.data ? (
            <div className="cds-kv-grid" style={{ marginBottom: 0 }}>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">投保金额</div>
                <div className="cds-kv-val">{stripParens(pdcTransfer.data.insuranceValue) || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">押运单位</div>
                <div className="cds-kv-val">{stripParens(pdcTransfer.data.escortCompany) || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">交接协议哈希</div>
                <div className="cds-kv-val mono">{pdcTransfer.data.agreementHash || '-'}</div>
              </div>
              <div className="cds-kv-cell">
                <div className="cds-kv-key">保密条款</div>
                <div className="cds-kv-val">{stripParens(pdcTransfer.data.confidentialTerms) || '-'}</div>
              </div>
            </div>
          ) : (
            <div className="cds-empty">{pdcTransfer.message || '当前文物无博物馆保密交接协议'}</div>
          )}
        </div>
      </section>
    </div>
  );
}
