import React, { useCallback, useContext, useMemo, useState } from "react";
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
  DEFAULT_FILTER_GROUPS,
  ProfileGroupId,
  STANDARD_ATTRIBUTES,
  UserProfileRole,
  isAllFilterGroups,
  isAllHidden,
  sameAccess,
} from "./userProfile/model";
import styles from "./UserProfileConfigurationScreen.module.css";

interface FormState {
  standardAccess: Record<string, UserProfileAttributesAccessControl>;
  customAttributes: CustomAttributesAttributeConfig[];
}

function constructFormState(config: PortalAPIAppConfig): FormState {
  const stdList =
    config.user_profile?.standard_attributes?.access_control ?? [];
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

    // Do not add an empty list to a config that never had one.
    if (
      currentState.customAttributes.length > 0 ||
      draft.user_profile.custom_attributes?.attributes != null
    ) {
      draft.user_profile.custom_attributes ??= {};
      draft.user_profile.custom_attributes.attributes =
        currentState.customAttributes;
    }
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
  const [selectedId, setSelectedId] = useState<string>(() => {
    const known =
      initialSelectedParam != null &&
      (STANDARD_ATTRIBUTES.some(
        (item) => item.pointer === initialSelectedParam
      ) ||
        state.customAttributes.some(
          (attr) => attr.id === initialSelectedParam
        ));
    return known ? initialSelectedParam : STANDARD_ATTRIBUTES[0].pointer;
  });
  const [selectionSeq, setSelectionSeq] = useState(0);
  const [previewRole, setPreviewRole] = useState<UserProfileRole>("portal_ui");
  const [showResult, setShowResult] = useState(false);
  const [filterGroups, setFilterGroups] = useState<ProfileGroupId[]>(
    () => DEFAULT_FILTER_GROUPS
  );

  const selectAttribute = useCallback(
    (id: string) => {
      setSelectedId(id);
      setSelectionSeq((n) => n + 1);
      const isStandard = STANDARD_ATTRIBUTES.some(
        (item) => item.pointer === id
      );
      if (isStandard) {
        setActiveTab("standard");
      } else if (state.customAttributes.some((attr) => attr.id === id)) {
        setActiveTab("custom");
      }
      const access = isStandard
        ? state.standardAccess[id] ?? ALL_HIDDEN_ACCESS
        : state.customAttributes.find((attr) => attr.id === id)?.access_control;
      if (access && isAllHidden(access)) {
        setFilterGroups((prev) => {
          if (prev.length === 0 || prev.includes("hidden")) {
            return prev;
          }
          const next: ProfileGroupId[] = [...prev, "hidden"];
          return isAllFilterGroups(next) ? [] : next;
        });
      }
    },
    [state.customAttributes, state.standardAccess]
  );

  const handleTabChange = useCallback(
    (next: "standard" | "custom") => {
      setActiveTab(next);
      if (next === "custom") {
        if (state.customAttributes.length > 0) {
          const firstCustom =
            state.customAttributes.find(
              (attr) => !isAllHidden(attr.access_control)
            ) ?? state.customAttributes[0];
          setSelectedId(firstCustom.id);
        }
      } else if (
        !STANDARD_ATTRIBUTES.some((item) => item.pointer === selectedId)
      ) {
        const firstStd =
          STANDARD_ATTRIBUTES.find(
            (item) =>
              !isAllHidden(
                state.standardAccess[item.pointer] ?? ALL_HIDDEN_ACCESS
              )
          ) ?? STANDARD_ATTRIBUTES[0];
        setSelectedId(firstStd.pointer);
      }
    },
    [state.customAttributes, state.standardAccess, selectedId]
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

  const handleReorderCustom = useCallback(
    (fromId: string, toId: string) => {
      setState((prev) => {
        const fromIdx = prev.customAttributes.findIndex((a) => a.id === fromId);
        const toIdx = prev.customAttributes.findIndex((a) => a.id === toId);
        if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return prev;
        const nextList = prev.customAttributes.slice();
        const [moved] = nextList.splice(fromIdx, 1);
        nextList.splice(toIdx, 0, moved);
        return { ...prev, customAttributes: nextList };
      });
    },
    [setState]
  );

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
      initialState.customAttributes.map((attr, index) => [
        attr.id,
        { attr, index },
      ])
    );
    state.customAttributes.forEach((attr, index) => {
      const saved = savedCustomById.get(attr.id);
      if (
        saved?.index !== index ||
        !sameAccess(attr.access_control, saved.attr.access_control)
      ) {
        chips.push({
          id: attr.id,
          name: parseJSONPointer(attr.pointer)[0] ?? attr.pointer,
        });
      }
    });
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
            standardAccess={state.standardAccess}
            savedStandardAccess={initialState.standardAccess}
            customAttributes={state.customAttributes}
            savedCustomAttributes={initialState.customAttributes}
            filterGroups={filterGroups}
            onFilterGroupsChange={setFilterGroups}
            onChangeAccess={handleChangeAccess}
            onReorderCustom={handleReorderCustom}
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
            selectedId={selectedId}
            selectionSeq={selectionSeq}
            onSelect={selectAttribute}
            standardAccess={state.standardAccess}
            customAttributes={state.customAttributes}
            filterGroups={filterGroups}
          />
        </div>
      </div>

      <UserProfileUnsavedBar
        visible={Boolean(isDirty)}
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
