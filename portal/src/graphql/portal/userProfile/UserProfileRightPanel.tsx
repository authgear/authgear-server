import React, {
  Fragment,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { useParams } from "react-router-dom";
import cn from "classnames";
import { Code } from "@radix-ui/themes";
import {
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  CopyIcon,
  EyeNoneIcon,
  Pencil2Icon,
} from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../../intl";
import Link from "../../../Link";
import ExternalLink from "../../../ExternalLink";
import { SecondaryButton } from "../../../components/v2/Button/SecondaryButton/SecondaryButton";
import {
  AccessControlLevelString,
  CustomAttributesAttributeConfig,
  UserProfileAttributesAccessControl,
} from "../../../types";
import { parseJSONPointer } from "../../../util/jsonpointer";
import { GroupGlyph } from "./UserProfileAttributesPanel";
import {
  ALL_HIDDEN_ACCESS,
  END_USER_CATEGORIES,
  LEVEL_LABEL_ID,
  PROFILE_GROUPS,
  ProfileGroupId,
  ROLE_LABEL_ID,
  ROLES,
  SAMPLE_STANDARD_VALUES,
  SAMPLE_USER_ID,
  SETTINGS_DOCS,
  STANDARD_ATTRIBUTE_BY_POINTER,
  STANDARD_ATTRIBUTES,
  STANDARD_SECTIONS,
  USERINFO_DOCS,
  UserProfileRole,
  CUSTOM_CLAIM_FORMAT_ID,
  isAllHidden,
  profileGroupFor,
} from "./model";
import styles from "./UserProfileRightPanel.module.css";

function summaryLevelToneClass(level: AccessControlLevelString): string {
  if (level === "readwrite") return styles.levelEdit;
  if (level === "readonly") return styles.levelView;
  return styles.levelNone;
}

function matchesFilterGroups(
  access: UserProfileAttributesAccessControl,
  filterGroups: ProfileGroupId[]
): boolean {
  return (
    filterGroups.length === 0 || filterGroups.includes(profileGroupFor(access))
  );
}

export interface UserProfileRightPanelProps {
  role: UserProfileRole;
  onRoleChange: (role: UserProfileRole) => void;
  selectedId: string;
  selectionSeq?: number;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}

export function UserProfileRightPanel(
  props: UserProfileRightPanelProps
): React.ReactElement {
  const {
    role,
    onRoleChange,
    selectedId,
    selectionSeq = 0,
    onSelect,
    standardAccess,
    customAttributes,
    filterGroups,
  } = props;
  const { renderToString } = useContext(Context);
  const [tab, setTab] = useState<"preview" | "summary">("preview");

  return (
    <div className={styles.slot}>
      <aside className={styles.panel}>
        <div
          className={styles.tabs}
          role="tablist"
          aria-label={renderToString("UserProfile.right-panel.aria-label")}
        >
          <button
            type="button"
            role="tab"
            className={styles.tab}
            aria-selected={tab === "preview"}
            onClick={() => setTab("preview")}
          >
            <FormattedMessage id="UserProfile.right-panel.tab.preview" />
          </button>
          <button
            type="button"
            role="tab"
            className={styles.tab}
            aria-selected={tab === "summary"}
            onClick={() => setTab("summary")}
          >
            <FormattedMessage id="UserProfile.right-panel.tab.overview" />
          </button>
        </div>

        {tab === "preview" ? (
          <RolePreview
            role={role}
            onRoleChange={onRoleChange}
            selectedId={selectedId}
            selectionSeq={selectionSeq}
            onSelect={onSelect}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        ) : (
          <AccessOverviewTable
            selectedId={selectedId}
            onSelect={onSelect}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        )}
      </aside>
    </div>
  );
}

function RolePreview({
  role,
  onRoleChange,
  selectedId,
  selectionSeq,
  onSelect,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  role: UserProfileRole;
  onRoleChange: (role: UserProfileRole) => void;
  selectedId: string;
  selectionSeq: number;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement {
  const { appID } = useParams() as { appID: string };
  const { renderToString } = useContext(Context);
  const [categoryId, setCategoryId] = useState<string | null>(null);
  const [openedForId, setOpenedForId] = useState<string | null>(null);
  const [prevRole, setPrevRole] = useState<UserProfileRole>(role);

  if (prevRole !== role) {
    setPrevRole(role);
    setCategoryId(null);
    setOpenedForId(null);
  } else if (categoryId != null && openedForId !== selectedId) {
    setCategoryId(null);
    setOpenedForId(null);
  }

  const openCategory = (id: string, attributeId: string) => {
    setCategoryId(id);
    setOpenedForId(attributeId);
  };

  const effectiveCategoryId = (() => {
    if (categoryId == null) return null;
    if (categoryId.startsWith("custom:")) {
      const id = categoryId.slice("custom:".length);
      const attr = customAttributes.find((item) => item.id === id);
      if (
        !attr ||
        attr.access_control.end_user === "hidden" ||
        !matchesFilterGroups(attr.access_control, filterGroups)
      ) {
        return null;
      }
      return categoryId;
    }
    return categoryId;
  })();

  useEffect(() => {
    if (!selectedId) return;
    const target = document.querySelector(
      `[data-up-preview="${CSS.escape(selectedId)}"]`
    );
    if (!target) return;
    const hiddenBlock = target.closest("[data-up-hidden-block]");
    if (hiddenBlock) {
      hiddenBlock.scrollIntoView({ block: "end", behavior: "smooth" });
    } else {
      target.scrollIntoView({ block: "nearest", behavior: "smooth" });
    }
  }, [selectedId, selectionSeq, role, effectiveCategoryId]);

  const usersURL = `/project/${appID}/users`;

  return (
    <div className={styles.previewFill}>
      <div className={styles.previewHead}>
        <div className={styles.roleGroup}>
          <span className={styles.viewAsLabel}>
            <FormattedMessage id="UserProfile.preview.view-as" />
          </span>
          <div
            className={styles.roleCards}
            role="radiogroup"
            aria-label={renderToString("UserProfile.preview.view-as")}
          >
            {ROLES.map((item) => (
              <button
                key={item}
                type="button"
                role="radio"
                aria-checked={role === item}
                className={styles.roleCard}
                onClick={() => onRoleChange(item)}
              >
                <FormattedMessage id={ROLE_LABEL_ID[item]} />
              </button>
            ))}
          </div>
        </div>

        <p className={styles.roleHint} aria-live="polite">
          {role === "portal_ui" ? (
            <FormattedMessage
              id="UserProfile.preview.hint.portal"
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                usersLink: (chunks: React.ReactNode) => (
                  <Link to={usersURL}>{chunks}</Link>
                ),
              }}
            />
          ) : null}
          {role === "bearer" ? (
            <FormattedMessage
              id="UserProfile.preview.hint.app"
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                docLink: (chunks: React.ReactNode) => (
                  <ExternalLink href={USERINFO_DOCS}>{chunks}</ExternalLink>
                ),
              }}
            />
          ) : null}
          {role === "end_user" ? (
            <FormattedMessage
              id="UserProfile.preview.hint.end-user"
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                docLink: (chunks: React.ReactNode) => (
                  <ExternalLink href={SETTINGS_DOCS}>{chunks}</ExternalLink>
                ),
              }}
            />
          ) : null}
        </p>
      </div>

      <div className={styles.canvas}>
        {role === "portal_ui" ? (
          <PortalAdminPreview
            selectedId={selectedId}
            onSelect={onSelect}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        ) : null}
        {role === "bearer" ? (
          <TokenBearerPreview
            selectedId={selectedId}
            onSelect={onSelect}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        ) : null}
        {role === "end_user" && effectiveCategoryId == null ? (
          <EndUserListPreview
            selectedId={selectedId}
            onSelect={onSelect}
            onOpen={openCategory}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        ) : null}
        {role === "end_user" && effectiveCategoryId != null ? (
          <EndUserDetailPreview
            selectedId={selectedId}
            onSelect={(id) => {
              setOpenedForId(id);
              onSelect(id);
            }}
            categoryId={effectiveCategoryId}
            onBack={() => {
              setCategoryId(null);
              setOpenedForId(null);
            }}
            standardAccess={standardAccess}
            customAttributes={customAttributes}
            filterGroups={filterGroups}
          />
        ) : null}
      </div>
    </div>
  );
}

