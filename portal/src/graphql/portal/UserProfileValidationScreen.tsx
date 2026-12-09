import React, { useCallback, useContext, useMemo, useState } from "react";
import { useParams } from "react-router-dom";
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
import {
  PortalAPIAppConfig,
  StandardAttributesValidationConfig,
} from "../../types";
import { StringConstraintsFields } from "../../StringConstraintsFields";
import {
  ADDRESS_VALIDATION_POINTERS,
  StringConstraintsDraft,
  applyValidationUpdates,
  constraintsFromDraft,
  draftFromConstraints,
  patternErrorKey,
} from "../../util/stringConstraints";
import {
  UnsavedAttributeChip,
  UserProfileUnsavedBar,
} from "./userProfile/UserProfileUnsavedBar";
import {
  STANDARD_ATTRIBUTES,
  STANDARD_SECTIONS,
  VALIDATABLE_POINTERS,
} from "./userProfile/model";
import styles from "./userProfile/UserProfileSubpage.module.css";

interface FormState {
  validation: StandardAttributesValidationConfig[];
}

function constructFormState(config: PortalAPIAppConfig): FormState {
  return {
    validation: config.user_profile?.standard_attributes?.validation ?? [],
  };
}

function constructConfig(
  rawConfig: PortalAPIAppConfig,
  _initialState: FormState,
  currentState: FormState
): PortalAPIAppConfig {
  return produce(rawConfig, (draft) => {
    draft.user_profile ??= {};
    draft.user_profile.standard_attributes ??= {};
    draft.user_profile.standard_attributes.validation =
      currentState.validation.length > 0 ? currentState.validation : undefined;
  });
}

const ADDRESS_PART_LABEL_IDS: Record<string, string> = {
  "/address/formatted": "StandardAttributeValidationDialog.address.formatted",
  "/address/street_address":
    "StandardAttributeValidationDialog.address.street_address",
  "/address/locality": "StandardAttributeValidationDialog.address.locality",
  "/address/region": "StandardAttributeValidationDialog.address.region",
  "/address/postal_code":
    "StandardAttributeValidationDialog.address.postal_code",
};

function pointersOf(rowPointer: string): readonly string[] {
  return rowPointer === "/address" ? ADDRESS_VALIDATION_POINTERS : [rowPointer];
}

function sameDraft(
  a: StringConstraintsDraft,
  b: StringConstraintsDraft
): boolean {
  return (
    a.minLength === b.minLength &&
    a.maxLength === b.maxLength &&
    a.pattern === b.pattern &&
    a.allowedCharacters.length === b.allowedCharacters.length &&
    a.allowedCharacters.every((c) => b.allowedCharacters.includes(c))
  );
}

