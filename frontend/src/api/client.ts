import type {
  AppraisalPrivateDetail,
  BlockInfo,
  ChainInfo,
  HealthInfo,
  OrgIdentity,
  OrgKey,
  PlatformStats,
  Relic,
  RelicHistoryRecord,
  TransferPrivateAgreement,
  TxBrief,
  TxResponse,
  UploadResult,
  VerifyResult,
} from '../types';

const API_BASE = '/api/v1';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

/** 剥离字符串中的中英文括号及其包裹内容或符号，确保界面零括号 */
export function stripParens(text?: string | null): string {
  if (!text) return '';
  return text
    .replace(/（[^）]*）/g, '')
    .replace(/\([^)]*\)/g, '')
    .replace(/[()（）]/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

export function cleanErrorMessage(raw: string): string {
  const lower = raw.toLowerCase();
  if (
    lower.includes('does not have read access permission') ||
    lower.includes('does not have read access')
  ) {
    return '当前组织无该隐私数据集合访问权限，Fabric Peer 已拒绝返回明文';
  }
  const match = raw.match(/message:"chaincode response 500,\s*([^"]+)"/);
  const extracted = match ? match[1] : raw;
  return stripParens(extracted) || '请求未通过链码校验';
}

export function formatOrgName(mspId?: string, fallbackName?: string): string {
  switch (mspId) {
    case 'MuseumAMSP':
      return '广东省博物馆';
    case 'MuseumBMSP':
      return '上海博物馆';
    case 'AppraisalMSP':
      return '国家文物鉴定中心';
    default:
      return stripParens(fallbackName) || mspId || '未知机构';
  }
}

export function formatStatus(status: string): { label: string; tone: 'green' | 'amber' | 'blue' | 'red' | 'neutral' } {
  switch (status) {
    case 'AUTHENTICATED':
      return { label: '已鉴定真品', tone: 'green' };
    case 'REGISTERED':
      return { label: '待权威鉴定', tone: 'amber' };
    case 'IN_TRANSIT':
      return { label: '跨馆流转中', tone: 'blue' };
    case 'SUSPECTED_FAKE':
      return { label: '鉴定存疑', tone: 'red' };
    default:
      return { label: status, tone: 'neutral' };
  }
}

export function formatAction(action: string): string {
  switch (action) {
    case 'INIT_LEDGER':
      return '初始入链';
    case 'REGISTER':
      return '登记上链';
    case 'APPRAISE':
      return '权威鉴定';
    case 'INITIATE_TRANSFER':
      return '发起流转';
    case 'ACCEPT_TRANSFER':
      return '签收完成';
    case 'CANCEL_TRANSFER':
      return '撤销流转';
    case 'DIRECT_TRANSFER':
      return '直接流转';
    case 'UPDATE_MEDIA':
      return '数字存证';
    default:
      return action;
  }
}

export function formatTime(iso?: string): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

export function shortHash(val?: string, head = 14, tail = 10): string {
  if (!val) return '-';
  if (val.length <= head + tail + 3) return val;
  return `${val.slice(0, head)}...${val.slice(-tail)}`;
}

async function request<T>(
  path: string,
  org: OrgKey,
  options: RequestInit = {}
): Promise<T> {
  const headers = new Headers(options.headers || {});
  headers.set('X-Org', org);
  if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const json = await res.json().catch(() => ({ code: res.status, message: res.statusText }));
  if (!res.ok || json.code !== 0) {
    throw new ApiError(res.status, cleanErrorMessage(json.message || res.statusText));
  }
  return json.data as T;
}

