import { useEffect, useState } from 'react';
import {
  ArrowRightLeft,
  Blocks,
  Box,
  FileCheck2,
  FilePlus2,
  LayoutGrid,
  ShieldCheck,
} from 'lucide-react';
import { api } from './api/client';
import { AppraisePage } from './pages/AppraisePage';
import { ExplorerPage } from './pages/ExplorerPage';
import { OverviewPage } from './pages/OverviewPage';
import { RegisterPage } from './pages/RegisterPage';
import { TransferPage } from './pages/TransferPage';
import { VerifyPage } from './pages/VerifyPage';
import type { HealthInfo, NavTab, OrgKey } from './types';

const NAV_ITEMS: { key: NavTab; label: string; icon: typeof LayoutGrid }[] = [
  { key: 'overview', label: '馆藏总览', icon: LayoutGrid },
  { key: 'register', label: '文物登记', icon: FilePlus2 },
  { key: 'appraise', label: '鉴定与隐私', icon: ShieldCheck },
  { key: 'transfer', label: '跨馆流转', icon: ArrowRightLeft },
  { key: 'verify', label: '文件核验', icon: FileCheck2 },
  { key: 'explorer', label: '区块浏览器', icon: Blocks },
];

const ORG_OPTIONS: { key: OrgKey; label: string }[] = [
  { key: 'museumA', label: '广东省博物馆' },
  { key: 'museumB', label: '上海博物馆' },
  { key: 'appraisal', label: '国家文物鉴定中心' },
];

export default function App() {
  const [org, setOrg] = useState<OrgKey>('museumA');
  const [tab, setTab] = useState<NavTab>('overview');
  const [focusRelicId, setFocusRelicId] = useState<string>('');
  const [health, setHealth] = useState<HealthInfo | null>(null);

  useEffect(() => {
    api
      .getHealth(org)
      .then(setHealth)
      .catch(() => setHealth(null));
  }, [org, tab]);

  const handleNavigate = (nextTab: NavTab, relicId?: string) => {
    if (relicId) {
      setFocusRelicId(relicId);
    }
    setTab(nextTab);
  };

  return (
    <div>
      <header className="cds-header">
        <div className="cds-header-inner">
          <div className="cds-header-left">
            <div className="cds-brand">
              <div className="cds-brand-badge">
                <Box size={15} />
              </div>
              <span className="cds-brand-title">社会文物联盟链存证平台</span>
              <span className="cds-brand-divider" />
              <span className="cds-brand-channel">Fabric 2.5</span>
            </div>

            <nav className="cds-nav">
              {NAV_ITEMS.map((item) => {
                const Icon = item.icon;
                return (
                  <button
                    key={item.key}
                    type="button"
                    className={`cds-nav-btn ${tab === item.key ? 'active' : ''}`}
                    onClick={() => setTab(item.key)}
                  >
                    <Icon size={15} />
                    <span>{item.label}</span>
                  </button>
                );
              })}
            </nav>
          </div>

          <div className="cds-org-bar">
            {ORG_OPTIONS.map((opt) => (
              <button
                key={opt.key}
                type="button"
                className={`cds-org-btn ${org === opt.key ? 'active' : ''}`}
                onClick={() => setOrg(opt.key)}
              >
                <span>{opt.label}</span>
              </button>
            ))}
          </div>
        </div>
      </header>

      <main className="cds-main">
        {tab === 'overview' && (
          <OverviewPage
            org={org}
            health={health}
            onNavigate={handleNavigate}
            initialRelicId={focusRelicId}
          />
        )}
        {tab === 'register' && <RegisterPage org={org} onRegistered={handleNavigate} />}
        {tab === 'appraise' && <AppraisePage org={org} initialRelicId={focusRelicId} />}
        {tab === 'transfer' && <TransferPage org={org} initialRelicId={focusRelicId} />}
        {tab === 'verify' && <VerifyPage org={org} />}
        {tab === 'explorer' && <ExplorerPage org={org} />}
      </main>
    </div>
  );
}
