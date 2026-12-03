import { useRef, useState } from 'react';
import { FileUp, Plus } from 'lucide-react';
import { api, formatOrgName } from '../api/client';
import { CopyableHash } from '../components/CopyableHash';
import type { NavTab, OrgKey, UploadResult } from '../types';

interface RegisterPageProps {
  org: OrgKey;
  onRegistered: (tab: NavTab, relicId?: string) => void;
}

export function RegisterPage({ org, onRegistered }: RegisterPageProps) {
  const [relicId, setRelicId] = useState(`RELIC-2026-${String(Math.floor(100 + Math.random() * 899))}`);
  const [name, setName] = useState('');
  const [era, setEra] = useState('');
  const [category, setCategory] = useState('陶瓷器');
  const [material, setMaterial] = useState('');
  const [dimensions, setDimensions] = useState('');
  const [description, setDescription] = useState('');
  const [imageUpload, setImageUpload] = useState<UploadResult | null>(null);
  const [modelUpload, setModelUpload] = useState<UploadResult | null>(null);
  const [uploadingImage, setUploadingImage] = useState(false);
  const [uploadingModel, setUploadingModel] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  const imgInputRef = useRef<HTMLInputElement>(null);
  const modelInputRef = useRef<HTMLInputElement>(null);

  const handleUpload = async (file: File, target: 'image' | 'model') => {
    setFeedback(null);
    if (target === 'image') setUploadingImage(true);
    else setUploadingModel(true);
    try {
      const res = await api.uploadFile(org, file);
      if (target === 'image') setImageUpload(res);
      else setModelUpload(res);
    } catch (e) {
      setFeedback({ type: 'error', text: e instanceof Error ? e.message : '文件上传失败' });
    } finally {
      if (target === 'image') setUploadingImage(false);
      else setUploadingModel(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setFeedback(null);
    try {
      const res = await api.registerRelic(org, {
        relicId: relicId.trim(),
        name: name.trim(),
        era: era.trim(),
        category,
        material: material.trim(),
        dimensions: dimensions.trim(),
        description: description.trim(),
        imageHash: imageUpload?.sha256 || '',
        imageCid: imageUpload?.ipfsCid || '',
        model3dHash: modelUpload?.sha256 || '',
        model3dCid: modelUpload?.ipfsCid || '',
      });
      setFeedback({
        type: 'success',
        text: `已写入区块 #${res.blockNumber}，交易哈希 ${res.txId.slice(0, 18)}...`,
      });
      setTimeout(() => onRegistered('overview', res.relic.relicId), 900);
    } catch (err) {
      setFeedback({
        type: 'error',
        text: err instanceof Error ? err.message : '文物登记上链失败',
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
          <h1 className="cds-page-title">文物登记上链</h1>
          <div className="cds-page-meta">
            <span className="cds-tag cds-tag-blue">{formatOrgName(currentMsp)}</span>
            <span className="cds-tag cds-tag-neutral mono">{currentMsp}</span>
          </div>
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

      <form className="cds-grid-equal" onSubmit={handleSubmit}>
        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">01</span>
              <span>文物基础元数据</span>
            </div>
            <span className="cds-tag cds-tag-neutral">链上公开账本</span>
          </div>

          <div className="cds-form-grid">
            <div className="cds-field">
              <label className="cds-label">文物编号</label>
              <input
                className="cds-input mono"
                required
                value={relicId}
                onChange={(e) => setRelicId(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">文物名称</label>
              <input
                className="cds-input"
                required
                placeholder="例如：北宋汝窑天青釉洗"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">所属年代</label>
              <input
                className="cds-input"
                placeholder="例如：北宋"
                value={era}
                onChange={(e) => setEra(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">文物类别</label>
              <select
                className="cds-select"
                value={category}
                onChange={(e) => setCategory(e.target.value)}
              >
                <option value="陶瓷器">陶瓷器</option>
                <option value="青铜器">青铜器</option>
                <option value="玉器">玉器</option>
                <option value="书画">书画</option>
                <option value="金银器">金银器</option>
                <option value="石刻造像">石刻造像</option>
              </select>
            </div>

            <div className="cds-field">
              <label className="cds-label">器物材质</label>
              <input
                className="cds-input"
                placeholder="例如：青瓷"
                value={material}
                onChange={(e) => setMaterial(e.target.value)}
              />
            </div>

            <div className="cds-field">
              <label className="cds-label">尺寸与重量</label>
              <input
                className="cds-input"
                placeholder="例如：口径 13.0cm，高 3.3cm"
                value={dimensions}
                onChange={(e) => setDimensions(e.target.value)}
              />
            </div>

            <div className="cds-field cds-field-full">
              <label className="cds-label">器物特征描述</label>
              <textarea
                className="cds-textarea"
                placeholder="器型、纹饰、釉色、款识或保存现状"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
          </div>

          <div className="cds-actions" style={{ marginTop: 20 }}>
            <button type="submit" className="cds-btn cds-btn-primary" disabled={submitting}>
              <Plus size={15} />
              <span>{submitting ? '正在背书提交' : '签名并登记上链'}</span>
            </button>
          </div>
        </div>

        <div className="cds-panel">
          <div className="cds-panel-header">
            <div className="cds-panel-title">
              <span className="cds-index-chip">02</span>
              <span>IPFS 链下大文件存证</span>
            </div>
            <span className="cds-tag cds-tag-blue mono">IPFS Kubo</span>
          </div>

          <div className="cds-field" style={{ marginBottom: 16 }}>
            <label className="cds-label">高清影像文件</label>
            <input
              ref={imgInputRef}
              type="file"
              accept="image/*,.pdf,.txt"
              style={{ display: 'none' }}
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) void handleUpload(file, 'image');
              }}
            />
            <div className="cds-dropzone" onClick={() => imgInputRef.current?.click()}>
              <span style={{ fontSize: 13 }}>
                {imageUpload ? imageUpload.fileName : '选择文物高清影像上传至 IPFS'}
              </span>
              <span className="cds-btn cds-btn-sm">
                <FileUp size={14} />
                <span>{uploadingImage ? '上传中' : '选择文件'}</span>
              </span>
            </div>
          </div>

          {imageUpload && (
            <>
              {imageUpload.contentType.startsWith('image/') && (
                <img
                  className="cds-preview-img"
                  src={imageUpload.previewUrl}
                  alt={imageUpload.fileName}
                />
              )}
              <div className="cds-hash-panel">
                <CopyableHash label="影像 IPFS CID" value={imageUpload.ipfsCid} />
                <CopyableHash label="影像 SHA-256" value={imageUpload.sha256} />
              </div>
            </>
          )}

          <div className="cds-field" style={{ marginBottom: 16 }}>
            <label className="cds-label">三维扫描模型文件</label>
            <input
              ref={modelInputRef}
              type="file"
              style={{ display: 'none' }}
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) void handleUpload(file, 'model');
              }}
            />
            <div className="cds-dropzone" onClick={() => modelInputRef.current?.click()}>
              <span style={{ fontSize: 13 }}>
                {modelUpload ? modelUpload.fileName : '选择三维扫描文件上传至 IPFS'}
              </span>
              <span className="cds-btn cds-btn-sm">
                <FileUp size={14} />
                <span>{uploadingModel ? '上传中' : '选择文件'}</span>
              </span>
            </div>
          </div>

          {modelUpload && (
            <div className="cds-hash-panel">
              <CopyableHash label="模型 IPFS CID" value={modelUpload.ipfsCid} />
              <CopyableHash label="模型 SHA-256" value={modelUpload.sha256} />
            </div>
          )}
        </div>
      </form>
    </div>
  );
}
