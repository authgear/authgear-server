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
import { Switch, Tooltip } from "@radix-ui/themes";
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
import {
  AccessControlLevelString,
  CustomAttributesAttributeConfig,
  UserProfileAttributesAccessControl,
} from "../../../types";
import { parseJSONPointer } from "../../../util/jsonpointer";
import {
  ALL_HIDDEN_ACCESS,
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
  defaultAccessFor,
  isAllHidden,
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
    if (!open) return;
    const place = () => {
      const button = buttonRef.current;
      const menu = menuRef.current;
      if (!button) return;
      const rect = button.getBoundingClientRect();
      const contentHeight = menu?.scrollHeight ?? 240;
      const margin = 8;
      const available = Math.max(160, window.innerWidth - margin * 2);
      const mobileLock = window.innerWidth <= 640;
      const preferred =
        lockWidth || mobileLock ? rect.width : Math.max(rect.width, minWidth);
      const width = Math.min(preferred, available);
      let left =
        mobileLock || align !== "end" ? rect.left : rect.right - width;
      if (left < margin) left = rect.left;
      if (left + width > window.innerWidth - margin) {
        left = window.innerWidth - margin - width;
      }
      left = Math.max(margin, left);
      const topMargin = 56;
      const bottomMargin = 8;
      const spaceBelow = window.innerHeight - rect.bottom - bottomMargin;
      const spaceAbove = rect.top - topMargin;
      const openBelow = contentHeight <= spaceBelow || spaceBelow >= spaceAbove;
      const maxHeight = Math.max(
        160,
        Math.round(openBelow ? spaceBelow : spaceAbove)
      );
      const visible = Math.min(contentHeight, maxHeight);
      const top = Math.round(
        openBelow
          ? rect.bottom + 4
          : Math.max(topMargin, rect.top - visible - 4)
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
  managing: boolean;
  manageBaseline: Record<string, boolean> | null;
  manageHighlightId: string;
  onChangeAccess: (
    id: string,
    isCustom: boolean,
    next: UserProfileAttributesAccessControl
  ) => void;
  onToggleManaged: (id: string, isCustom: boolean, enabled: boolean) => void;
  onReorderCustom: (fromId: string, toId: string) => void;
  onStartManage: () => void;
  onApplyManage: () => void;
  onCancelManage: () => void;
  onHighlightManaged: (id: string) => void;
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
    managing,
    manageBaseline,
    manageHighlightId,
    onChangeAccess,
    onToggleManaged,
    onReorderCustom,
    onStartManage,
    onApplyManage,
    onCancelManage,
    onHighlightManaged,
    onAddCustom,
    onManageValidation,
    onEditCustomAttributes,
  } = props;

  const { renderToString } = useContext(Context);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<ProfileGroupId[]>([]);
  const [filterOpen, setFilterOpen] = useState(false);
  const [dragId, setDragId] = useState<string | null>(null);
  const [overId, setOverId] = useState<string | null>(null);
  const [collapsingIds, setCollapsingIds] = useState<string[]>([]);
  const [hiddenFeedback, setHiddenFeedback] = useState<{
    categoryId: string;
    attrName: string;
    hadHiddenBefore: boolean;
    seq: number;
  } | null>(null);
  const collapseTimers = useRef<Map<string, number>>(new Map());
  const feedbackTimer = useRef<number | null>(null);
  const feedbackSeq = useRef(0);

  useEffect(() => {
    const timers = collapseTimers.current;
    return () => {
      timers.forEach((timerId) => window.clearTimeout(timerId));
      timers.clear();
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

  const activeFocusId = managing ? manageHighlightId : selectedId;

  useEffect(() => {
    if (!activeFocusId) return;
    document
      .querySelector(`[data-up-row="${CSS.escape(activeFocusId)}"]`)
      ?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [activeFocusId, activeTab]);

  const savedCustomById = new Map(
    savedCustomAttributes.map((attr) => [attr.id, attr])
  );

  const getAccess = (row: RowItem): UserProfileAttributesAccessControl => {
    if (row.custom) {
      return row.custom.access_control;
    }
    return standardAccess[row.id] ?? ALL_HIDDEN_ACCESS;
  };

  const getSavedAccess = (row: RowItem): UserProfileAttributesAccessControl => {
    if (row.custom) {
      return savedCustomById.get(row.id)?.access_control ?? ALL_HIDDEN_ACCESS;
    }
    return savedStandardAccess[row.id] ?? ALL_HIDDEN_ACCESS;
  };

  const isRowOff = (row: RowItem): boolean =>
    !REQUIRED_POINTERS.has(row.id) && isAllHidden(getAccess(row));

  const isRowChanged = (row: RowItem): boolean => {
    if (managing && manageBaseline) {
      const nowOn = !isAllHidden(getAccess(row));
      return nowOn !== (manageBaseline[row.id] !== false);
    }
    return !sameAccess(getAccess(row), getSavedAccess(row));
  };

  const hasFilter = Boolean(query.trim()) || filter.length > 0;

  const matchesRow = (row: RowItem): boolean => {
    const needle = query.trim().toLowerCase();
    if (needle) {
      const text =
        `${row.name} ${row.claim} ${row.description ?? ""}`.toLowerCase();
      if (!text.includes(needle)) return false;
    }
    if (filter.length === 0) return true;
    const current = getAccess(row);
    const group = profileGroupFor(current);
    const bucket: ProfileGroupId =
      group === "off" ? (row.custom ? "internal" : "full") : group;
    return filter.includes(bucket);
  };

  const rowsFor = (source: RowItem[]) =>
    source.filter((row) => matchesRow(row) && (managing || !isRowOff(row)));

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
      rows: rowsFor(allRows),
      hiddenItems: allRows.filter(isRowOff).map((row) => ({
        id: row.id,
        name: row.name,
        changed: isRowChanged(row),
      })),
    };
  });

  const allCustomRows: RowItem[] = customAttributes.map((attr) => {
    const fieldName = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
    return {
      id: attr.id,
      name: fieldName,
      claim: fieldName,
      custom: attr,
    };
  });

  const customRows = rowsFor(allCustomRows);
  const hiddenCustomItems = allCustomRows.filter(isRowOff).map((row) => ({
    id: row.id,
    name: row.name,
    changed: isRowChanged(row),
  }));

  const managedChanges =
    managing && manageBaseline
      ? [
          ...STANDARD_ATTRIBUTES.filter((item) => {
            const nowOn = !isAllHidden(
              standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS
            );
            return nowOn !== (manageBaseline[item.pointer] !== false);
          }).map((item) => ({
            id: item.pointer,
            name: renderToString(item.nameId),
          })),
          ...customAttributes
            .filter((attr) => {
              const nowOn = !isAllHidden(attr.access_control);
              return nowOn !== (manageBaseline[attr.id] !== false);
            })
            .map((attr) => ({
              id: attr.id,
              name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
            })),
        ]
      : [];

  const handleRowAccess = (
    row: RowItem,
    next: UserProfileAttributesAccessControl
  ) => {
    const off = isAllHidden(next);
    if (off && !managing && !REQUIRED_POINTERS.has(row.id)) {
      const categoryId = row.custom ? "custom" : (row.standard?.section ?? "");
      const hadHiddenBefore = row.custom
        ? hiddenCustomItems.length > 0
        : (standardSections.find((s) => s.id === categoryId)?.hiddenItems
            .length ?? 0) > 0;
      const reducedMotion =
        typeof window !== "undefined" &&
        window.matchMedia("(prefers-reduced-motion: reduce)").matches;

      const commitHide = () => {
        onChangeAccess(row.id, Boolean(row.custom), ALL_HIDDEN_ACCESS);
        triggerHiddenFeedback(categoryId, row.name, hadHiddenBefore);
      };

      if (reducedMotion) {
        commitHide();
        return;
      }
      if (collapseTimers.current.has(row.id)) return;
      setCollapsingIds((current) =>
        current.includes(row.id) ? current : [...current, row.id]
      );
      const timerId = window.setTimeout(() => {
        collapseTimers.current.delete(row.id);
        setCollapsingIds((current) => current.filter((id) => id !== row.id));
        commitHide();
      }, 300);
      collapseTimers.current.set(row.id, timerId);
      return;
    }
    onChangeAccess(row.id, Boolean(row.custom), next);
  };

  const orderedStandardSections = [
    ...standardSections.filter(
      (group) =>
        group.rows.length > 0 ||
        (!managing &&
          !hasFilter &&
          group.hiddenItems.length > 0 &&
          group.hiddenItems.some((item) => item.changed))
    ),
    ...standardSections.filter(
      (group) =>
        !managing &&
        !hasFilter &&
        group.rows.length === 0 &&
        group.hiddenItems.length > 0 &&
        !group.hiddenItems.some((item) => item.changed)
    ),
  ];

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
            <span className={styles.tabCount}>
              {allCustomRows.filter((row) => !isRowOff(row)).length}
            </span>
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
        {activeTab === "custom" && customAttributes.length > 0 ? <div className={styles.toolbarActions}>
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
          </div> : null}
      </div>

      {filter.length > 0 ? <p className={styles.filterSummary}>
          <FormattedMessage
            id="UserProfile.filter.selected-summary"
            values={{
              groups: PROFILE_GROUPS.filter((g) => filter.includes(g.id))
                .map((g) => renderToString(g.nameId))
                .join(", "),
            }}
          />
        </p> : null}

      <div
        className={cn(styles.listFrame, managing && styles.listFrameManaging)}
      >
        {managing ? <div
            className={styles.manageBar}
            role="region"
            aria-label={renderToString("UserProfile.manage.title")}
          >
            <span className={styles.manageTitle}>
              <MixerHorizontalIcon width={15} height={15} aria-hidden="true" />
              <FormattedMessage id="UserProfile.manage.title" />
            </span>
          </div> : null}

        <div className={styles.scroll}>
          {activeTab === "standard" ? (
            <>
              {orderedStandardSections.map((group) => {
                const allHiddenInGroup =
                  !managing &&
                  !hasFilter &&
                  group.rows.length === 0 &&
                  group.hiddenItems.length > 0;
                return (
                  <div key={group.id}>
                    <div className={styles.catHead}>
                      <span>{group.label}</span>
                      {!managing && group.hiddenItems.length > 0 ? <HiddenSummary
                          items={group.hiddenItems}
                          allHidden={allHiddenInGroup}
                          feedback={
                            hiddenFeedback?.categoryId === group.id
                              ? hiddenFeedback
                              : null
                          }
                        /> : null}
                    </div>
                    {group.rows.map((row) => (
                      <AttributeRow
                        key={row.id}
                        row={row}
                        managing={managing}
                        collapsing={collapsingIds.includes(row.id)}
                        selected={
                          managing
                            ? row.id === manageHighlightId
                            : row.id === selectedId
                        }
                        access={getAccess(row)}
                        changed={isRowChanged(row)}
                        onSelect={() => onSelect(row.id)}
                        onAccess={(next) => handleRowAccess(row, next)}
                        onToggle={(on) => onToggleManaged(row.id, false, on)}
                      />
                    ))}
                  </div>
                );
              })}
              {standardSections.every(
                (group) =>
                  group.rows.length === 0 &&
                  (managing || hasFilter || group.hiddenItems.length === 0)
              ) ? <p className={styles.emptySearch}>
                  <FormattedMessage id="UserProfile.empty.search" />
                </p> : null}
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
            (managing || hasFilter || hiddenCustomItems.length === 0) ? (
            <p className={styles.emptySearch}>
              <FormattedMessage id="UserProfile.empty.custom-search" />
            </p>
          ) : (
            <div>
              <div className={styles.catHead}>
                <span>
                  <FormattedMessage id="ScreenNav.custom-attributes" />
                </span>
                {!managing && hiddenCustomItems.length > 0 ? <HiddenSummary
                    items={hiddenCustomItems}
                    allHidden={Boolean(!hasFilter && customRows.length === 0)}
                    feedback={
                      hiddenFeedback?.categoryId === "custom"
                        ? hiddenFeedback
                        : null
                    }
                  /> : null}
              </div>
              {customRows.map((row) => (
                <AttributeRow
                  key={row.id}
                  row={row}
                  managing={managing}
                  collapsing={collapsingIds.includes(row.id)}
                  selected={
                    managing
                      ? row.id === manageHighlightId
                      : row.id === selectedId
                  }
                  access={getAccess(row)}
                  changed={isRowChanged(row)}
                  onSelect={() => onSelect(row.id)}
                  onAccess={(next) => handleRowAccess(row, next)}
                  onToggle={(on) => onToggleManaged(row.id, true, on)}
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

        {(managing || activeTab !== "custom" || customAttributes.length > 0) ? <div className={styles.footerBar}>
            {managing ? (
              <>
                <div className={styles.manageStatus} role="status">
                  {managedChanges.length > 0 ? (
                    <>
                      <span>
                        <FormattedMessage
                          id="UserProfile.manage.changed-count"
                          values={{ count: managedChanges.length }}
                        />
                      </span>
                      {managedChanges.map((entry) => (
                        <button
                          key={entry.id}
                          type="button"
                          className={styles.manageChip}
                          onClick={() => onHighlightManaged(entry.id)}
                        >
                          {entry.name}
                        </button>
                      ))}
                    </>
                  ) : (
                    <span>
                      <FormattedMessage id="UserProfile.manage.no-changes" />
                    </span>
                  )}
                </div>
                <span className={styles.manageActions}>
                  <SecondaryButton
                    size="1"
                    onClick={onCancelManage}
                    text={<FormattedMessage id="cancel" />}
                  />
                  <PrimaryButton
                    size="1"
                    onClick={onApplyManage}
                    text={
                      <FormattedMessage id="StandardAttributesConfigurationScreen.edit-attributes.dialog.apply" />
                    }
                  />
                </span>
              </>
            ) : (
              <>
                <p>
                  <FormattedMessage
                    id={
                      activeTab === "standard"
                        ? "UserProfile.footer.standard-hint"
                        : "UserProfile.footer.custom-hint"
                    }
                  />
                </p>
                <span className={styles.footerActions}>
                  {activeTab === "standard" ? <>
                      <button
                        type="button"
                        className={styles.footerLinkButton}
                        onClick={onManageValidation}
                      >
                        <InputIcon width={14} height={14} aria-hidden="true" />
                        <FormattedMessage id="UserProfile.footer.manage-validation" />
                      </button>
                      <span className={styles.footerSep} aria-hidden="true">
                        |
                      </span>
                    </> : null}
                  {activeTab === "custom" && customAttributes.length > 0 ? <>
                      <button
                        type="button"
                        className={styles.footerLinkButton}
                        onClick={onEditCustomAttributes}
                      >
                        <Pencil1Icon width={14} height={14} aria-hidden="true" />
                        <FormattedMessage id="UserProfile.footer.edit-custom-attributes" />
                      </button>
                      <span className={styles.footerSep} aria-hidden="true">
                        |
                      </span>
                    </> : null}
                  <button
                    type="button"
                    className={styles.footerLinkButton}
                    onClick={onStartManage}
                  >
                    <MixerHorizontalIcon
                      width={14}
                      height={14}
                      aria-hidden="true"
                    />
                    <FormattedMessage id="UserProfile.footer.manage-attributes" />
                  </button>
                </span>
              </>
            )}
          </div> : null}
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
            {anyChanged ? <span
                className={styles.changedDot}
                aria-label={renderToString("UserProfile.unsaved-dot.aria")}
              /> : null}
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
                  {item.changed ? <span
                      className={styles.changedDot}
                      aria-label={renderToString(
                        "UserProfile.unsaved-dot.aria"
                      )}
                    /> : null}
                  {item.name === feedback?.attrName ? (
                    <mark className={styles.hiddenNameHl}>{item.name}</mark>
                  ) : (
                    item.name
                  )}
                </span>
              </span>
            ))}
            {rest > 0 ? <FormattedMessage
                id="UserProfile.hidden-summary.more"
                values={{ count: rest }}
              /> : null}
          </>
        )}
      </span>
    </span>
  );
}

function AttributeRow({
  row,
  managing,
  collapsing,
  selected,
  access,
  changed,
  onSelect,
  onAccess,
  onToggle,
  dragging = false,
  dropTarget = false,
  onDragStart,
  onDragEnd,
  onDragOver,
  onDrop,
}: {
  row: RowItem;
  managing: boolean;
  collapsing: boolean;
  selected: boolean;
  access: UserProfileAttributesAccessControl;
  changed: boolean;
  onSelect: () => void;
  onAccess: (access: UserProfileAttributesAccessControl) => void;
  onToggle: (on: boolean) => void;
  dragging?: boolean;
  dropTarget?: boolean;
  onDragStart?: () => void;
  onDragEnd?: () => void;
  onDragOver?: () => void;
  onDrop?: () => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const required = REQUIRED_POINTERS.has(row.id);
  const off = !required && isAllHidden(access);
  const reorderable = Boolean(row.custom) && managing;

  return (
    <div
      className={cn(
        styles.rowCollapse,
        collapsing && styles.rowCollapseCollapsing
      )}
    >
      <div className={styles.rowCollapseInner}>
        <div
          data-up-row={row.id}
          className={cn(
            styles.row,
            selected && styles.rowSelected,
            off && styles.rowOff,
            managing && styles.rowManaging,
            dragging && styles.rowDragging,
            dropTarget && styles.rowDropTarget
          )}
          onMouseDown={
            managing
              ? undefined
              : (event) => {
                  if (event.button === 0) onSelect();
                }
          }
          onClick={managing ? undefined : onSelect}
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
          {reorderable ? <span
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
            </span> : null}

          <div className={styles.rowCopy}>
            <span className={styles.rowName} title={row.name}>
              {changed ? <span
                  className={styles.changedDot}
                  aria-label={renderToString("UserProfile.unsaved-dot.aria")}
                /> : null}
              <span className={styles.rowNameText}>{row.name}</span>
            </span>
            {row.description ? <span className={styles.rowDesc}>{row.description}</span> : null}
          </div>

          {!managing ? (
            <GroupMenu
              access={access}
              disabled={off}
              required={required}
              isCustom={Boolean(row.custom)}
              onApply={onAccess}
            />
          ) : (
            <span
              className={styles.switchWrap}
              onClick={(event) => event.stopPropagation()}
            >
              {required ? (
                <span className={styles.alwaysOn}>
                  <FormattedMessage id="UserProfile.manage.always-on" />
                  <Tooltip
                    content={renderToString(
                      "UserProfile.manage.required-tooltip"
                    )}
                  >
                    <QuestionMarkCircledIcon width={14} height={14} />
                  </Tooltip>
                </span>
              ) : (
                <Switch
                  size="1"
                  checked={!off}
                  onCheckedChange={(checked) => onToggle(checked)}
                />
              )}
            </span>
          )}
        </div>
      </div>
    </div>
  );
}

function GroupMenu({
  access,
  disabled,
  required,
  isCustom,
  onApply,
}: {
  access: UserProfileAttributesAccessControl;
  disabled: boolean;
  required: boolean;
  isCustom: boolean;
  onApply: (access: UserProfileAttributesAccessControl) => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const [open, setOpen] = useState(false);
  const [customOpen, setCustomOpen] = useState(false);
  const close = () => {
    setOpen(false);
    setCustomOpen(false);
  };
  const { buttonRef, menuRef, pos } = useAnchor(open, close, "end", 560);
  const groupId = profileGroupFor(access);
  const fallbackGroupId: ProfileGroupId = isCustom ? "internal" : "full";
  const shownGroupId: ProfileGroupId =
    groupId === "off" ? fallbackGroupId : groupId;
  const current = PROFILE_GROUPS.find((g) => g.id === shownGroupId)!;

  return (
    <span onClick={(event) => event.stopPropagation()}>
      <button
        ref={buttonRef}
        type="button"
        className={styles.groupTrigger}
        aria-haspopup="menu"
        aria-expanded={open}
        disabled={disabled}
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
      {open ? createPortal(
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
              {PROFILE_GROUPS.filter((group) => group.access != null).map(
                (group) => {
                  const selected = group.id === groupId;
                  return (
                    <button
                      key={group.id}
                      type="button"
                      role="menuitemradio"
                      aria-checked={selected}
                      className={cn(
                        styles.groupOption,
                        selected && styles.groupOptionActive
                      )}
                      onClick={() => {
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
                          <FormattedMessage id={group.nameId} />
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
                }
              )}
              {customOpen ? (
                <CustomEditor
                  selected={groupId === "custom"}
                  required={required}
                  initial={
                    groupId === "off" ? defaultAccessFor(isCustom) : access
                  }
                  onCancel={() => setCustomOpen(false)}
                  onApply={(next) => {
                    onApply(next);
                    close();
                  }}
                />
              ) : (
                <button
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
                    {groupId === "custom" ? <CheckIcon width={16} height={16} /> : null}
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
                        <FormattedMessage id={LEVEL_LABEL_ID[access[role]]} />
                      </span>
                    ))
                  ) : (
                    <span className={styles.youChoose}>
                      <FormattedMessage id="UserProfile.group.custom.click-to-choose" />
                    </span>
                  )}
                </button>
              )}
            </div>
          </div>,
          getPortalContainer()
        ) : null}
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
    setFlash(ROLES.filter((item) => item !== role && next[item] !== draft[item]));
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
          {(["readwrite", "readonly", "hidden"] as AccessControlLevelString[]).map(
            (level) => {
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
                  aria-label={`${renderToString(ROLE_LABEL_ID[role])}: ${renderToString(LEVEL_LABEL_ID[level])}`}
                  className={cn(
                    styles.levelChoice,
                    chosen && styles.levelChoiceChosen,
                    flash.includes(role) &&
                      chosen &&
                      styles.levelChoiceAdjusted
                  )}
                  onClick={() => choose(role, level)}
                >
                  <span
                    className={cn(styles.optionLevel, levelToneClass(level))}
                  >
                    <FormattedMessage id={LEVEL_LABEL_ID[level]} />
                  </span>
                </button>
              );
            }
          )}
        </span>
      ))}
      {blockedAllHidden ? <div className={styles.inlineCallout} role="note">
          <InfoCircledIcon width={14} height={14} aria-hidden="true" />
          <span>
            <FormattedMessage id="UserProfile.group.custom.required-callout" />
          </span>
        </div> : null}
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
  const visibleGroups = PROFILE_GROUPS.filter((g) => !groups.includes(g.id));

  const toggleGroup = (id: ProfileGroupId) => {
    onGroups(
      groups.includes(id) ? groups.filter((item) => item !== id) : [...groups, id]
    );
  };

  const count = selectedGroups.length;
  const triggerLabel =
    count === 0
      ? renderToString("UserProfile.filter.all")
      : count === 1
      ? renderToString(selectedGroups[0].nameId)
      : renderToString("UserProfile.filter.count", { count });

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
          className={cn(styles.filterLabel, count === 0 && styles.isPlaceholder)}
        >
          {triggerLabel}
        </span>
        {count > 0 ? (
          <span
            className={styles.filterClear}
            role="button"
            tabIndex={0}
            aria-label={renderToString("UserProfile.filter.clear")}
            onClick={(event) => {
              event.stopPropagation();
              onGroups([]);
            }}
            onKeyDown={(event) => {
              if (event.key !== "Enter" && event.key !== " ") return;
              event.preventDefault();
              event.stopPropagation();
              onGroups([]);
            }}
          >
            <Cross2Icon width={15} height={15} />
          </span>
        ) : (
          <ChevronDownIcon width={15} height={15} aria-hidden="true" />
        )}
      </button>
      {open ? createPortal(
          <div
            ref={menuRef}
            className={cn(styles.popover, styles.filterPop)}
            role="menu"
            style={{ top: pos.top, left: pos.left, width: pos.width }}
          >
            {selectedGroups.length > 0 ? <div className={styles.filterSelected}>
                <div className={styles.filterKicker}>
                  <FormattedMessage id="UserProfile.filter.selected-kicker" />
                </div>
                {selectedGroups.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    role="menuitemcheckbox"
                    aria-checked={true}
                    className={cn(styles.filterLeaf, styles.filterLeafSelected)}
                    onClick={() => toggleGroup(item.id)}
                  >
                    <span className={styles.filterBox} aria-hidden="true">
                      <CheckIcon width={12} height={12} />
                    </span>
                    <GroupGlyph id={item.id} />
                    <span>
                      <FormattedMessage id={item.nameId} />
                    </span>
                  </button>
                ))}
              </div> : null}
            {visibleGroups.map((item) => (
              <button
                key={item.id}
                type="button"
                role="menuitemcheckbox"
                aria-checked={false}
                className={styles.filterLeaf}
                onClick={() => toggleGroup(item.id)}
              >
                <span className={styles.filterBox} aria-hidden="true" />
                <GroupGlyph id={item.id} />
                <span>
                  <FormattedMessage id={item.nameId} />
                </span>
              </button>
            ))}
          </div>,
          getPortalContainer()
        ) : null}
    </div>
  );
}
