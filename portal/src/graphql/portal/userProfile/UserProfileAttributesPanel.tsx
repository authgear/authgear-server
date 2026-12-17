import React, {
  ComponentType,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import cn from "classnames";
import { Code } from "@radix-ui/themes";
import {
  CheckIcon,
  ChevronDownIcon,
  Cross2Icon,
  DragHandleDots2Icon,
  EyeNoneIcon,
  GearIcon,
  GlobeIcon,
  InfoCircledIcon,
  InputIcon,
  LockClosedIcon,
  MagnifyingGlassIcon,
  MixerHorizontalIcon,
  Pencil1Icon,
  PlusIcon,
  QuestionMarkCircledIcon,
  ReaderIcon,
} from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../../intl";
import { PrimaryButton } from "../../../components/v2/Button/PrimaryButton/PrimaryButton";
import { SecondaryButton } from "../../../components/v2/Button/SecondaryButton/SecondaryButton";
import { Tooltip } from "../../../components/v2/Tooltip/Tooltip";
import {
  AccessControlLevelString,
  CustomAttributesAttributeConfig,
  UserProfileAttributesAccessControl,
} from "../../../types";
import { parseJSONPointer } from "../../../util/jsonpointer";
import {
  ALL_HIDDEN_ACCESS,
  DEFAULT_FILTER_GROUPS,
  LEVEL_LABEL_ID,
  PROFILE_GROUPS,
  ProfileGroupId,
  REQUIRED_POINTERS,
  ROLE_LABEL_ID,
  ROLES,
  STANDARD_ATTRIBUTES,
  STANDARD_SECTIONS,
  StandardAttributeDescriptor,
  UserProfileRole,
  applyAccess,
  isAllFilterGroups,
  isAllHidden,
  isDefaultFilterGroups,
  profileGroupFor,
  sameAccess,
} from "./model";
import styles from "./UserProfileAttributesPanel.module.css";

type IconComponent = ComponentType<{
  width?: string | number;
  height?: string | number;
}>;

const GROUP_ICON: Record<ProfileGroupId, IconComponent> = {
  full: GlobeIcon,
  "admin-controlled": GearIcon,
  internal: ReaderIcon,
  protected: LockClosedIcon,
  hidden: EyeNoneIcon,
  custom: MixerHorizontalIcon,
};

export function GroupGlyph({ id }: { id: ProfileGroupId }): React.ReactElement {
  const Glyph = GROUP_ICON[id];
  return <Glyph width={15} height={15} />;
}

export function levelToneClass(level: AccessControlLevelString): string {
  if (level === "readwrite") return styles.levelEdit;
  if (level === "readonly") return styles.levelView;
  return styles.levelNone;
}

interface RowItem {
  id: string;
  name: string;
  description?: string;
  claim: string;
  standard?: StandardAttributeDescriptor;
  custom?: CustomAttributesAttributeConfig;
}

function getPortalContainer(): HTMLElement {
  return document.querySelector<HTMLElement>(".radix-themes") ?? document.body;
}

function useAnchor(
  open: boolean,
  onClose: () => void,
  align: "start" | "end" = "start",
  minWidth = 0,
  lockWidth = false
) {
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const ignoreRef = useRef<HTMLDivElement>(null);
  const sideRef = useRef<"below" | "above" | null>(null);
  const onCloseRef = useRef(onClose);
  useEffect(() => {
    onCloseRef.current = onClose;
  }, [onClose]);
  const [pos, setPos] = useState({
    top: 0,
    left: 0,
    width: 0,
    maxHeight: 360,
  });

  useLayoutEffect(() => {
    if (!open) {
      sideRef.current = null;
      return;
    }
    const place = () => {
      const button = buttonRef.current;
      const menu = menuRef.current;
      if (!button) return;
      const rect = button.getBoundingClientRect();
      const contentHeight = menu?.scrollHeight ?? 240;
      const margin = 8;
      const viewportWidth =
        document.documentElement.clientWidth || window.innerWidth;
      const viewportHeight =
        document.documentElement.clientHeight || window.innerHeight;
      const available = Math.max(160, viewportWidth - margin * 2);
      const preferred = lockWidth ? rect.width : Math.max(rect.width, minWidth);
      const width = Math.min(preferred, available);
      let left = align !== "end" ? rect.left : rect.right - width;
      if (left + width > viewportWidth - margin) {
        left = viewportWidth - margin - width;
      }
      left = Math.max(margin, left);

      const topMargin = 56;
      const bottomMargin = 8;
      const gap = 4;
      const spaceBelow = viewportHeight - rect.bottom - bottomMargin - gap;
      const spaceAbove = rect.top - topMargin - gap;
      const totalAvailableHeight = Math.max(
        160,
        viewportHeight - topMargin - bottomMargin
      );

      if (sideRef.current == null) {
        if (contentHeight <= spaceBelow) {
          sideRef.current = "below";
        } else if (contentHeight <= spaceAbove) {
          sideRef.current = "above";
        } else {
          sideRef.current = spaceBelow >= spaceAbove ? "below" : "above";
        }
      }

      const maxHeight = Math.round(totalAvailableHeight);
      const visible = Math.min(contentHeight, maxHeight);
      const preferredTop =
        sideRef.current === "below"
          ? rect.bottom + gap
          : rect.top - visible - gap;
      const top = Math.round(
        Math.max(
          topMargin,
          Math.min(preferredTop, viewportHeight - bottomMargin - visible)
        )
      );
      setPos((current) =>
        current.top === top &&
        current.left === Math.round(left) &&
        current.width === Math.round(width) &&
        current.maxHeight === maxHeight
          ? current
          : { top, left: Math.round(left), width: Math.round(width), maxHeight }
      );
    };
    place();
    const menu = menuRef.current;
    const observer = menu ? new ResizeObserver(place) : null;
    if (menu && observer) observer.observe(menu);
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onCloseRef.current();
    };
    const onPointer = (event: MouseEvent) => {
      const target = event.target as Node;
      if (
        buttonRef.current?.contains(target) ||
        menuRef.current?.contains(target) ||
        ignoreRef.current?.contains(target)
      ) {
        return;
      }
      onCloseRef.current();
    };
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    document.addEventListener("mousedown", onPointer);
    window.addEventListener("keydown", onKey);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
      document.removeEventListener("mousedown", onPointer);
      window.removeEventListener("keydown", onKey);
    };
  }, [open, align, minWidth, lockWidth]);

  return { buttonRef, menuRef, ignoreRef, pos };
}

