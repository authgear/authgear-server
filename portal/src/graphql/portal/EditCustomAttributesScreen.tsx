import React, { useCallback, useContext, useMemo, useState } from "react";
import { Navigate, useParams } from "react-router-dom";
import cn from "classnames";
import { produce } from "immer";
import { ChevronLeftIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import FormContainer from "../../FormContainer";
import { useFormContainerBaseContext } from "../../FormContainerBase";
import Link from "../../Link";
import ShowError from "../../ShowError";
import ShowLoading from "../../ShowLoading";
import {
  AppConfigFormModel,
  useAppConfigForm,
} from "../../hook/useAppConfigForm";
import {
  TranslationValuesForm,
  combineForms,
  useTranslationValuesForm,
} from "../../hook/useTranslationValuesForm";
import { PortalAPIAppConfig } from "../../types";
import EditCustomAttributeForm, {
  CustomAttributeDraft,
  writePatternMessage,
} from "../../EditCustomAttributeForm";
import {
  constraintsFromDraft,
  draftFromConstraints,
  patternErrorKey,
} from "../../util/stringConstraints";
import { parseJSONPointer } from "../../util/jsonpointer";
import {
  UnsavedAttributeChip,
  UserProfileUnsavedBar,
} from "./userProfile/UserProfileUnsavedBar";
import styles from "./userProfile/UserProfileSubpage.module.css";

interface CustomAttributeEntry {
  id: string;
  draft: CustomAttributeDraft;
  patternMessage: string | null;
}

interface FormState {
  entries: CustomAttributeEntry[];
}

function constructFormState(config: PortalAPIAppConfig): FormState {
  const attrs = config.user_profile?.custom_attributes?.attributes ?? [];
  return {
    entries: attrs.map((c) => ({
      id: c.id,
      draft: {
        pointer: c.pointer,
        type: c.type,
        minimum: c.minimum != null ? String(c.minimum) : "",
        maximum: c.maximum != null ? String(c.maximum) : "",
        enum: c.enum ?? [],
        constraints: draftFromConstraints(c),
      },
      patternMessage: null,
    })),
  };
}

function constructConfig(
  rawConfig: PortalAPIAppConfig,
  _initialState: FormState,
  currentState: FormState
): PortalAPIAppConfig {
  return produce(rawConfig, (draft) => {
    const attrs = draft.user_profile?.custom_attributes?.attributes;
    if (!attrs) return;
    currentState.entries.forEach((entry, idx) => {
      if (idx >= attrs.length) return;
      const c = attrs[idx];
      c.pointer = entry.draft.pointer;
      if (entry.draft.type !== "") {
        c.type = entry.draft.type;
      }
      if (entry.draft.minimum === "") {
        c.minimum = undefined;
      } else {
        const minimum = parseFloat(entry.draft.minimum);
        if (!isNaN(minimum)) c.minimum = minimum;
      }
      if (entry.draft.maximum === "") {
        c.maximum = undefined;
      } else {
        const maximum = parseFloat(entry.draft.maximum);
        if (!isNaN(maximum)) c.maximum = maximum;
      }
      c.enum = c.type === "enum" ? entry.draft.enum : undefined;
      if (c.type === "string") {
        const constraints = constraintsFromDraft(entry.draft.constraints);
        c.min_length = constraints.min_length;
        c.max_length = constraints.max_length;
        c.allowed_characters = constraints.allowed_characters;
        c.pattern = constraints.pattern;
      } else {
        c.min_length = undefined;
        c.max_length = undefined;
        c.allowed_characters = undefined;
        c.pattern = undefined;
      }
    });
  });
}

function EditCustomAttributesScreenContent({
  form,
  translations,
}: {
  form: AppConfigFormModel<FormState>;
  translations: TranslationValuesForm;
}): React.ReactElement {
  const { appID } = useParams() as { appID: string };
  const { renderToString } = useContext(Context);
  const { canSave, canReset, isUpdating, getIsDirty, onSave, onReset } =
    useFormContainerBaseContext();
  const isDirty = useMemo(() => getIsDirty(), [getIsDirty]);

  const [selectedId, setSelectedId] = useState<string>(
    form.state.entries[0]?.id ?? ""
  );

  const activeIndex = Math.max(
    0,
    form.state.entries.findIndex((e) => e.id === selectedId)
  );
  const activeEntry = form.state.entries[activeIndex];
  const initialActiveEntry = form.initialState.entries[activeIndex];

  const isEntryDirty = useCallback(
    (idx: number): boolean => {
      const cur = form.state.entries[idx];
      const init = form.initialState.entries[idx];
      return (
        JSON.stringify(cur.draft) !== JSON.stringify(init.draft) ||
        cur.patternMessage != null
      );
    },
    [form.state.entries, form.initialState.entries]
  );

  const unsavedChips = useMemo<UnsavedAttributeChip[]>(() => {
    return form.state.entries
      .map((entry, idx) => ({ entry, idx }))
      .filter(({ idx }) => isEntryDirty(idx))
      .map(({ entry }) => ({
        id: entry.id,
        name: parseJSONPointer(entry.draft.pointer)[0] ?? entry.draft.pointer,
      }));
  }, [form.state.entries, isEntryDirty]);

  const savedPatternMessage = translations.getInitialValue(
    patternErrorKey("custom", initialActiveEntry.draft.pointer)
  );
  const activePatternMessage =
    activeEntry.patternMessage ?? savedPatternMessage;

  const handleChangeDraft = (draft: CustomAttributeDraft) => {
    writePatternMessage(
      translations,
      initialActiveEntry.draft.pointer,
      draft,
      activePatternMessage
    );
    form.setState((prev) => ({
      entries: prev.entries.map((item, idx) =>
        idx === activeIndex ? { ...item, draft } : item
      ),
    }));
  };

  const handlePatternMessageChange = (patternMessage: string) => {
    writePatternMessage(
      translations,
      initialActiveEntry.draft.pointer,
      activeEntry.draft,
      patternMessage
    );
    form.setState((prev) => ({
      entries: prev.entries.map((item, idx) =>
        idx === activeIndex ? { ...item, patternMessage } : item
      ),
    }));
  };

  const backURL = `/project/${appID}/configuration/user-profile?tab=custom`;

  return (
    <>
      <div className={styles.scroll}>
        <div className={styles.page}>
          <Link to={backURL} className={styles.backLink}>
            <ChevronLeftIcon width={16} height={16} />
            <FormattedMessage id="ScreenNav.user-profile" />
          </Link>

          <div className={styles.pageHead}>
            <div role="heading" aria-level={1} className={styles.pageHeading}>
              <FormattedMessage id="UserProfile.footer.edit-custom-attributes" />
            </div>
            <p className={styles.pageDesc}>
              <FormattedMessage id="UserProfile.edit-custom.description" />
            </p>
          </div>

          <div className={styles.layout}>
            <nav
              className={styles.nav}
              aria-label={renderToString("ScreenNav.custom-attributes")}
            >
              <div className={styles.navGroup}>
                <div className={styles.navGroupTitle}>
                  <FormattedMessage id="ScreenNav.custom-attributes" />
                </div>
                <div className={styles.navList}>
                  {form.state.entries.map((entry, idx) => {
                    const name =
                      parseJSONPointer(entry.draft.pointer)[0] ??
                      entry.draft.pointer;
                    const selected = entry.id === activeEntry.id;
                    const changed = isEntryDirty(idx);
                    return (
                      <button
                        key={entry.id}
                        type="button"
                        className={cn(
                          styles.navItem,
                          selected && styles.navItemSelected
                        )}
                        aria-current={selected ? "true" : undefined}
                        onClick={() => setSelectedId(entry.id)}
                      >
                        <span className={styles.navItemName}>{name}</span>
                        {changed ? (
                          <span
                            className={styles.changedDot}
                            aria-label={renderToString(
                              "UserProfile.unsaved-dot.aria"
                            )}
                          />
                        ) : null}
                      </button>
                    );
                  })}
                </div>
              </div>
            </nav>

            <EditCustomAttributeForm
              key={activeEntry.id}
              index={activeIndex}
              mode="edit"
              draft={activeEntry.draft}
              onChangeDraft={handleChangeDraft}
              patternMessage={activePatternMessage}
              onPatternMessageChange={handlePatternMessageChange}
            />
          </div>
        </div>
      </div>

      <UserProfileUnsavedBar
        visible={isDirty}
        chips={unsavedChips}
        onSelectChip={setSelectedId}
        canSave={canSave}
        canReset={canReset}
        isUpdating={isUpdating}
        onSave={onSave}
        onDiscard={onReset}
      />
    </>
  );
}

const EditCustomAttributesScreen: React.VFC =
  function EditCustomAttributesScreen() {
    const { appID } = useParams() as { appID: string };
    const configForm = useAppConfigForm({
      appID,
      constructFormState,
      constructConfig,
    });
    const translations = useTranslationValuesForm(
      appID,
      configForm.isLoading
        ? null
        : configForm.effectiveConfig.localization?.fallback_language ?? "en"
    );
    const form = combineForms(configForm, translations.form);

    if (form.isLoading) {
      return <ShowLoading />;
    }

    if (form.loadError) {
      return <ShowError error={form.loadError} onRetry={form.reload} />;
    }

    // Reachable by URL even with nothing to edit; the content assumes an entry.
    if (configForm.initialState.entries.length === 0) {
      return (
        <Navigate
          to={`/project/${appID}/configuration/user-profile?tab=custom`}
          replace={true}
        />
      );
    }

    return (
      <FormContainer form={form} className={styles.form}>
        <EditCustomAttributesScreenContent
          form={configForm}
          translations={translations}
        />
      </FormContainer>
    );
  };

export default EditCustomAttributesScreen;
