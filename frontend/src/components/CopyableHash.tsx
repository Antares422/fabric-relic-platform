import { useState } from 'react';
import { Check, Copy } from 'lucide-react';

interface CopyableHashProps {
  label: string;
  value?: string;
}

export function CopyableHash({ label, value }: CopyableHashProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } catch {
      // ignore clipboard errors in restricted contexts
    }
  };

  return (
    <div className="cds-hash-row">
      <span className="cds-hash-key">{label}</span>
      <span className="cds-hash-val" title={value || ''}>
        {value || '-'}
      </span>
      <button
        type="button"
        className="cds-btn cds-btn-ghost cds-btn-sm"
        disabled={!value}
        onClick={handleCopy}
      >
        {copied ? <Check size={14} /> : <Copy size={14} />}
        <span>{copied ? '已复制' : '复制'}</span>
      </button>
    </div>
  );
}
