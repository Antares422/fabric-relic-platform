import { useEffect, useRef, useState } from 'react';
import { FileCheck2, FileUp, ShieldAlert, ShieldCheck } from 'lucide-react';
import { api, stripParens } from '../api/client';
import { CopyableHash } from '../components/CopyableHash';
import type { OrgKey, Relic, VerifyResult } from '../types';

interface VerifyPageProps {
  org: OrgKey;
}

export function VerifyPage({ org }: VerifyPageProps) {
  const [relics, setRelics] = useState<Relic[]>([]);
  const [selectedId, setSelectedId] = useState('');
  const [field, setField] = useState('any');
  const [file, setFile] = useState<File | null>(null);
  const [verifying, setVerifying] = useState(false);
  const [result, setResult] = useState<VerifyResult | null>(null);
  const [error, setError] = useState('');
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    api
      .listRelics(org)
      .then((list) => {
        setRelics(list);
        if (list.length > 0 && !selectedId) {
          setSelectedId(list[0].relicId);
        }
      })
      .catch(() => {});
  }, [org]);

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedId || !file) return;
    setVerifying(true);
    setError('');
    setResult(null);
    try {
      const res = await api.verifyFile(org, selectedId, file, field);
      setResult(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : '核验请求失败');
    } finally {
      setVerifying(false);
    }
  };

  return (
    <div>
      <div className="cds-page-header">
        <div className="cds-page-title-group">
          <h1 className="cds-page-title">IPFS 数字档案防篡改核验</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue mono">SHA-256</span>
            <span className="cds-tag cds-tag-neutral">链上哈希比对</span>
          </div>
        </div>
      </div>

      {error && <div className="cds-banner cds-banner-error">{error}</div>}

      <div className="cds-grid-equal">
        <form className="cds-panel" onSubmit={handleVerify}>
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>上传待核验文件</span>
            </div>
          </div>

          <div className="cds-form-grid">
            <div className="cds-field cds-field-full">
              <label className="cds-label">比对目标文物</label>
              <select
                className="cds-select"
                value={selectedId}
                onChange={(e) => setSelectedId(e.target.value)}
              >
                {relics.map((r) => (
                  <option key={r.relicId} value={r.relicId}>
                    {r.relicId} / {stripParens(r.name)}
                  </option>
                ))}
              </select>
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">链上比对字段</label>
              <select
                className="cds-select"
                value={field}
                onChange={(e) => setField(e.target.value)}
              >
                <option value="any">全部存证字段</option>
                <option value="image">高清影像哈希</option>
                <option value="model3d">三维扫描模型哈希</option>
              </select>
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">待检验本地文件</label>
              <input
                ref={inputRef}
                type="file"
                style={{ display: 'none' }}
                onChange={(e) => setFile(e.target.files?.[0] || null)}
              />
              <div className="cds-dropzone" onClick={() => inputRef.current?.click()}>
                <span style={{ fontSize: 13 }}>
                  {file ? `${file.name} / ${(file.size / 1024).toFixed(1)} KB` : '选择待校验文件'}
                </span>
                <span className="cds-btn cds-btn-sm">
                  <FileUp size={14} />
                  <span>选择文件</span>
                </span>
              </div>
            </div>
          </div>

          <div className="cds-actions" style={{ marginTop: 20 }}>
            <button
              type="submit"
              className="cds-btn cds-btn-primary"
              disabled={verifying || !file || !selectedId}
            >
              <FileCheck2 size={15} />
              <span>{verifying ? '正在计算比对' : '执行哈希一致性核验'}</span>
            </button>
          </div>
        </form>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">02</span>
              <span>核验结果报告</span>
            </div>
            {result && (
              <span
                className={`cds-tag ${result.verified ? 'cds-tag-green' : 'cds-tag-red'}`}
              >
                {result.verified ? <ShieldCheck size={13} /> : <ShieldAlert size={13} />}
                <span>{result.verified ? '哈希一致 未篡改' : '哈希不匹配 已篡改'}</span>
              </span>
            )}
          </div>

          {!result ? (
            <div className="cds-empty">尚未执行文件哈希核验</div>
          ) : (
            <>
              <div className="cds-kv-grid">
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">目标文物编号</div>
                  <div className="cds-kv-val mono">{result.relicId}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">核验结论</div>
                  <div className="cds-kv-val">
                    {result.verified ? '与链上存证完全一致' : '与链上存证不一致'}
                  </div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">上传文件名</div>
                  <div className="cds-kv-val">{result.fileName}</div>
                </div>
                <div className="cds-kv-cell">
                  <div className="cds-kv-key">命中字段</div>
                  <div className="cds-kv-val mono">{result.matchedField || '-'}</div>
                </div>
              </div>

              <div className="cds-hash-panel" style={{ marginBottom: 0 }}>
                <CopyableHash label="实测 SHA-256" value={result.computedHash} />
                <CopyableHash label="链上影像哈希" value={result.onChainImage} />
                <CopyableHash label="链上模型哈希" value={result.onChainModel} />
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