export interface UserProfileAttributesPanelProps {
  activeTab: "standard" | "custom";
  onTabChange: (tab: "standard" | "custom") => void;
  selectedId: string;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  savedStandardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  savedCustomAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
  onFilterGroupsChange: (next: ProfileGroupId[]) => void;
  onChangeAccess: (
    id: string,
    isCustom: boolean,
    next: UserProfileAttributesAccessControl
  ) => void;
  onReorderCustom: (fromId: string, toId: string) => void;
  onAddCustom: () => void;
  onManageValidation: () => void;
  onEditCustomAttributes: () => void;
}

export function UserProfileAttributesPanel(
  props: UserProfileAttributesPanelProps
): React.ReactElement {
  const {
    activeTab,
    onTabChange,
    selectedId,
    onSelect,
    standardAccess,
    savedStandardAccess,
    customAttributes,
    savedCustomAttributes,
    filterGroups: filter,
    onFilterGroupsChange: setFilter,
    onChangeAccess,
    onReorderCustom,
    onAddCustom,
    onManageValidation,
    onEditCustomAttributes,
  } = props;

  const { renderToString } = useContext(Context);
  const [query, setQuery] = useState("");
  const [filterOpen, setFilterOpen] = useState(false);
  const [dragId, setDragId] = useState<string | null>(null);
  const [overId, setOverId] = useState<string | null>(null);
  const [hiddenFeedback, setHiddenFeedback] = useState<{
    categoryId: string;
    attrName: string;
    hadHiddenBefore: boolean;
    seq: number;
  } | null>(null);
  const feedbackTimer = useRef<number | null>(null);
  const feedbackSeq = useRef(0);

  useEffect(() => {
    return () => {
      if (feedbackTimer.current !== null) {
        window.clearTimeout(feedbackTimer.current);
      }
    };
  }, []);

  const triggerHiddenFeedback = (
    categoryId: string,
    attrName: string,
    hadHiddenBefore: boolean
  ) => {
    if (feedbackTimer.current !== null) {
      window.clearTimeout(feedbackTimer.current);
    }
    feedbackSeq.current += 1;
    setHiddenFeedback({
      categoryId,
      attrName,
      hadHiddenBefore,
      seq: feedbackSeq.current,
    });
    feedbackTimer.current = window.setTimeout(() => {
      feedbackTimer.current = null;
      setHiddenFeedback(null);
    }, 2100);
  };

  useEffect(() => {
    if (!selectedId) return;
    document
      .querySelector(`[data-up-row="${CSS.escape(selectedId)}"]`)
      ?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [selectedId, activeTab]);

  const savedCustomById = new Map(
    savedCustomAttributes.map((attr, index) => [attr.id, { attr, index }])
  );
  const customIndexById = new Map(
    customAttributes.map((attr, index) => [attr.id, index])
  );

  const getAccess = (row: RowItem): UserProfileAttributesAccessControl => {
    if (row.custom) {
      return row.custom.access_control;
    }
    return standardAccess[row.id] ?? ALL_HIDDEN_ACCESS;
  };

  const getSavedAccess = (row: RowItem): UserProfileAttributesAccessControl => {
    if (row.custom) {
      return (
        savedCustomById.get(row.id)?.attr.access_control ?? ALL_HIDDEN_ACCESS
      );
    }
    return savedStandardAccess[row.id] ?? ALL_HIDDEN_ACCESS;
  };

  const isRowChanged = (row: RowItem): boolean => {
    if (!sameAccess(getAccess(row), getSavedAccess(row))) return true;
    if (row.custom) {
      return customIndexById.get(row.id) !== savedCustomById.get(row.id)?.index;
    }
    return false;
  };

  const hasFilter = Boolean(query.trim()) || !isDefaultFilterGroups(filter);
  const hiddenCollapsed =
    !query.trim() && filter.length > 0 && !filter.includes("hidden");
  const isRowHidden = (row: RowItem): boolean =>
    !REQUIRED_POINTERS.has(row.id) && isAllHidden(getAccess(row));

  const matchesRow = (row: RowItem): boolean => {
    const needle = query.trim().toLowerCase();
    if (needle) {
      const text = `${row.name} ${row.claim} ${
        row.description ?? ""
      }`.toLowerCase();
      if (!text.includes(needle)) return false;
    }
    if (filter.length === 0) {
      return true;
    }
    return filter.includes(profileGroupFor(getAccess(row)));
  };

  const standardSections = STANDARD_SECTIONS.map((section) => {
    const allRows: RowItem[] = STANDARD_ATTRIBUTES.filter(
      (item) => item.section === section.id
    ).map((item) => ({
      id: item.pointer,
      name: renderToString(item.nameId),
      description: renderToString(item.descriptionId, {
        externalLink: (chunks: string) => chunks,
      }),
      claim: item.claim,
      standard: item,
    }));
    return {
      id: section.id,
      label: renderToString(section.labelId),
      rows: allRows.filter(matchesRow),
      hiddenItems: allRows.filter(isRowHidden).map((row) => ({
        id: row.id,
        name: row.name,
        changed: isRowChanged(row),
      })),
    };
  });

  const orderedStandardSections = [
    ...standardSections.filter(
      (group) =>
        group.rows.length > 0 ||
        (!hasFilter &&
          group.hiddenItems.length > 0 &&
          group.hiddenItems.some((item) => item.changed))
    ),
    ...standardSections.filter(
      (group) =>
        !hasFilter &&
        group.rows.length === 0 &&
        group.hiddenItems.length > 0 &&
        !group.hiddenItems.some((item) => item.changed)
    ),
  ];

  const allCustomRows: RowItem[] = customAttributes.map((attr) => {
    const fieldName = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
    return {
      id: attr.id,
      name: fieldName,
      claim: fieldName,
      custom: attr,
    };
  });

  const customRows = allCustomRows.filter(matchesRow);
  const hiddenCustomItems = allCustomRows.filter(isRowHidden).map((row) => ({
    id: row.id,
    name: row.name,
    changed: isRowChanged(row),
  }));

  const handleRowAccessChange = (
    row: RowItem,
    next: UserProfileAttributesAccessControl
  ) => {
    const hiding = !REQUIRED_POINTERS.has(row.id) && isAllHidden(next);
    if (hiding && hiddenCollapsed) {
      const categoryId = row.custom ? "custom" : row.standard?.section ?? "";
      const hadHiddenBefore = row.custom
        ? hiddenCustomItems.length > 0
        : (standardSections.find((s) => s.id === categoryId)?.hiddenItems
            .length ?? 0) > 0;
      triggerHiddenFeedback(categoryId, row.name, hadHiddenBefore);
    }
    onChangeAccess(row.id, Boolean(row.custom), next);
  };

  return (
    <section
      className={styles.root}
      aria-label={renderToString("UserProfile.list.aria-label")}
    >
      <div className={styles.tabbar}>
        <div className={styles.tabs} role="tablist">
          <button
            type="button"
            role="tab"
            className={styles.tab}
            aria-selected={activeTab === "standard"}
            onClick={() => onTabChange("standard")}
          >
            <FormattedMessage id="ScreenNav.standard-attributes" />
          </button>
          <button
            type="button"
            role="tab"
            className={styles.tab}
            aria-selected={activeTab === "custom"}
            onClick={() => onTabChange("custom")}
          >
            <FormattedMessage id="ScreenNav.custom-attributes" />
            <span className={styles.tabCount}>{allCustomRows.length}</span>
          </button>
        </div>
      </div>

      <div className={styles.toolbar}>
        <label className={styles.search}>
          <MagnifyingGlassIcon width={15} height={15} />
          <input
            value={query}
            placeholder={renderToString(
              "StandardAttributesConfigurationScreen.search.placeholder"
            )}
            aria-label={renderToString(
              "StandardAttributesConfigurationScreen.search.placeholder"
            )}
            onChange={(event) => setQuery(event.target.value)}
          />
        </label>
        <AttributeFilter
          open={filterOpen}
          groups={filter}
          onToggle={() => setFilterOpen((current) => !current)}
          onClose={() => setFilterOpen(false)}
          onGroups={setFilter}
        />
        {activeTab === "custom" && customAttributes.length > 0 ? (
          <div className={styles.toolbarActions}>
            <PrimaryButton
              size="2"
              onClick={onAddCustom}
              text={
                <span className="inline-flex items-center gap-1.5">
                  <PlusIcon width={15} height={15} />
                  <FormattedMessage id="CustomAttributesConfigurationScreen.label.add-new-attribute" />
                </span>
              }
            />
          </div>
        ) : null}
      </div>

      <div className={styles.listFrame}>
        {activeTab === "standard" ? (
          <div className={styles.tableHeader}>
            <span className={styles.tableHeaderTitle}>
              <FormattedMessage id="ScreenNav.standard-attributes" />
            </span>
            <div className={styles.tableHeaderRight}>
              <button
                type="button"
                className={styles.footerLinkButton}
                onClick={onManageValidation}
              >
                <InputIcon width={14} height={14} aria-hidden="true" />
                <FormattedMessage id="UserProfile.footer.manage-validation" />
              </button>
            </div>
          </div>
        ) : customAttributes.length > 0 ? (
          <div className={styles.tableHeader}>
            <span className={styles.tableHeaderTitle}>
              <FormattedMessage id="ScreenNav.custom-attributes" />
            </span>
            <div className={styles.tableHeaderRight}>
              {hiddenCollapsed && hiddenCustomItems.length > 0 ? (
                <HiddenSummary
                  items={hiddenCustomItems}
                  allHidden={customRows.length === 0}
                  feedback={
                    hiddenFeedback?.categoryId === "custom"
                      ? hiddenFeedback
                      : null
                  }
                />
              ) : null}
              <button
                type="button"
                className={styles.footerLinkButton}
                onClick={onEditCustomAttributes}
              >
                <Pencil1Icon width={14} height={14} aria-hidden="true" />
                <FormattedMessage id="UserProfile.footer.edit-custom-attributes" />
              </button>
            </div>
          </div>
        ) : null}
        <div className={styles.scroll}>
          {activeTab === "standard" ? (
            <>
              {orderedStandardSections.map((group) => {
                const allHiddenInGroup =
                  !hasFilter &&
                  group.rows.length === 0 &&
                  group.hiddenItems.length > 0;
                return (
                  <div key={group.id}>
                    <div className={styles.catHead}>
                      <span>{group.label}</span>
                      {hiddenCollapsed && group.hiddenItems.length > 0 ? (
                        <HiddenSummary
                          items={group.hiddenItems}
                          allHidden={allHiddenInGroup}
                          feedback={
                            hiddenFeedback?.categoryId === group.id
                              ? hiddenFeedback
                              : null
                          }
                        />
                      ) : null}
                    </div>
                    {group.rows.map((row) => (
                      <AttributeRow
                        key={row.id}
                        row={row}
                        selected={row.id === selectedId}
                        access={getAccess(row)}
                        changed={isRowChanged(row)}
                        onSelect={() => onSelect(row.id)}
                        onAccess={(next) => handleRowAccessChange(row, next)}
                      />
                    ))}
                  </div>
                );
              })}
              {orderedStandardSections.length === 0 ? (
                <p className={styles.emptySearch}>
                  <FormattedMessage id="UserProfile.empty.search" />
                </p>
              ) : null}
            </>
          ) : customAttributes.length === 0 ? (
            <div className={styles.emptyCustom}>
              <div className={styles.emptyIconBox} aria-hidden="true">
                <svg
                  width="24"
                  height="24"
                  viewBox="0 0 24 24"
                  fill="none"
                  xmlns="http://www.w3.org/2000/svg"
                >
                  <rect
                    x="9"
                    y="1"
                    width="6"
                    height="5"
                    rx="1"
                    fill="currentColor"
                    opacity="0.4"
                  />
                  <rect
                    x="11"
                    y="4"
                    width="2"
                    height="3"
                    fill="currentColor"
                    opacity="0.4"
                  />
                  <rect
                    x="2"
                    y="5"
                    width="20"
                    height="16"
                    rx="2"
                    fill="currentColor"
                    opacity="0.15"
                  />
                  <rect
                    x="2"
                    y="5"
                    width="20"
                    height="16"
                    rx="2"
                    stroke="currentColor"
                    strokeWidth="1.5"
                  />
                  <circle
                    cx="8"
                    cy="12"
                    r="2.5"
                    fill="currentColor"
                    opacity="0.6"
                  />
                  <line
                    x1="12.5"
                    y1="10.5"
                    x2="18"
                    y2="10.5"
                    stroke="currentColor"
                    strokeWidth="1.5"
                    strokeLinecap="round"
                  />
                  <line
                    x1="12.5"
                    y1="13.5"
                    x2="18"
                    y2="13.5"
                    stroke="currentColor"
                    strokeWidth="1.5"
                    strokeLinecap="round"
                  />
                </svg>
              </div>
              <div className={styles.emptyText}>
                <div
                  role="heading"
                  aria-level={3}
                  className={styles.emptyHeading}
                >
                  <FormattedMessage id="CustomAttributesConfigurationScreen.empty-heading" />
                </div>
                <p>
                  <FormattedMessage id="CustomAttributesConfigurationScreen.empty-description" />
                </p>
              </div>
              <PrimaryButton
                size="2"
                onClick={onAddCustom}
                text={
                  <span className="inline-flex items-center gap-1.5">
                    <PlusIcon width={15} height={15} />
                    <FormattedMessage id="CustomAttributesConfigurationScreen.label.create-custom-attributes" />
                  </span>
                }
              />
            </div>
          ) : customRows.length === 0 &&
            (hasFilter || hiddenCustomItems.length === 0) ? (
            <p className={styles.emptySearch}>
              <FormattedMessage id="UserProfile.empty.custom-search" />
            </p>
          ) : (
            <div>
              {customRows.map((row) => (
                <AttributeRow
                  key={row.id}
                  row={row}
                  selected={row.id === selectedId}
                  access={getAccess(row)}
                  changed={isRowChanged(row)}
                  reorderable={!hasFilter}
                  onSelect={() => onSelect(row.id)}
                  onAccess={(next) => handleRowAccessChange(row, next)}
                  dragging={dragId === row.id}
                  dropTarget={Boolean(overId === row.id && dragId !== row.id)}
                  onDragStart={() => setDragId(row.id)}
                  onDragEnd={() => {
                    setDragId(null);
                    setOverId(null);
                  }}
                  onDragOver={() => {
                    if (dragId && overId !== row.id) setOverId(row.id);
                  }}
                  onDrop={() => {
                    if (dragId && dragId !== row.id) {
                      onReorderCustom(dragId, row.id);
                    }
                    setDragId(null);
                    setOverId(null);
                  }}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </section>
  );
}

function HiddenSummary({
  items,
  allHidden,
  feedback,
}: {
  items: { id: string; name: string; changed: boolean }[];
  allHidden: boolean;
  feedback: {
    attrName: string;
    hadHiddenBefore: boolean;
    seq: number;
  } | null;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const textRef = useRef<HTMLSpanElement>(null);
  const [shownCount, setShownCount] = useState(items.length);
  const key = items.map((item) => item.name).join("\u0000");
  const [prevKey, setPrevKey] = useState(key);
  const [prevAllHidden, setPrevAllHidden] = useState(allHidden);
  if (prevKey !== key || prevAllHidden !== allHidden) {
    setPrevKey(key);
    setPrevAllHidden(allHidden);
    setShownCount(items.length);
  }

  useLayoutEffect(() => {
    if (allHidden) return;
    const el = textRef.current;
    if (!el) return;
    if (shownCount > 1 && el.scrollWidth > el.clientWidth + 4) {
      setShownCount((current) => Math.max(1, current - 1));
    }
  }, [shownCount, key, allHidden]);

  useEffect(() => {
    if (allHidden) return;
    const el = textRef.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const target = el.parentElement?.parentElement ?? el;
    const observer = new ResizeObserver(() => {
      setShownCount(items.length);
    });
    observer.observe(target);
    return () => observer.disconnect();
  }, [key, allHidden, items.length]);

  const rest = items.length - shownCount;
  const visibleItems = items.slice(0, shownCount);
  const anyChanged = items.some((item) => item.changed);

  return (
    <span
      key={feedback ? `fb-${feedback.seq}` : "idle"}
      className={cn(
        styles.hiddenSummary,
        feedback && styles.hiddenSummaryFlashing,
        feedback && !feedback.hadHiddenBefore && styles.hiddenSummaryEntering
      )}
    >
      <EyeNoneIcon width={14} height={14} aria-hidden="true" />
      <span ref={textRef}>
        {allHidden ? (
          <span className={styles.hiddenItem}>
            {anyChanged ? (
              <span
                className={styles.changedDot}
                aria-label={renderToString("UserProfile.unsaved-dot.aria")}
              />
            ) : null}
            <span
              className={cn(
                styles.hiddenCount,
                feedback && styles.hiddenCountBumping
              )}
            >
              <FormattedMessage id="UserProfile.hidden-summary.all-hidden" />
            </span>
          </span>
        ) : (
          <>
            <span
              className={cn(
                styles.hiddenCount,
                feedback && styles.hiddenCountBumping
              )}
            >
              {items.length}
            </span>
            <FormattedMessage id="UserProfile.hidden-summary.prefix" />
            {visibleItems.map((item, index) => (
              <span key={item.id}>
                {index > 0 ? ", " : null}
                <span className={styles.hiddenItem}>
                  {item.changed ? (
                    <span
                      className={styles.changedDot}
                      aria-label={renderToString(
                        "UserProfile.unsaved-dot.aria"
                      )}
                    />
                  ) : null}
                  {item.name === feedback?.attrName ? (
                    <mark className={styles.hiddenNameHl}>{item.name}</mark>
                  ) : (
                    item.name
                  )}
                </span>
              </span>
            ))}
            {rest > 0 ? (
              <FormattedMessage
                id="UserProfile.hidden-summary.more"
                values={{ count: rest }}
              />
            ) : null}
          </>
        )}
      </span>
      <Tooltip
        content={<FormattedMessage id="UserProfile.hidden-summary.tooltip" />}
      >
        <span
          className={styles.hiddenSummaryHelp}
          tabIndex={0}
          aria-label={renderToString("UserProfile.hidden-summary.tooltip")}
        >
          <QuestionMarkCircledIcon width={14} height={14} aria-hidden="true" />
        </span>
      </Tooltip>
    </span>
  );
}

function AttributeRow({
  row,
  selected,
  access,
  changed,
  reorderable = false,
  onSelect,
  onAccess,
  dragging = false,
  dropTarget = false,
  onDragStart,
  onDragEnd,
  onDragOver,
  onDrop,
}: {
  row: RowItem;
  selected: boolean;
  access: UserProfileAttributesAccessControl;
  changed: boolean;
  reorderable?: boolean;
  onSelect: () => void;
  onAccess: (access: UserProfileAttributesAccessControl) => void;
  dragging?: boolean;
  dropTarget?: boolean;
  onDragStart?: () => void;
  onDragEnd?: () => void;
  onDragOver?: () => void;
  onDrop?: () => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const required = REQUIRED_POINTERS.has(row.id);

  return (
    <div
      data-up-row={row.id}
      className={cn(
        styles.row,
        reorderable && styles.rowReorderable,
        selected && styles.rowSelected,
        dragging && styles.rowDragging,
        dropTarget && styles.rowDropTarget
      )}
      onMouseDown={(event) => {
        if (event.button === 0) onSelect();
      }}
      onClick={onSelect}
      onDragOver={
        reorderable
          ? (event) => {
              event.preventDefault();
              onDragOver?.();
            }
          : undefined
      }
      onDrop={
        reorderable
          ? (event) => {
              event.preventDefault();
              onDrop?.();
            }
          : undefined
      }
    >
      {reorderable ? (
        <span
          className={styles.dragHandle}
          draggable={true}
          role="button"
          tabIndex={0}
          aria-label={renderToString("UserProfile.reorder.aria", {
            name: row.name,
          })}
          onClick={(event) => event.stopPropagation()}
          onDragStart={(event) => {
            event.stopPropagation();
            event.dataTransfer.effectAllowed = "move";
            event.dataTransfer.setData("text/plain", row.id);
            onDragStart?.();
          }}
          onDragEnd={(event) => {
            event.stopPropagation();
            onDragEnd?.();
          }}
        >
          <DragHandleDots2Icon width={16} height={16} />
        </span>
      ) : null}

      <div className={styles.rowCopy}>
        <span className={styles.rowName} title={row.name}>
          {changed ? (
            <span
              className={styles.changedDot}
              aria-label={renderToString("UserProfile.unsaved-dot.aria")}
            />
          ) : null}
          <span className={styles.rowNameText}>{row.name}</span>
          {row.standard != null ? (
            <Code
              size="1"
              variant="soft"
              color="gray"
              className={styles.rowKeyTag}
              title={row.claim}
            >
              {row.claim}
            </Code>
          ) : null}
        </span>
        {row.description ? (
          <span className={styles.rowDesc}>{row.description}</span>
        ) : null}
      </div>

      <GroupMenu access={access} required={required} onApply={onAccess} />
    </div>
  );
}

function GroupMenu({
  access,
  required,
  onApply,
}: {
  access: UserProfileAttributesAccessControl;
  required: boolean;
  onApply: (access: UserProfileAttributesAccessControl) => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const [open, setOpen] = useState(false);
  const [customOpen, setCustomOpen] = useState(false);
  const close = () => {
    setOpen(false);
    setCustomOpen(false);
  };
  const { buttonRef, menuRef, pos } = useAnchor(open, close, "end", 620);
  const groupId = profileGroupFor(access);
  const current = PROFILE_GROUPS.find((g) => g.id === groupId)!;

  return (
    <span onClick={(event) => event.stopPropagation()}>
      <button
        ref={buttonRef}
        type="button"
        className={styles.groupTrigger}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => {
          setCustomOpen(false);
          setOpen((value) => !value);
        }}
      >
        <span className={styles.groupTriggerName}>
          <GroupGlyph id={current.id} />
          <FormattedMessage id={current.nameId} />
        </span>
        <ChevronDownIcon width={15} height={15} />
      </button>
      {open
        ? createPortal(
            <div
              ref={menuRef}
              className={cn(styles.popover, styles.groupPop)}
              role="menu"
              style={{
                top: pos.top,
                left: pos.left,
                width: pos.width,
                maxHeight: pos.maxHeight,
              }}
            >
              <div>
                <div className={styles.groupMenuHead}>
                  <span>
                    <FormattedMessage id="UserProfile.group-menu.header" />
                  </span>
                  {ROLES.map((role) => (
                    <span key={role}>
                      <FormattedMessage id={ROLE_LABEL_ID[role]} />
                    </span>
                  ))}
                </div>
                {PROFILE_GROUPS.map((group) => {
                  if (group.access == null) {
                    return customOpen ? (
                      <CustomEditor
                        key={group.id}
                        selected={groupId === "custom"}
                        required={required}
                        initial={access}
                        onCancel={() => setCustomOpen(false)}
                        onApply={(next) => {
                          onApply(next);
                          close();
                        }}
                      />
                    ) : (
                      <button
                        key={group.id}
                        type="button"
                        role="menuitem"
                        className={cn(
                          styles.groupOption,
                          groupId === "custom" && styles.groupOptionActive
                        )}
                        onClick={() => {
                          setCustomOpen(true);
                        }}
                      >
                        <span className={styles.checkSlot}>
                          {groupId === "custom" ? (
                            <CheckIcon width={16} height={16} />
                          ) : null}
                        </span>
                        <span className={styles.optionCopy}>
                          <span className={styles.optionTitle}>
                            <GroupGlyph id="custom" />
                            <FormattedMessage id="UserProfile.group.custom.name" />
                          </span>
                          <span className={styles.optionDesc}>
                            <FormattedMessage id="UserProfile.group.custom.description" />
                          </span>
                        </span>
                        {groupId === "custom" ? (
                          ROLES.map((role) => (
                            <span
                              key={role}
                              className={cn(
                                styles.optionLevel,
                                levelToneClass(access[role])
                              )}
                              data-role={renderToString(ROLE_LABEL_ID[role])}
                            >
                              <FormattedMessage
                                id={LEVEL_LABEL_ID[access[role]]}
                              />
                            </span>
                          ))
                        ) : (
                          <span className={styles.youChoose}>
                            <FormattedMessage id="UserProfile.group.custom.click-to-choose" />
                          </span>
                        )}
                      </button>
                    );
                  }

                  const selected = group.id === groupId;
                  const optionDisabled = required && group.id === "hidden";
                  return (
                    <button
                      key={group.id}
                      type="button"
                      role="menuitemradio"
                      aria-checked={selected}
                      disabled={optionDisabled}
                      className={cn(
                        styles.groupOption,
                        selected && styles.groupOptionActive,
                        optionDisabled && styles.groupOptionDisabled
                      )}
                      onClick={() => {
                        if (optionDisabled) return;
                        onApply({ ...group.access! });
                        close();
                      }}
                    >
                      <span className={styles.checkSlot}>
                        {selected ? <CheckIcon width={16} height={16} /> : null}
                      </span>
                      <span className={styles.optionCopy}>
                        <span className={styles.optionTitle}>
                          <GroupGlyph id={group.id} />
                          <span>
                            <FormattedMessage id={group.nameId} />
                            {optionDisabled ? (
                              <span className={styles.optionTitleHint}>
                                {"・"}
                                <FormattedMessage id="UserProfile.group.hidden.not-for-login" />
                              </span>
                            ) : null}
                          </span>
                        </span>
                        <span className={styles.optionDesc}>
                          <FormattedMessage id={group.descriptionId} />
                        </span>
                      </span>
                      {ROLES.map((role) => (
                        <span
                          key={role}
                          className={cn(
                            styles.optionLevel,
                            levelToneClass(group.access![role])
                          )}
                          data-role={renderToString(ROLE_LABEL_ID[role])}
                        >
                          <FormattedMessage
                            id={LEVEL_LABEL_ID[group.access![role]]}
                          />
                        </span>
                      ))}
                    </button>
                  );
                })}
              </div>
            </div>,
            getPortalContainer()
          )
        : null}
    </span>
  );
}

function CustomEditor({
  selected,
  required,
  initial,
  onCancel,
  onApply,
}: {
  selected: boolean;
  required: boolean;
  initial: UserProfileAttributesAccessControl;
  onCancel: () => void;
  onApply: (access: UserProfileAttributesAccessControl) => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const editRef = useRef<HTMLDivElement>(null);
  const [draft, setDraft] =
    useState<UserProfileAttributesAccessControl>(initial);
  const [flash, setFlash] = useState<UserProfileRole[]>([]);
  const blockedAllHidden = required && isAllHidden(draft);

  useEffect(() => {
    editRef.current?.scrollIntoView({ block: "nearest" });
  }, []);

  useEffect(() => {
    if (flash.length === 0) return;
    const timer = window.setTimeout(() => setFlash([]), 1000);
    return () => window.clearTimeout(timer);
  }, [flash]);

  function choose(role: UserProfileRole, level: AccessControlLevelString) {
    if (role === "bearer" && level === "readwrite") return;
    const next = applyAccess(draft, role, level);
    setFlash(
      ROLES.filter((item) => item !== role && next[item] !== draft[item])
    );
    setDraft(next);
  }

  return (
    <div
      ref={editRef}
      className={styles.customEdit}
      role="group"
      aria-label={renderToString("UserProfile.group.custom.aria-label")}
    >
      <span className={styles.checkSlot}>
        {selected ? <CheckIcon width={16} height={16} /> : null}
      </span>
      <span className={styles.optionCopy}>
        <span className={styles.optionTitle}>
          <GroupGlyph id="custom" />
          <FormattedMessage id="UserProfile.group.custom.name" />
        </span>
        <span className={styles.optionDesc}>
          <FormattedMessage id="UserProfile.group.custom.description" />
        </span>
      </span>
      {ROLES.map((role) => (
        <span
          key={role}
          className={styles.inlineCol}
          role="radiogroup"
          aria-label={renderToString(ROLE_LABEL_ID[role])}
        >
          <span className={styles.inlineRole}>
            <FormattedMessage id={ROLE_LABEL_ID[role]} />
          </span>
          {(
            ["readwrite", "readonly", "hidden"] as AccessControlLevelString[]
          ).map((level) => {
            if (role === "bearer" && level === "readwrite") {
              return (
                <span key={level} className={styles.optionEmpty}>
                  –
                </span>
              );
            }
            const chosen = draft[role] === level;
            return (
              <button
                key={level}
                type="button"
                role="radio"
                aria-checked={chosen}
                aria-label={`${renderToString(
                  ROLE_LABEL_ID[role]
                )}: ${renderToString(LEVEL_LABEL_ID[level])}`}
                className={cn(
                  styles.levelChoice,
                  chosen && styles.levelChoiceChosen,
                  flash.includes(role) && chosen && styles.levelChoiceAdjusted
                )}
                onClick={() => choose(role, level)}
              >
                <span className={cn(styles.optionLevel, levelToneClass(level))}>
                  <FormattedMessage id={LEVEL_LABEL_ID[level]} />
                </span>
              </button>
            );
          })}
        </span>
      ))}
      {blockedAllHidden ? (
        <div className={styles.inlineCallout} role="note">
          <InfoCircledIcon width={14} height={14} aria-hidden="true" />
          <span>
            <FormattedMessage id="UserProfile.group.custom.required-callout" />
          </span>
        </div>
      ) : null}
      <span className={styles.inlineActions}>
        <SecondaryButton
          size="1"
          onClick={onCancel}
          text={<FormattedMessage id="cancel" />}
        />
        <PrimaryButton
          size="1"
          disabled={blockedAllHidden}
          onClick={() => onApply(draft)}
          text={
            <FormattedMessage id="StandardAttributesConfigurationScreen.edit-attributes.dialog.apply" />
          }
        />
      </span>
    </div>
  );
}

function AttributeFilter({
  open,
  groups,
  onToggle,
  onClose,
  onGroups,
}: {
  open: boolean;
  groups: ProfileGroupId[];
  onToggle: () => void;
  onClose: () => void;
  onGroups: (next: ProfileGroupId[]) => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const { buttonRef, menuRef, ignoreRef, pos } = useAnchor(
    open,
    onClose,
    "start",
    200,
    false
  );
  const selectedGroups = PROFILE_GROUPS.filter((g) => groups.includes(g.id));

  const toggleGroup = (id: ProfileGroupId) => {
    const next = groups.includes(id)
      ? groups.filter((item) => item !== id)
      : [...groups, id];
    onGroups(isAllFilterGroups(next) ? [] : next);
  };

  const count = selectedGroups.length;
  const isDefault = isDefaultFilterGroups(groups);
  const isAll = isAllFilterGroups(groups);
  const triggerLabel = isDefault
    ? renderToString("UserProfile.filter.all-except-hidden")
    : isAll || count === 0
    ? renderToString("UserProfile.filter.all")
    : renderToString("UserProfile.filter.selected-summary", {
        groups:
          count === 1
            ? renderToString(selectedGroups[0].nameId)
            : renderToString("UserProfile.filter.count", { count }),
      });

  return (
    <div className={styles.filter} ref={ignoreRef}>
      <button
        ref={buttonRef}
        type="button"
        className={styles.selectTrigger}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={renderToString("UserProfile.filter.aria-label")}
        onClick={onToggle}
      >
        <span
          className={cn(
            styles.filterLabel,
            (isDefault || isAll || count === 0) && styles.isPlaceholder
          )}
        >
          {triggerLabel}
        </span>
        {!isDefault ? (
          <span
            className={styles.filterClear}
            role="button"
            tabIndex={0}
            aria-label={renderToString("UserProfile.filter.clear")}
            onClick={(event) => {
              event.stopPropagation();
              onGroups(DEFAULT_FILTER_GROUPS);
            }}
            onKeyDown={(event) => {
              if (event.key !== "Enter" && event.key !== " ") return;
              event.preventDefault();
              event.stopPropagation();
              onGroups(DEFAULT_FILTER_GROUPS);
            }}
          >
            <Cross2Icon width={15} height={15} />
          </span>
        ) : (
          <ChevronDownIcon width={15} height={15} aria-hidden="true" />
        )}
      </button>
      {open
        ? createPortal(
            <div
              ref={menuRef}
              className={cn(styles.popover, styles.filterPop)}
              role="menu"
              style={{ top: pos.top, left: pos.left, width: pos.width }}
            >
              {PROFILE_GROUPS.map((item) => {
                const checked = groups.includes(item.id);
                return (
                  <button
                    key={item.id}
                    type="button"
                    role="menuitemcheckbox"
                    aria-checked={checked}
                    className={cn(
                      styles.filterLeaf,
                      checked && styles.filterLeafSelected
                    )}
                    onClick={() => toggleGroup(item.id)}
                  >
                    <span className={styles.filterBox} aria-hidden="true">
                      {checked ? <CheckIcon width={12} height={12} /> : null}
                    </span>
                    <GroupGlyph id={item.id} />
                    <span>
                      <FormattedMessage id={item.nameId} />
                    </span>
                  </button>
                );
              })}
            </div>,
            getPortalContainer()
          )
        : null}
    </div>
  );
}
