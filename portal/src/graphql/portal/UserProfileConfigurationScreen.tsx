import React, {
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useNavigate, useParams, useSearchParams } from "react-router-dom";
import cn from "classnames";
import { produce } from "immer";
import { EyeOpenIcon, Pencil2Icon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import FormContainer from "../../FormContainer";
import { useFormContainerBaseContext } from "../../FormContainerBase";
import ShowError from "../../ShowError";
import ShowLoading from "../../ShowLoading";
import {
  AppConfigFormModel,
  useAppConfigForm,
} from "../../hook/useAppConfigForm";
import {
  CustomAttributesAttributeConfig,
  PortalAPIAppConfig,
  StandardAttributesAccessControlConfig,
  UserProfileAttributesAccessControl,
} from "../../types";
import { parseJSONPointer } from "../../util/jsonpointer";
import { UserProfileAttributesPanel } from "./userProfile/UserProfileAttributesPanel";
import { UserProfileRightPanel } from "./userProfile/UserProfileRightPanel";
import {
  UnsavedAttributeChip,
  UserProfileUnsavedBar,
} from "./userProfile/UserProfileUnsavedBar";
import {
  ALL_HIDDEN_ACCESS,
  STANDARD_ATTRIBUTES,
  UserProfileRole,
  defaultAccessFor,
  isAllHidden,
  sameAccess,
} from "./userProfile/model";
import styles from "./UserProfileConfigurationScreen.module.css";

interface FormState {
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
}

function constructFormState(config: PortalAPIAppConfig): FormState {
  const stdList = config.user_profile?.standard_attributes?.access_control ?? [];
  const stdMap: Record<string, UserProfileAttributesAccessControl> = {};
  for (const desc of STANDARD_ATTRIBUTES) {
    const found = stdList.find((item) => item.pointer === desc.pointer);
    stdMap[desc.pointer] = found
      ? { ...found.access_control }
      : { ...ALL_HIDDEN_ACCESS };
  }
  const customAttributes = (
    config.user_profile?.custom_attributes?.attributes ?? []
  ).map((attr) => ({
    ...attr,
    access_control: { ...attr.access_control },
  }));
  return {
    standardAccess: stdMap,
    customAttributes,
  };
}

function constructConfig(
  rawConfig: PortalAPIAppConfig,
  _initialState: FormState,
  currentState: FormState,
  _effectiveConfig: PortalAPIAppConfig
): PortalAPIAppConfig {
  return produce(rawConfig, (draft) => {
    draft.user_profile ??= {};
    draft.user_profile.standard_attributes ??= {};
    const nextStd: StandardAttributesAccessControlConfig[] =
      STANDARD_ATTRIBUTES.map((desc) => ({
        pointer: desc.pointer,
        access_control:
          currentState.standardAccess[desc.pointer] ?? ALL_HIDDEN_ACCESS,
      }));
    draft.user_profile.standard_attributes.access_control = nextStd;

    draft.user_profile.custom_attributes ??= {};
    draft.user_profile.custom_attributes.attributes =
      currentState.customAttributes;
  });
}

function UserProfileConfigurationScreenContent({
  form,
}: {
  form: AppConfigFormModel<FormState>;
}): React.ReactElement {
  const { appID } = useParams() as { appID: string };
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { renderToString } = useContext(Context);
  const { canSave, canReset, isUpdating, getIsDirty, onSave, onReset } =
    useFormContainerBaseContext();

  const { state, initialState, setState } = form;
  const isDirty = useMemo(() => getIsDirty(), [getIsDirty]);

  const initialTabParam = searchParams.get("tab");
  const initialSelectedParam = searchParams.get("selected");

  const [activeTab, setActiveTab] = useState<"standard" | "custom">(
    initialTabParam === "custom" ? "custom" : "standard"
  );
  const [selectedId, setSelectedId] = useState<string>(
    initialSelectedParam || STANDARD_ATTRIBUTES[0].pointer
  );
  const [previewRole, setPreviewRole] = useState<UserProfileRole>("portal_ui");
  const [showResult, setShowResult] = useState(false);

  const [managing, setManaging] = useState(false);
  const [manageDraft, setManageDraft] = useState<FormState | null>(null);
  const [manageBaseline, setManageBaseline] = useState<Record<
    string,
    boolean
  > | null>(null);
  const [manageHighlightId, setManageHighlightId] = useState("");
  const manageHighlightTimer = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (manageHighlightTimer.current !== null) {
        window.clearTimeout(manageHighlightTimer.current);
      }
    };
  }, []);

  const clearManageHighlight = useCallback(() => {
    if (manageHighlightTimer.current !== null) {
      window.clearTimeout(manageHighlightTimer.current);
      manageHighlightTimer.current = null;
    }
    setManageHighlightId("");
  }, []);

  const triggerManageHighlight = useCallback((id: string) => {
    if (manageHighlightTimer.current !== null) {
      window.clearTimeout(manageHighlightTimer.current);
    }
    setManageHighlightId(id);
    manageHighlightTimer.current = window.setTimeout(() => {
      manageHighlightTimer.current = null;
      setManageHighlightId("");
    }, 3000);
  }, []);

  const selectAttribute = useCallback(
    (id: string) => {
      setSelectedId(id);
      if (STANDARD_ATTRIBUTES.some((item) => item.pointer === id)) {
        setActiveTab("standard");
      } else if (state.customAttributes.some((attr) => attr.id === id)) {
        setActiveTab("custom");
      }
    },
    [state.customAttributes]
  );

  const handleTabChange = useCallback(
    (next: "standard" | "custom") => {
      setActiveTab(next);
      if (managing) return;
      if (next === "custom") {
        const firstCustom = state.customAttributes.find(
          (attr) => !isAllHidden(attr.access_control)
        );
        if (firstCustom) setSelectedId(firstCustom.id);
      } else if (!STANDARD_ATTRIBUTES.some((item) => item.pointer === selectedId)) {
        const firstStd = STANDARD_ATTRIBUTES.find(
          (item) =>
            !isAllHidden(
              state.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS
            )
        );
        if (firstStd) setSelectedId(firstStd.pointer);
      }
    },
    [managing, state.customAttributes, state.standardAccess, selectedId]
  );

  const handleChangeAccess = useCallback(
    (
      id: string,
      isCustom: boolean,
      next: UserProfileAttributesAccessControl
    ) => {
      setState((prev) => {
        if (!isCustom) {
          return {
            ...prev,
            standardAccess: {
              ...prev.standardAccess,
              [id]: { ...next },
            },
          };
        }
        return {
          ...prev,
          customAttributes: prev.customAttributes.map((attr) =>
            attr.id === id ? { ...attr, access_control: { ...next } } : attr
          ),
        };
      });
    },
    [setState]
  );

  const handleToggleManaged = useCallback(
    (id: string, isCustom: boolean, enabled: boolean) => {
      triggerManageHighlight(id);
      const nextAccess = enabled
        ? defaultAccessFor(isCustom)
        : { ...ALL_HIDDEN_ACCESS };
      setManageDraft((prev) => {
        if (!prev) return prev;
        if (!isCustom) {
          return {
            ...prev,
            standardAccess: {
              ...prev.standardAccess,
              [id]: { ...nextAccess },
            },
          };
        }
        return {
          ...prev,
          customAttributes: prev.customAttributes.map((attr) =>
            attr.id === id
              ? { ...attr, access_control: { ...nextAccess } }
              : attr
          ),
        };
      });
    },
    [triggerManageHighlight]
  );

  const handleReorderCustom = useCallback((fromId: string, toId: string) => {
    setManageDraft((prev) => {
      if (!prev) return prev;
      const fromIdx = prev.customAttributes.findIndex((a) => a.id === fromId);
      const toIdx = prev.customAttributes.findIndex((a) => a.id === toId);
      if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return prev;
      const nextList = prev.customAttributes.slice();
      const [moved] = nextList.splice(fromIdx, 1);
      nextList.splice(toIdx, 0, moved);
      return { ...prev, customAttributes: nextList };
    });
  }, []);

  const handleStartManage = useCallback(() => {
    const baseline: Record<string, boolean> = {};
    for (const item of STANDARD_ATTRIBUTES) {
      baseline[item.pointer] = !isAllHidden(
        state.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS
      );
    }
    for (const attr of state.customAttributes) {
      baseline[attr.id] = !isAllHidden(attr.access_control);
    }
    setManageDraft({
      standardAccess: Object.fromEntries(
        Object.entries(state.standardAccess).map(([k, v]) => [k, { ...v }])
      ),
      customAttributes: state.customAttributes.map((a) => ({
        ...a,
        access_control: { ...a.access_control },
      })),
    });
    clearManageHighlight();
    setManageBaseline(baseline);
    setManaging(true);
  }, [state, clearManageHighlight]);

  const handleApplyManage = useCallback(() => {
    const draft = manageDraft;
    const baseline = manageBaseline;
    clearManageHighlight();
    setManageDraft(null);
    setManageBaseline(null);
    setManaging(false);
    if (!draft || !baseline) return;

    const toggledStandard = new Map<
      string,
      UserProfileAttributesAccessControl
    >();
    for (const item of STANDARD_ATTRIBUTES) {
      const nextAccess =
        draft.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS;
      const nowOn = !isAllHidden(nextAccess);
      if (nowOn !== (baseline[item.pointer] !== false)) {
        toggledStandard.set(item.pointer, { ...nextAccess });
      }
    }

    const toggledCustom = new Map<string, UserProfileAttributesAccessControl>();
    for (const attr of draft.customAttributes) {
      const nowOn = !isAllHidden(attr.access_control);
      if (nowOn !== (baseline[attr.id] !== false)) {
        toggledCustom.set(attr.id, { ...attr.access_control });
      }
    }

    const draftOrder = draft.customAttributes.map((a) => a.id);
    const orderChanged =
      draftOrder.length === state.customAttributes.length &&
      draftOrder.some((id, idx) => state.customAttributes[idx]?.id !== id);

    if (
      toggledStandard.size === 0 &&
      toggledCustom.size === 0 &&
      !orderChanged
    ) {
      return;
    }

    void form.saveOnly((base) => {
      const nextStandardAccess = { ...base.standardAccess };
      for (const [pointer, access] of toggledStandard) {
        nextStandardAccess[pointer] = { ...access };
      }
      const byId = new Map(base.customAttributes.map((a) => [a.id, a]));
      const ordered = orderChanged
        ? draftOrder
            .map((id) => byId.get(id))
            .filter(
              (a): a is CustomAttributesAttributeConfig => a != null
            )
        : base.customAttributes;
      const nextCustomAttributes = ordered.map((attr) => {
        const nextAccess = toggledCustom.get(attr.id);
        return nextAccess
          ? { ...attr, access_control: { ...nextAccess } }
          : attr;
      });
      return {
        standardAccess: nextStandardAccess,
        customAttributes: nextCustomAttributes,
      };
    });
  }, [
    manageDraft,
    manageBaseline,
    state.customAttributes,
    clearManageHighlight,
    form,
  ]);

  const handleCancelManage = useCallback(() => {
    clearManageHighlight();
    setManageDraft(null);
    setManageBaseline(null);
    setManaging(false);
  }, [clearManageHighlight]);

  const displayState = managing && manageDraft ? manageDraft : state;

  const unsavedChips = useMemo<UnsavedAttributeChip[]>(() => {
    const chips: UnsavedAttributeChip[] = [];
    for (const item of STANDARD_ATTRIBUTES) {
      const draft = state.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS;
      const saved =
        initialState.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS;
      if (!sameAccess(draft, saved)) {
        chips.push({
          id: item.pointer,
          name: renderToString(item.nameId),
        });
      }
    }
    const savedCustomById = new Map(
      initialState.customAttributes.map((attr) => [attr.id, attr])
    );
    for (const attr of state.customAttributes) {
      const saved = savedCustomById.get(attr.id);
      if (!saved || !sameAccess(attr.access_control, saved.access_control)) {
        chips.push({
          id: attr.id,
          name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
        });
      }
    }
    return chips;
  }, [state, initialState, renderToString]);

  const baseURL = `/project/${appID}/configuration/user-profile`;

  return (
    <>
      <div className={styles.page}>
        <div className={styles.pageHead}>
          <div className={styles.pageHeadMain}>
            <div role="heading" aria-level={1} className={styles.pageHeading}>
              <FormattedMessage id="ScreenNav.user-profile" />
            </div>
            <p className={styles.pageDesc}>
              <FormattedMessage id="UserProfile.page.description" />
            </p>
          </div>
          <div
            className={styles.viewSwitch}
            role="radiogroup"
            aria-label={renderToString("UserProfile.view-switch.aria-label")}
          >
            <button
              type="button"
              role="radio"
              aria-checked={!showResult}
              className={styles.viewSwitchBtn}
              onClick={() => setShowResult(false)}
            >
              <Pencil2Icon width={15} height={15} aria-hidden="true" />
              <FormattedMessage id="UserProfile.view-switch.edit" />
            </button>
            <button
              type="button"
              role="radio"
              aria-checked={showResult}
              className={styles.viewSwitchBtn}
              onClick={() => setShowResult(true)}
            >
              <EyeOpenIcon width={15} height={15} aria-hidden="true" />
              <FormattedMessage id="UserProfile.view-switch.result" />
            </button>
          </div>
        </div>

        <div className={cn(styles.split, showResult && styles.isResult)}>
          <UserProfileAttributesPanel
            activeTab={activeTab}
            onTabChange={handleTabChange}
            selectedId={selectedId}
            onSelect={selectAttribute}
            standardAccess={displayState.standardAccess}
            savedStandardAccess={initialState.standardAccess}
            customAttributes={displayState.customAttributes}
            savedCustomAttributes={initialState.customAttributes}
            managing={managing}
            manageBaseline={manageBaseline}
            manageHighlightId={manageHighlightId}
            onChangeAccess={handleChangeAccess}
            onToggleManaged={handleToggleManaged}
            onReorderCustom={handleReorderCustom}
            onStartManage={handleStartManage}
            onApplyManage={handleApplyManage}
            onCancelManage={handleCancelManage}
            onHighlightManaged={triggerManageHighlight}
            onAddCustom={() => {
              void navigate(`${baseURL}/custom-attributes/add`);
            }}
            onManageValidation={() => {
              void navigate(`${baseURL}/validation`);
            }}
            onEditCustomAttributes={() => {
              void navigate(`${baseURL}/custom-attributes/edit`);
            }}
          />
          <UserProfileRightPanel
            role={previewRole}
            onRoleChange={setPreviewRole}
            selectedId={managing ? manageHighlightId : selectedId}
            onSelect={selectAttribute}
            standardAccess={displayState.standardAccess}
            customAttributes={displayState.customAttributes}
            showHidden={managing}
          />
        </div>
      </div>

      <UserProfileUnsavedBar
        visible={Boolean(isDirty && !managing)}
        chips={unsavedChips}
        onSelectChip={selectAttribute}
        canSave={canSave}
        canReset={canReset}
        isUpdating={isUpdating}
        onSave={onSave}
        onDiscard={onReset}
      />
    </>
  );
}

const UserProfileConfigurationScreen: React.VFC =
  function UserProfileConfigurationScreen() {
    const { appID } = useParams() as { appID: string };
    const form = useAppConfigForm({
      appID,
      constructFormState,
      constructConfig,
    });

    if (form.isLoading) {
      return <ShowLoading />;
    }

    if (form.loadError) {
      return <ShowError error={form.loadError} onRetry={form.reload} />;
    }

    return (
      <FormContainer form={form} className={styles.form}>
        <UserProfileConfigurationScreenContent form={form} />
      </FormContainer>
    );
  };

export default UserProfileConfigurationScreen;
