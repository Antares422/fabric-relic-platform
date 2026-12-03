export type OrgKey = 'museumA' | 'museumB' | 'appraisal';

export type NavTab =
  | 'overview'
  | 'register'
  | 'appraise'
  | 'transfer'
  | 'verify'
  | 'explorer';

export interface OrgIdentity {
  key: OrgKey;
  mspId: string;
  name: string;
  role: string;
  description: string;
  peerEndpoint: string;
  gatewayPeer: string;
  permissions: string[];
  privateCollections: string[];
}

export interface HealthInfo {
  status: string;
  fabricReady: boolean;
  blockHeight: number;
  channelName: string;
  ipfsReady: boolean;
  ipfsVersion: string;
}

export interface AppraisalRecord {
  appraisalId: string;
  appraiserOrgMsp: string;
  appraiserOrgName: string;
  expertName: string;
  expertCertNo: string;
  result: 'AUTHENTIC' | 'SUSPECTED_FAKE' | 'NEEDS_FURTHER_TEST' | string;
  grade: string;
  estimatedEra: string;
  conclusion: string;
  reportHash: string;
  reportCid: string;
  timestamp: string;
  txId: string;
}

export interface PendingTransfer {
  transferId: string;
  fromOrgMsp: string;
  fromOrgName: string;
  toOrgMsp: string;
  toOrgName: string;
  purpose: string;
  remark: string;
  initiatedAt: string;
  initiatedTxId: string;
}

export interface MediaAttachment {
  fileName: string;
  fileType: string;
  sha256: string;
  ipfsCid: string;
  size: number;
}

export interface Relic {
  docType: string;
  relicId: string;
  name: string;
  era: string;
  category: string;
  material: string;
  dimensions: string;
  description: string;
  originMuseumMsp: string;
  originMuseumName: string;
  currentOwnerMsp: string;
  currentOwnerName: string;
  status: 'REGISTERED' | 'AUTHENTICATED' | 'SUSPECTED_FAKE' | 'IN_TRANSIT' | string;
  imageHash: string;
  imageCid: string;
  model3dHash: string;
  model3dCid: string;
  attachments: MediaAttachment[];
  appraisals: AppraisalRecord[];
  pendingTransfer?: PendingTransfer;
  transferCount: number;
  lastAction: string;
  lastActorMsp: string;
  lastActorName: string;
  lastActionRemark: string;
  createdAt: string;
  updatedAt: string;
  lastTxId: string;
}

export interface RelicHistoryRecord {
  txId: string;
  timestamp: string;
  isDelete: boolean;
  record?: Relic;
}

export interface PlatformStats {
  totalRelics: number;
  byStatus: Record<string, number>;
  byOwner: Record<string, number>;
  byCategory: Record<string, number>;
  totalAppraisals: number;
  totalTransfers: number;
}

export interface AppraisalPrivateDetail {
  relicId: string;
  internalValuation: string;
  labTestMethod: string;
  rawSpectrumHash: string;
  confidentialNotes: string;
  recordedByMsp: string;
  updatedAt: string;
  txId: string;
}

export interface TransferPrivateAgreement {
  relicId: string;
  transferId: string;
  insuranceValue: string;
  escortCompany: string;
  agreementHash: string;
  confidentialTerms: string;
  recordedByMsp: string;
  updatedAt: string;
  txId: string;
}

export interface UploadResult {
  fileName: string;
  size: number;
  contentType: string;
  sha256: string;
  ipfsCid: string;
  storageMode: string;
  previewUrl: string;
  gatewayUrl?: string;
}

export interface VerifyResult {
  relicId: string;
  fileName: string;
  computedHash: string;
  onChainImage: string;
  onChainModel: string;
  verified: boolean;
  matchedField: string;
}

export interface ChainInfo {
  channelName: string;
  chaincodeName: string;
  height: number;
  currentBlockHash: string;
  previousBlockHash: string;
  endorsementPolicy: string;
  organizations: OrgIdentity[];
}

export interface TxBrief {
  txId: string;
  channelId: string;
  type: string;
  timestamp: string;
  validationCode: string;
  valid: boolean;
}

export interface BlockInfo {
  number: number;
  dataHash: string;
  previousHash: string;
  txCount: number;
  transactions: TxBrief[];
}

export interface TxResponse<T> {
  relic: T;
  txId: string;
  blockNumber: number;
  privateTxId?: string;
  privateBlockNumber?: number;
}
