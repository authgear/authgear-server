import React, { useCallback, useEffect, useRef, useState } from "react";
import cn from "classnames";
import styles from "./CardTable.module.css";

export type CardTableLayout = "list" | "embedded";

export interface CardTableProps {
  className?: string;
  children?: React.ReactNode;
  layout?: CardTableLayout;
  maxHeight?: string;
  stickyHeader?: boolean;
  stickyFirstColumn?: boolean;
  compact?: boolean;
  scrollResetKey?: string | number;
}

interface ScrollEdges {
  top: boolean;
  bottom: boolean;
  left: boolean;
  right: boolean;
  headerHeight: number;
  firstColWidth: number;
  scrollbarRight: number;
  scrollbarBottom: number;
}

const INITIAL_EDGES: ScrollEdges = {
  top: false,
  bottom: false,
  left: false,
  right: false,
  headerHeight: 0,
  firstColWidth: 0,
  scrollbarRight: 0,
  scrollbarBottom: 0,
};

function CardTableRoot({
  className,
  children,
  layout = "embedded",
  maxHeight,
  stickyHeader = true,
  stickyFirstColumn = false,
  compact = true,
  scrollResetKey,
}: CardTableProps): React.ReactElement {
  const scrollRef = useRef<HTMLDivElement>(null);
  const tableRef = useRef<HTMLDivElement>(null);
  const [edges, setEdges] = useState<ScrollEdges>(INITIAL_EDGES);

  const updateEdges = useCallback(() => {
    const el = scrollRef.current;
    if (el == null) {
      return;
    }
    const {
      scrollTop,
      scrollLeft,
      scrollHeight,
      scrollWidth,
      clientHeight,
      clientWidth,
      offsetHeight,
      offsetWidth,
    } = el;

    const headerEl = el.querySelector<HTMLElement>("[data-card-table-header]");
    const headerHeight =
      stickyHeader && headerEl != null ? headerEl.offsetHeight : 0;
    const firstCellEl =
      stickyFirstColumn && headerEl != null
        ? (headerEl.firstElementChild as HTMLElement | null)
        : null;
    const firstColWidth = firstCellEl != null ? firstCellEl.offsetWidth : 0;

    const next: ScrollEdges = {
      top: scrollTop > 1,
      bottom: scrollTop + clientHeight < scrollHeight - 1,
      left: scrollLeft > 1,
      right: scrollLeft + clientWidth < scrollWidth - 1,
      headerHeight,
      firstColWidth,
      scrollbarRight: Math.max(0, offsetWidth - clientWidth),
      scrollbarBottom: Math.max(0, offsetHeight - clientHeight),
    };

    setEdges((prev) => {
      if (
        prev.top === next.top &&
        prev.bottom === next.bottom &&
        prev.left === next.left &&
        prev.right === next.right &&
        prev.headerHeight === next.headerHeight &&
        prev.firstColWidth === next.firstColWidth &&
        prev.scrollbarRight === next.scrollbarRight &&
        prev.scrollbarBottom === next.scrollbarBottom
      ) {
        return prev;
      }
      return next;
    });
  }, [stickyHeader, stickyFirstColumn]);

  useEffect(() => {
    updateEdges();
    const scrollEl = scrollRef.current;
    const tableEl = tableRef.current;
    if (scrollEl == null || typeof ResizeObserver === "undefined") {
      return;
    }
    const observer = new ResizeObserver(() => {
      updateEdges();
    });
    observer.observe(scrollEl);
    if (tableEl != null) {
      observer.observe(tableEl);
    }
    return () => {
      observer.disconnect();
    };
    // Rows changing resize the table, which the observer already reports.
  }, [updateEdges]);

  useEffect(() => {
    if (scrollResetKey !== undefined && scrollRef.current != null) {
      scrollRef.current.scrollTop = 0;
      updateEdges();
    }
  }, [scrollResetKey, updateEdges]);

  const frameStyle = {
    ...(maxHeight != null ? { maxHeight } : undefined),
    "--ct-header-height": `${edges.headerHeight}px`,
    "--ct-first-col-width": `${edges.firstColWidth}px`,
    "--ct-sb-right": `${edges.scrollbarRight}px`,
    "--ct-sb-bottom": `${edges.scrollbarBottom}px`,
  } as React.CSSProperties;

  return (
    <div
      className={cn(
        styles.frame,
        layout === "list" ? styles.layoutList : styles.layoutEmbedded,
        compact && styles.compact,
        stickyHeader && styles.stickyHeader,
        stickyFirstColumn && styles.stickyFirstColumn,
        className
      )}
      style={frameStyle}
      data-scrolled-left={edges.left ? "true" : undefined}
    >
      <div
        ref={scrollRef}
        className={styles.scrollViewport}
        onScroll={updateEdges}
      >
        <div ref={tableRef} className={styles.table}>
          {children}
        </div>
      </div>
      <div
        className={cn(styles.fadeTop, edges.top && styles.fadeVisible)}
        aria-hidden={true}
      />
      <div
        className={cn(styles.fadeBottom, edges.bottom && styles.fadeVisible)}
        aria-hidden={true}
      />
      <div
        className={cn(styles.fadeRight, edges.right && styles.fadeVisible)}
        aria-hidden={true}
      />
    </div>
  );
}

export interface CardTableHeaderProps {
  className?: string;
  children?: React.ReactNode;
}

function CardTableHeader({
  className,
  children,
}: CardTableHeaderProps): React.ReactElement {
  return (
    <div className={cn(styles.header, className)} data-card-table-header="true">
      {children}
    </div>
  );
}

export interface CardTableRowProps
  extends React.HTMLAttributes<HTMLDivElement> {
  clickable?: boolean;
}

function CardTableRow({
  className,
  children,
  clickable,
  onClick,
  ...rest
}: CardTableRowProps): React.ReactElement {
  const isClickable = clickable ?? onClick != null;
  return (
    <div
      className={cn(styles.row, isClickable && styles.rowClickable, className)}
      onClick={onClick}
      {...rest}
    >
      {children}
    </div>
  );
}

export interface CardTableCellProps
  extends React.HTMLAttributes<HTMLDivElement> {}

function CardTableHeaderCell({
  className,
  children,
  ...rest
}: CardTableCellProps): React.ReactElement {
  return (
    <div className={cn(styles.headerCell, className)} {...rest}>
      {children}
    </div>
  );
}

function CardTableCell({
  className,
  children,
  ...rest
}: CardTableCellProps): React.ReactElement {
  return (
    <div className={cn(styles.cell, className)} {...rest}>
      {children}
    </div>
  );
}

export const CardTable = Object.assign(CardTableRoot, {
  Header: CardTableHeader,
  HeaderCell: CardTableHeaderCell,
  Row: CardTableRow,
  Cell: CardTableCell,
});