function UserProfileValidationScreenContent({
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

  const sections = useMemo(
    () =>
      STANDARD_SECTIONS.map((section) => ({
        id: section.id,
        labelId: section.labelId,
        fields: STANDARD_ATTRIBUTES.filter(
          (item) =>
            item.section === section.id &&
            VALIDATABLE_POINTERS.has(item.pointer)
        ),
      })).filter((section) => section.fields.length > 0),
    []
  );

  const allFields = useMemo(
    () => sections.flatMap((section) => section.fields),
    [sections]
  );

  const [selectedPointer, setSelectedPointer] = useState<string>(
    allFields[0]?.pointer ?? "/name"
  );
  const [addressPart, setAddressPart] = useState<string>(
    ADDRESS_VALIDATION_POINTERS[0]
  );

  const activeField =
    allFields.find((f) => f.pointer === selectedPointer) ?? allFields[0];
  const isAddress = activeField.pointer === "/address";
  const activeValidationPointer = isAddress ? addressPart : activeField.pointer;

  const isFieldDirty = useCallback(
    (rowPointer: string): boolean => {
      const pointers = pointersOf(rowPointer);
      return pointers.some((p) => {
        const cur = draftFromConstraints(
          form.state.validation.find((v) => v.pointer === p)
        );
        const init = draftFromConstraints(
          form.initialState.validation.find((v) => v.pointer === p)
        );
        if (!sameDraft(cur, init)) return true;
        const key = patternErrorKey("standard", p);
        return translations.getValue(key) !== translations.getInitialValue(key);
      });
    },
    [form.state.validation, form.initialState.validation, translations]
  );

  const unsavedChips = useMemo<UnsavedAttributeChip[]>(() => {
    return allFields
      .filter((f) => isFieldDirty(f.pointer))
      .map((f) => ({
        id: f.pointer,
        name: renderToString(f.nameId),
      }));
  }, [allFields, isFieldDirty, renderToString]);

  const currentDraft = draftFromConstraints(
    form.state.validation.find((v) => v.pointer === activeValidationPointer)
  );
  const currentMessage = translations.getValue(
    patternErrorKey("standard", activeValidationPointer)
  );

  const handleChangeDraft = (next: StringConstraintsDraft) => {
    const constraints = constraintsFromDraft(next);
    form.setState((prev) => ({
      ...prev,
      validation: applyValidationUpdates(prev.validation, [
        { pointer: activeValidationPointer, constraints },
      ]),
    }));
    if (next.pattern === "") {
      translations.setValue(
        patternErrorKey("standard", activeValidationPointer),
        ""
      );
    }
  };

  const handleChangeMessage = (message: string) => {
    translations.setValue(
      patternErrorKey("standard", activeValidationPointer),
      message
    );
  };

  const backURL = `/project/${appID}/configuration/user-profile`;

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
              <FormattedMessage id="StandardAttributesConfigurationScreen.validation.menu" />
            </div>
            <p className={styles.pageDesc}>
              <FormattedMessage id="UserProfile.validation.description" />
            </p>
          </div>

          <div className={styles.layout}>
            <nav
              className={styles.nav}
              aria-label={renderToString("UserProfile.validation.nav.aria")}
            >
              {sections.map((section) => (
                <div key={section.id} className={styles.navGroup}>
                  <div className={styles.navGroupTitle}>
                    <FormattedMessage id={section.labelId} />
                  </div>
                  <div className={styles.navList}>
                    {section.fields.map((field) => {
                      const selected = field.pointer === activeField.pointer;
                      const changed = isFieldDirty(field.pointer);
                      return (
                        <button
                          key={field.pointer}
                          type="button"
                          className={cn(
                            styles.navItem,
                            selected && styles.navItemSelected
                          )}
                          aria-current={selected ? "true" : undefined}
                          onClick={() => setSelectedPointer(field.pointer)}
                        >
                          <span className={styles.navItemName}>
                            <FormattedMessage id={field.nameId} />
                          </span>
                          {changed ? <span
                              className={styles.changedDot}
                              aria-label={renderToString(
                                "UserProfile.unsaved-dot.aria"
                              )}
                            /> : null}
                        </button>
                      );
                    })}
                  </div>
                </div>
              ))}
            </nav>

            <section className={styles.panel}>
              <div className={styles.panelHead}>
                <div
                  role="heading"
                  aria-level={2}
                  className={styles.panelHeading}
                >
                  <FormattedMessage
                    id="UserProfile.validation.card.title"
                    values={{ name: renderToString(activeField.nameId) }}
                  />
                </div>
                  <p>
                    <FormattedMessage id="StringConstraintsFields.description" />
                  </p>
                </div>
                <div className={styles.panelBody}>
                  {isAddress ? <div
                      className={styles.tabs}
                      role="tablist"
                      aria-label={renderToString(
                        "UserProfile.validation.address-part.aria"
                      )}
                    >
                      {ADDRESS_VALIDATION_POINTERS.map((part) => (
                        <button
                          key={part}
                          type="button"
                          role="tab"
                          className={styles.tab}
                          aria-selected={addressPart === part}
                          onClick={() => setAddressPart(part)}
                        >
                          <FormattedMessage id={ADDRESS_PART_LABEL_IDS[part]} />
                        </button>
                      ))}
                    </div> : null}
                  <StringConstraintsFields
                    key={activeValidationPointer}
                    parentJSONPointer={(() => {
                      const idx = form.state.validation.findIndex(
                        (v) => v.pointer === activeValidationPointer
                      );
                      return idx >= 0
                        ? `/user_profile/standard_attributes/validation/${idx}`
                        : "";
                    })()}
                    draft={currentDraft}
                    onChange={handleChangeDraft}
                    patternMessage={currentMessage}
                    onPatternMessageChange={handleChangeMessage}
                  />
                </div>
              </section>
          </div>
        </div>
      </div>

      <UserProfileUnsavedBar
        visible={isDirty}
        chips={unsavedChips}
        onSelectChip={setSelectedPointer}
        canSave={canSave}
        canReset={canReset}
        isUpdating={isUpdating}
        onSave={onSave}
        onDiscard={onReset}
      />
    </>
  );
}

const UserProfileValidationScreen: React.VFC =
  function UserProfileValidationScreen() {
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

    return (
      <FormContainer form={form} className={styles.form}>
        <UserProfileValidationScreenContent
          form={configForm}
          translations={translations}
        />
      </FormContainer>
    );
  };

export default UserProfileValidationScreen;