export const api = {
  getHealth: (org: OrgKey) => request<HealthInfo>('/health', org),
  getIdentities: (org: OrgKey) => request<OrgIdentity[]>('/identities', org),
  getStats: (org: OrgKey) => request<PlatformStats>('/stats', org),

  listRelics: (
    org: OrgKey,
    params?: { status?: string; ownerMsp?: string; category?: string; keyword?: string }
  ) => {
    const sp = new URLSearchParams();
    if (params?.status) sp.set('status', params.status);
    if (params?.ownerMsp) sp.set('ownerMsp', params.ownerMsp);
    if (params?.category) sp.set('category', params.category);
    if (params?.keyword) sp.set('keyword', params.keyword);
    const qs = sp.toString();
    return request<Relic[]>(`/relics${qs ? `?${qs}` : ''}`, org);
  },

  getRelic: (org: OrgKey, id: string) => request<Relic>(`/relics/${encodeURIComponent(id)}`, org),

  getRelicHistory: (org: OrgKey, id: string) =>
    request<RelicHistoryRecord[]>(`/relics/${encodeURIComponent(id)}/history`, org),

  registerRelic: (
    org: OrgKey,
    payload: {
      relicId: string;
      name: string;
      era: string;
      category: string;
      material: string;
      dimensions: string;
      description: string;
      imageHash: string;
      imageCid: string;
      model3dHash: string;
      model3dCid: string;
    }
  ) =>
    request<TxResponse<Relic>>('/relics', org, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  appraiseRelic: (
    org: OrgKey,
    id: string,
    payload: {
      expertName: string;
      expertCertNo: string;
      result: string;
      grade: string;
      estimatedEra: string;
      conclusion: string;
      reportHash: string;
      reportCid: string;
      privateDetail?: {
        internalValuation: string;
        labTestMethod: string;
        rawSpectrumHash: string;
        confidentialNotes: string;
      };
    }
  ) =>
    request<TxResponse<Relic>>(`/relics/${encodeURIComponent(id)}/appraise`, org, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  initiateTransfer: (
    org: OrgKey,
    id: string,
    payload: {
      toOrgMsp: string;
      purpose: string;
      remark: string;
      privateAgreement?: {
        insuranceValue: string;
        escortCompany: string;
        agreementHash: string;
        confidentialTerms: string;
      };
    }
  ) =>
    request<TxResponse<Relic>>(`/relics/${encodeURIComponent(id)}/transfer/initiate`, org, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  acceptTransfer: (org: OrgKey, id: string, receiveRemark: string) =>
    request<TxResponse<Relic>>(`/relics/${encodeURIComponent(id)}/transfer/accept`, org, {
      method: 'POST',
      body: JSON.stringify({ receiveRemark }),
    }),

  cancelTransfer: (org: OrgKey, id: string, reason: string) =>
    request<TxResponse<Relic>>(`/relics/${encodeURIComponent(id)}/transfer/cancel`, org, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),

  directTransfer: (
    org: OrgKey,
    id: string,
    payload: { toOrgMsp: string; purpose: string; remark: string }
  ) =>
    request<TxResponse<Relic>>(`/relics/${encodeURIComponent(id)}/transfer/direct`, org, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  readAppraisalPrivate: (org: OrgKey, id: string) =>
    request<AppraisalPrivateDetail>(`/relics/${encodeURIComponent(id)}/private/appraisal`, org),

  readTransferPrivate: (org: OrgKey, id: string) =>
    request<TransferPrivateAgreement>(`/relics/${encodeURIComponent(id)}/private/transfer`, org),

  uploadFile: (org: OrgKey, file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    return request<UploadResult>('/files/upload', org, {
      method: 'POST',
      body: fd,
    });
  },

  verifyFile: (org: OrgKey, relicId: string, file: File, field = 'any') => {
    const fd = new FormData();
    fd.append('relicId', relicId);
    fd.append('field', field);
    fd.append('file', file);
    return request<VerifyResult>('/files/verify', org, {
      method: 'POST',
      body: fd,
    });
  },

  getChainInfo: (org: OrgKey) => request<ChainInfo>('/blockchain/info', org),
  getBlocks: (org: OrgKey, limit = 12) => request<BlockInfo[]>(`/blockchain/blocks?limit=${limit}`, org),
  getTx: (org: OrgKey, txId: string) =>
    request<TxBrief>(`/blockchain/tx/${encodeURIComponent(txId)}`, org),
};