function HiddenPreviewBlock({
  items,
  selectedId,
  onSelect,
}: {
  items: { id: string; name: string }[];
  selectedId: string;
  onSelect: (id: string) => void;
}): React.ReactElement | null {
  if (items.length === 0) return null;

  return (
    <div className={styles.hiddenBlock} data-up-hidden-block="true">
      <span className={styles.hiddenBlockLabel}>
        <EyeNoneIcon width={14} height={14} aria-hidden="true" />
        <FormattedMessage
          id="UserProfile.preview.hidden-count"
          values={{ count: items.length }}
        />
      </span>
      {items.map((item) => {
        const selected = item.id === selectedId;
        return (
          <Code
            key={item.id}
            size="1"
            variant="soft"
            color={selected ? "indigo" : "gray"}
            asChild={true}
          >
            <button
              type="button"
              data-up-preview={item.id}
              className={cn(
                styles.hiddenBadge,
                selected && styles.hiddenBadgeSelected
              )}
              onClick={() => onSelect(item.id)}
            >
              {item.name}
            </button>
          </Code>
        );
      })}
    </div>
  );
}

function PortalAdminPreview({
  selectedId,
  onSelect,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const [copied, setCopied] = useState(false);

  const visibleStandard = STANDARD_ATTRIBUTES.filter(
    (item) =>
      standardAccess[item.pointer].portal_ui !== "hidden" &&
      matchesFilterGroups(standardAccess[item.pointer], filterGroups)
  );
  const visibleCustom = customAttributes.filter(
    (attr) =>
      attr.access_control.portal_ui !== "hidden" &&
      matchesFilterGroups(attr.access_control, filterGroups)
  );
  const hiddenItems: { id: string; name: string }[] = [
    ...STANDARD_ATTRIBUTES.filter(
      (item) =>
        standardAccess[item.pointer].portal_ui === "hidden" &&
        matchesFilterGroups(standardAccess[item.pointer], filterGroups)
    ).map((item) => ({
      id: item.pointer,
      name: item.claim,
    })),
    ...customAttributes
      .filter(
        (attr) =>
          attr.access_control.portal_ui === "hidden" &&
          matchesFilterGroups(attr.access_control, filterGroups)
      )
      .map((attr) => ({
        id: attr.id,
        name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
      })),
  ];

  return (
    <div className={styles.adminCard}>
      <div className={styles.userSummary}>
        <span className={styles.avatar}>J</span>
        <div>
          <div className={styles.nameRow}>
            <strong>{SAMPLE_STANDARD_VALUES["/name"]}</strong>
            <span className={styles.badge}>
              <FormattedMessage id="UserProfile.preview.portal.active" />
            </span>
          </div>
          <button
            type="button"
            className={styles.userIdBtn}
            aria-label={renderToString(
              copied
                ? "UserProfile.preview.portal.copied"
                : "UserProfile.preview.portal.copy-user-id"
            )}
            onClick={() => {
              void navigator.clipboard.writeText(SAMPLE_USER_ID);
              setCopied(true);
              window.setTimeout(() => setCopied(false), 1400);
            }}
          >
            <span>
              <FormattedMessage id="UserProfile.preview.portal.user-id" />
            </span>
            <span>UUID</span>
            <CopyIcon width={14} height={14} />
          </button>
        </div>
      </div>

      <div className={styles.adminFields}>
        {visibleStandard.length > 0 ? (
          <div className={styles.adminSection}>
            <FormattedMessage id="UserProfileForm.personal-information.title" />
          </div>
        ) : null}
        {visibleStandard.map((item) => {
          const locked = standardAccess[item.pointer].portal_ui === "readonly";
          const value = SAMPLE_STANDARD_VALUES[item.pointer] ?? "";
          const selected = item.pointer === selectedId;
          return (
            <div
              key={item.pointer}
              data-up-preview={item.pointer}
              className={cn(styles.adminField, selected && styles.isSelected)}
              onClick={() => onSelect(item.pointer)}
            >
              <span>
                <FormattedMessage id={item.nameId} />
              </span>
              {item.kind === "picture" ? (
                <div>
                  <SecondaryButton
                    size="1"
                    disabled={true}
                    text={
                      <FormattedMessage id="UserProfileForm.picture.upload" />
                    }
                  />
                </div>
              ) : item.kind === "select" || item.kind === "gender" ? (
                <div
                  className={cn(styles.adminValue, locked && styles.isLocked)}
                  aria-hidden="true"
                >
                  <span>
                    {value ||
                      renderToString("UserProfile.preview.not-provided")}
                  </span>
                  <ChevronDownIcon width={14} height={14} />
                </div>
              ) : (
                <div
                  className={cn(styles.adminValue, locked && styles.isLocked)}
                >
                  {value}
                </div>
              )}
            </div>
          );
        })}

        {visibleCustom.length > 0 ? (
          <div
            className={cn(
              styles.adminSection,
              visibleStandard.length > 0 && styles.adminSectionFollow
            )}
          >
            <FormattedMessage id="UserProfileForm.custom-attributes.title" />
          </div>
        ) : null}
        {visibleCustom.map((attr) => {
          const name = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
          const locked = attr.access_control.portal_ui === "readonly";
          const selected = attr.id === selectedId;
          const sampleValue =
            attr.type === "enum"
              ? attr.enum?.[0] ??
                renderToString("UserProfile.preview.not-provided")
              : renderToString("UserProfile.preview.sample-value");
          return (
            <div
              key={attr.id}
              data-up-preview={attr.id}
              className={cn(styles.adminField, selected && styles.isSelected)}
              onClick={() => onSelect(attr.id)}
            >
              <span>{name}</span>
              {attr.type === "enum" ? (
                <div
                  className={cn(styles.adminValue, locked && styles.isLocked)}
                  aria-hidden="true"
                >
                  <span>{sampleValue}</span>
                  <ChevronDownIcon width={14} height={14} />
                </div>
              ) : (
                <div
                  className={cn(styles.adminValue, locked && styles.isLocked)}
                >
                  {sampleValue}
                </div>
              )}
            </div>
          );
        })}

        {visibleStandard.length === 0 && visibleCustom.length === 0 ? (
          <p className={styles.profileEmpty}>
            <FormattedMessage
              id={
                filterGroups.length > 0
                  ? "UserProfile.empty.search"
                  : "UserProfile.preview.portal.empty"
              }
            />
          </p>
        ) : null}
      </div>
      <HiddenPreviewBlock
        items={hiddenItems}
        selectedId={selectedId}
        onSelect={onSelect}
      />
    </div>
  );
}

type UserInfoLine =
  | { kind: "open"; claim?: string }
  | { kind: "close"; depth: number }
  | {
      kind: "claim";
      depth: number;
      id?: string;
      claim: string;
      formatId: string;
    };

function TokenBearerPreview({
  selectedId,
  onSelect,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement {
  const { renderToString } = useContext(Context);

  const standardRows = STANDARD_ATTRIBUTES.filter((item) =>
    matchesFilterGroups(
      standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS,
      filterGroups
    )
  ).map((item) => {
    const access = standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS;
    return {
      id: item.pointer,
      claim: item.claim,
      formatId: item.formatId,
      label: renderToString(item.nameId),
      hidden: access.bearer === "hidden",
    };
  });

  const customRows = customAttributes
    .filter((attr) => matchesFilterGroups(attr.access_control, filterGroups))
    .map((attr) => {
      const name = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
      return {
        id: attr.id,
        claim: name,
        formatId: CUSTOM_CLAIM_FORMAT_ID[attr.type],
        label: name,
        hidden: attr.access_control.bearer === "hidden",
      };
    });

  const rows = [...standardRows, ...customRows];
  const visible = rows.filter((row) => !row.hidden);
  const hidden = rows.filter((row) => row.hidden);
  const visibleCustom = customRows.filter((row) => !row.hidden);

  // Mirrors IDTokenIssuer.GetUserInfo: custom attributes nest under one claim.
  const lines: UserInfoLine[] = [
    { kind: "open" },
    {
      kind: "claim",
      depth: 1,
      claim: "sub",
      formatId: "UserProfile.preview.format.string",
    },
    ...standardRows
      .filter((row) => !row.hidden)
      .map(
        (row): UserInfoLine => ({
          kind: "claim",
          depth: 1,
          id: row.id,
          claim: row.claim,
          formatId: row.formatId,
        })
      ),
    {
      kind: "claim",
      depth: 1,
      claim: "updated_at",
      formatId: "UserProfile.preview.format.number",
    },
    ...(visibleCustom.length > 0
      ? [
          { kind: "open", claim: "custom_attributes" } as const,
          ...visibleCustom.map(
            (row): UserInfoLine => ({
              kind: "claim",
              depth: 2,
              id: row.id,
              claim: row.claim,
              formatId: row.formatId,
            })
          ),
          { kind: "close", depth: 1 } as const,
        ]
      : []),
    { kind: "close", depth: 0 },
  ];

  if (filterGroups.length > 0 && visible.length === 0 && hidden.length === 0) {
    return (
      <div className={styles.userinfo}>
        <div className={styles.userinfoCard}>
          <div className={styles.userinfoTitle}>
            <FormattedMessage id="UserProfile.preview.app.userinfo" />
          </div>
          <p className={styles.profileEmpty}>
            <FormattedMessage id="UserProfile.empty.search" />
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className={styles.userinfo}>
      <div className={styles.userinfoCard}>
        <div className={styles.userinfoTitle}>
          <FormattedMessage id="UserProfile.preview.app.userinfo" />
        </div>
        <pre className={styles.userinfoPre}>
          <code>
            {lines.map((line, idx) => {
              const next = lines[idx + 1] as UserInfoLine | undefined;
              const comma =
                next != null &&
                next.kind !== "close" &&
                (line.kind === "claim" ||
                  (line.kind === "close" && line.depth > 0))
                  ? ","
                  : "";
              const lineNum = <span className={styles.lineNum}>{idx + 1}</span>;
              if (line.kind === "open") {
                return (
                  <span key={idx} className={styles.codeLine}>
                    {lineNum}
                    <span className={styles.lineBody}>
                      {line.claim != null ? (
                        <>
                          {"  "}
                          <span className={styles.tokKey}>
                            &quot;{line.claim}&quot;
                          </span>
                          <span className={styles.tokPunc}>: </span>
                        </>
                      ) : null}
                      <span className={styles.tokPunc}>{"{"}</span>
                    </span>
                  </span>
                );
              }
              if (line.kind === "close") {
                return (
                  <span key={idx} className={styles.codeLine}>
                    {lineNum}
                    <span className={styles.lineBody}>
                      {"  ".repeat(line.depth)}
                      <span className={styles.tokPunc}>{"}"}</span>
                      {comma}
                    </span>
                  </span>
                );
              }
              const { id } = line;
              const selected = id != null && id === selectedId;
              return (
                <span
                  key={idx}
                  data-up-preview={id}
                  className={cn(
                    styles.codeLine,
                    id != null && styles.codeLinePickable,
                    selected && styles.isSelected
                  )}
                  onClick={id != null ? () => onSelect(id) : undefined}
                >
                  {lineNum}
                  <span className={styles.lineBody}>
                    {"  ".repeat(line.depth)}
                    <span className={styles.tokKey}>
                      &quot;{line.claim}&quot;
                    </span>
                    <span className={styles.tokPunc}>: </span>
                    <span className={styles.tokType}>
                      &quot;{renderToString(line.formatId)}&quot;
                    </span>
                    {comma}
                  </span>
                </span>
              );
            })}
          </code>
        </pre>
      </div>

      {hidden.length > 0 ? (
        <div className={styles.userinfoCard}>
          <div className={styles.userinfoTitle}>
            <FormattedMessage id="user-profile.access-control-level.hidden" />
          </div>
          <div className={styles.hiddenList}>
            {hidden.map((row) => (
              <div
                key={row.id}
                data-up-preview={row.id}
                className={cn(
                  styles.hiddenRow,
                  row.id === selectedId && styles.isSelected
                )}
                onClick={() => onSelect(row.id)}
              >
                <span className={styles.hiddenClaim}>{row.claim}</span>
                <span className={styles.hiddenType}>
                  <FormattedMessage id={row.formatId} />
                </span>
                <span className={styles.hiddenLabel}>{row.label}</span>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}

function EndUserListPreview({
  selectedId,
  onSelect,
  onOpen,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
  onOpen: (id: string, attributeId: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const pictureLevel = standardAccess["/picture"].end_user;
  const pictureOn =
    pictureLevel !== "hidden" &&
    matchesFilterGroups(standardAccess["/picture"], filterGroups);

  const rows = END_USER_CATEGORIES.flatMap((category) => {
    const visible = category.pointers.filter(
      (p) =>
        standardAccess[p].end_user !== "hidden" &&
        matchesFilterGroups(standardAccess[p], filterGroups)
    );
    if (visible.length === 0) return [];
    const summaryPointer = visible.includes(category.summaryPointer)
      ? category.summaryPointer
      : visible[0];
    const value = SAMPLE_STANDARD_VALUES[summaryPointer] ?? "";
    return [
      {
        category,
        summaryPointer,
        summary: value || renderToString("UserProfile.preview.not-provided"),
        empty: !value,
      },
    ];
  });

  const visibleCustom = customAttributes.filter(
    (attr) =>
      attr.access_control.end_user !== "hidden" &&
      matchesFilterGroups(attr.access_control, filterGroups)
  );
  const hiddenItems: { id: string; name: string }[] = [
    ...STANDARD_ATTRIBUTES.filter(
      (item) =>
        standardAccess[item.pointer].end_user === "hidden" &&
        matchesFilterGroups(standardAccess[item.pointer], filterGroups)
    ).map((item) => ({
      id: item.pointer,
      name: item.claim,
    })),
    ...customAttributes
      .filter(
        (attr) =>
          attr.access_control.end_user === "hidden" &&
          matchesFilterGroups(attr.access_control, filterGroups)
      )
      .map((attr) => ({
        id: attr.id,
        name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
      })),
  ];

  return (
    <div className={styles.profileCard}>
      <div role="heading" aria-level={2} className={styles.profileCardHeading}>
        <FormattedMessage id="UserDetails.user-profile.header" />
      </div>
      <div className={styles.avatarWrap}>
        <div
          data-up-preview={pictureOn ? "/picture" : undefined}
          className={cn(
            styles.avatarSlot,
            selectedId === "/picture" && pictureOn && styles.isSelected
          )}
          onClick={pictureOn ? () => onSelect("/picture") : undefined}
        >
          <span className={styles.avatar}>J</span>
          {pictureLevel === "readwrite" ? (
            <span className={styles.editPhoto} aria-hidden="true">
              <Pencil2Icon width={14} height={14} />
            </span>
          ) : null}
        </div>
      </div>

      {rows.map(({ category, summaryPointer, summary, empty }, index) => (
        <div key={category.id}>
          {index > 0 ? <div className={styles.hairline} /> : null}
          <button
            type="button"
            data-up-preview={
              category.pointers.includes(selectedId) ? selectedId : undefined
            }
            className={cn(
              styles.profileRow,
              category.pointers.includes(selectedId) && styles.isSelected
            )}
            onClick={() => {
              onSelect(summaryPointer);
              onOpen(category.id, summaryPointer);
            }}
          >
            <span>
              <FormattedMessage id={category.labelId} />
            </span>
            <span
              className={cn(styles.profileRowValue, empty && styles.isEmpty)}
            >
              {summary}
            </span>
            <ChevronRightIcon width={16} height={16} />
          </button>
        </div>
      ))}

      {visibleCustom.map((attr, index) => {
        const name = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
        return (
          <div key={attr.id}>
            {rows.length > 0 || index > 0 ? (
              <div className={styles.hairline} />
            ) : null}
            <button
              type="button"
              data-up-preview={attr.id}
              className={cn(
                styles.profileRow,
                attr.id === selectedId && styles.isSelected
              )}
              onClick={() => {
                onSelect(attr.id);
                onOpen(`custom:${attr.id}`, attr.id);
              }}
            >
              <span>{name}</span>
              <span className={styles.profileRowValue}>
                <FormattedMessage id="UserProfile.preview.sample-value" />
              </span>
              <ChevronRightIcon width={16} height={16} />
            </button>
          </div>
        );
      })}

      {rows.length === 0 && visibleCustom.length === 0 ? (
        <p className={styles.profileEmpty}>
          <FormattedMessage
            id={
              filterGroups.length > 0
                ? "UserProfile.empty.search"
                : "UserProfile.preview.end-user.empty"
            }
          />
        </p>
      ) : null}
      <HiddenPreviewBlock
        items={hiddenItems}
        selectedId={selectedId}
        onSelect={onSelect}
      />
    </div>
  );
}

function EndUserDetailPreview({
  selectedId,
  onSelect,
  categoryId,
  onBack,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
  categoryId: string;
  onBack: () => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement | null {
  if (categoryId.startsWith("custom:")) {
    const id = categoryId.slice("custom:".length);
    const attr = customAttributes.find((item) => item.id === id);
    if (
      !attr ||
      attr.access_control.end_user === "hidden" ||
      !matchesFilterGroups(attr.access_control, filterGroups)
    )
      return null;
    const name = parseJSONPointer(attr.pointer)[0] ?? attr.pointer;
    const locked = attr.access_control.end_user !== "readwrite";
    return (
      <div className={styles.profileCard}>
        <div className={styles.detailHead}>
          <button type="button" className={styles.backBtn} onClick={onBack}>
            <ChevronLeftIcon width={16} height={16} />
            <FormattedMessage id="back" />
          </button>
          <div role="heading" aria-level={2} className={styles.detailHeading}>
            {name}
          </div>
          <span />
        </div>
        <div className={styles.detailFields}>
          <div
            data-up-preview={attr.id}
            className={cn(
              styles.euField,
              attr.id === selectedId && styles.isSelected
            )}
            onClick={() => onSelect(attr.id)}
          >
            <div className={styles.euLabel}>{name}</div>
            <div className={locked ? styles.euReadonly : styles.euStatic}>
              <FormattedMessage id="UserProfile.preview.sample-value" />
            </div>
          </div>
        </div>
      </div>
    );
  }

  const category = END_USER_CATEGORIES.find((item) => item.id === categoryId);
  if (!category) return null;
  const visible = category.pointers
    .filter(
      (p) =>
        standardAccess[p].end_user !== "hidden" &&
        matchesFilterGroups(standardAccess[p], filterGroups)
    )
    .map((p) => STANDARD_ATTRIBUTE_BY_POINTER[p]);

  return (
    <div className={styles.profileCard}>
      <div className={styles.detailHead}>
        <button type="button" className={styles.backBtn} onClick={onBack}>
          <ChevronLeftIcon width={16} height={16} />
          <FormattedMessage id="back" />
        </button>
        <div role="heading" aria-level={2} className={styles.detailHeading}>
          <FormattedMessage id={category.labelId} />
        </div>
        <span />
      </div>
      <div className={styles.detailFields}>
        {visible.length === 0 ? (
          <p className={styles.profileEmpty}>
            <FormattedMessage id="UserProfile.preview.end-user.category-empty" />
          </p>
        ) : null}
        {visible.map((item) => {
          const level = standardAccess[item.pointer].end_user;
          const locked = level !== "readwrite";
          const value = SAMPLE_STANDARD_VALUES[item.pointer] ?? "";
          const selected = item.pointer === selectedId;

          if (item.kind === "gender") {
            return (
              <div
                key={item.pointer}
                data-up-preview={item.pointer}
                className={cn(styles.euField, selected && styles.isSelected)}
                onClick={() => onSelect(item.pointer)}
              >
                <div className={styles.genderList}>
                  {[
                    "UserProfile.preview.not-provided",
                    "UserProfile.preview.gender.female",
                    "UserProfile.preview.gender.male",
                    "UserProfile.group.custom.name",
                  ].map((labelId, idx) => (
                    <label key={labelId} className={styles.genderOption}>
                      <span>
                        <FormattedMessage id={labelId} />
                      </span>
                      <input
                        type="radio"
                        name="up-preview-gender"
                        checked={idx === 0}
                        disabled={locked}
                        readOnly={true}
                      />
                    </label>
                  ))}
                </div>
              </div>
            );
          }

          if (item.kind === "date") {
            return (
              <div
                key={item.pointer}
                data-up-preview={item.pointer}
                className={cn(styles.euField, selected && styles.isSelected)}
                onClick={() => onSelect(item.pointer)}
              >
                <div
                  className={cn(
                    styles.euDateInput,
                    locked && styles.euReadonly
                  )}
                >
                  <span className={value ? undefined : styles.isEmpty}>
                    {value || "YYYY / MM / DD"}
                  </span>
                </div>
              </div>
            );
          }

          if (item.kind === "select") {
            return (
              <div
                key={item.pointer}
                data-up-preview={item.pointer}
                className={cn(styles.euField, selected && styles.isSelected)}
                onClick={() => onSelect(item.pointer)}
              >
                <div
                  className={cn(
                    styles.euDateInput,
                    locked && styles.euReadonly
                  )}
                >
                  <span className={value ? undefined : styles.isEmpty}>
                    {value || (
                      <FormattedMessage id="UserProfile.preview.not-provided" />
                    )}
                  </span>
                  <ChevronDownIcon width={16} height={16} />
                </div>
              </div>
            );
          }

          return (
            <div
              key={item.pointer}
              data-up-preview={item.pointer}
              className={cn(styles.euField, selected && styles.isSelected)}
              onClick={() => onSelect(item.pointer)}
            >
              <div className={styles.euLabel}>
                <FormattedMessage id={item.endUserLabelId} />
              </div>
              <div className={locked ? styles.euReadonly : styles.euStatic}>
                {value}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function AccessOverviewTable({
  selectedId,
  onSelect,
  standardAccess,
  customAttributes,
  filterGroups,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
  filterGroups: ProfileGroupId[];
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const selectedRef = useRef<HTMLTableRowElement>(null);

  useEffect(() => {
    selectedRef.current?.scrollIntoView({ block: "nearest" });
  }, [selectedId]);

  const sections = [
    ...STANDARD_SECTIONS.map((section) => ({
      id: section.id,
      label: renderToString(section.labelId),
      rows: STANDARD_ATTRIBUTES.filter(
        (item) =>
          item.section === section.id &&
          matchesFilterGroups(
            standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS,
            filterGroups
          )
      ).map((item) => ({
        id: item.pointer,
        name: renderToString(item.nameId),
        access: standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS,
      })),
    })),
    {
      id: "custom",
      label: renderToString("UserProfile.tab.custom"),
      rows: customAttributes
        .filter((attr) =>
          matchesFilterGroups(attr.access_control, filterGroups)
        )
        .map((attr) => ({
          id: attr.id,
          name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
          access: attr.access_control,
        })),
    },
  ].filter((section) => section.rows.length > 0);

  return (
    <div className={styles.summary}>
      <div className={styles.summaryScroll}>
        <table className={styles.summaryTable}>
          <thead>
            <tr>
              <th>
                <FormattedMessage id="UserProfile.overview.column.attribute" />
              </th>
              {ROLES.map((role) => (
                <th key={role}>
                  <FormattedMessage id={ROLE_LABEL_ID[role]} />
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {sections.map((section) => (
              <Fragment key={section.id}>
                <tr className={styles.summaryCat}>
                  <td colSpan={4}>{section.label}</td>
                </tr>
                {section.rows.map((row) => {
                  const off = isAllHidden(row.access);
                  const groupId = profileGroupFor(row.access);
                  const group = PROFILE_GROUPS.find(
                    (item) => item.id === groupId
                  );
                  const selected = row.id === selectedId;
                  return (
                    <tr
                      key={row.id}
                      ref={selected ? selectedRef : undefined}
                      className={cn(
                        styles.summaryRow,
                        selected && styles.summaryRowSelected,
                        off && styles.summaryRowOff
                      )}
                      onClick={() => onSelect(row.id)}
                    >
                      <td className={styles.summaryAttr}>
                        <div className={styles.summaryName}>{row.name}</div>
                        <div className={styles.summaryGroup}>
                          {group ? (
                            <>
                              <GroupGlyph id={group.id} />
                              <FormattedMessage id={group.nameId} />
                            </>
                          ) : (
                            <FormattedMessage id="UserProfile.group.custom.name" />
                          )}
                        </div>
                      </td>
                      {ROLES.map((role) => (
                        <td
                          key={role}
                          className={cn(
                            styles.summaryLevel,
                            summaryLevelToneClass(row.access[role])
                          )}
                        >
                          <span className={styles.summaryRole}>
                            <FormattedMessage id={ROLE_LABEL_ID[role]} />
                          </span>
                          <span className={styles.summaryLevelText}>
                            <FormattedMessage
                              id={LEVEL_LABEL_ID[row.access[role]]}
                            />
                          </span>
                        </td>
                      ))}
                    </tr>
                  );
                })}
              </Fragment>
            ))}
          </tbody>
        </table>
        {sections.length === 0 ? (
          <p className={styles.profileEmpty}>
            <FormattedMessage id="UserProfile.empty.search" />
          </p>
        ) : null}
      </div>
    </div>
  );
}
