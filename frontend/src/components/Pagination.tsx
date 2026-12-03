import { ChevronDown, ChevronLeft, ChevronRight } from 'lucide-react';

interface PaginationProps {
  total: number;
  page: number;
  pageSize: number;
  pageSizeOptions?: number[];
  onPageChange: (page: number) => void;
  onPageSizeChange?: (size: number) => void;
}

export function Pagination({
  total,
  page,
  pageSize,
  pageSizeOptions = [5, 8, 12, 20],
  onPageChange,
  onPageSizeChange,
}: PaginationProps) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);
  const start = total === 0 ? 0 : (safePage - 1) * pageSize + 1;
  const end = Math.min(total, safePage * pageSize);

  return (
    <div className="cds-pagination">
      <div className="cds-pagination-inner">
        <div className="cds-pagination-left">
          {onPageSizeChange && (
            <div className="cds-pagination-size">
              <span className="cds-pagination-text">每页</span>
              <div className="cds-size-select-wrap">
                <span className="cds-size-val tabular">{pageSize}</span>
                <ChevronDown size={13} />
                <select
                  className="cds-size-native-select"
                  aria-label="每页显示条数"
                  value={pageSize}
                  onChange={(e) => onPageSizeChange(Number(e.target.value))}
                >
                  {pageSizeOptions.map((opt) => (
                    <option key={opt} value={opt}>
                      {opt}
                    </option>
                  ))}
                </select>
              </div>
            </div>
          )}
          <span className="cds-pagination-text cds-pagination-range tabular">
            第 {start}-{end} 条 / 共 {total} 条
          </span>
        </div>

        <div className="cds-pagination-right">
          <span className="cds-pagination-text cds-pagination-page tabular">
            {safePage} / {totalPages}
          </span>
          <div className="cds-pagination-btns">
            <button
              type="button"
              className="cds-page-btn"
              disabled={safePage <= 1}
              onClick={() => onPageChange(safePage - 1)}
              aria-label="上一页"
            >
              <ChevronLeft size={16} />
            </button>
            <button
              type="button"
              className="cds-page-btn"
              disabled={safePage >= totalPages}
              onClick={() => onPageChange(safePage + 1)}
              aria-label="下一页"
            >
              <ChevronRight size={16} />
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
