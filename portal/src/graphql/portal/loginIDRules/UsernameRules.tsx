import React, { useCallback, useContext } from "react";
import { Text } from "@radix-ui/themes";
import { produce } from "immer";
import { FormattedMessage, Context } from "../../../intl";
import { LoginIDKeyConfig, LoginIDUsernameConfig } from "../../../types";
import { Resource } from "../../../util/resource";
import { SettingsSectionCard } from "../../../components/v2/SettingsSectionCard/SettingsSectionCard";
import CheckboxWithTooltip from "../../../CheckboxWithTooltip";
import CheckboxWithContentLayout from "../../../CheckboxWithContentLayout";
import CustomTagPicker from "../../../CustomTagPicker";
import { useTagPickerWithNewTags } from "../../../hook/useInput";
import { LabeledCheckbox } from "./LabeledCheckbox";
import {
  ControlList,
  LoginIDRulesFormState,
  LoginIDRulesSetState,
  useLinesValue,
  useOnChangeModifyDisabled,
  useUpdateLinesValue,
  usernameExcludeKeywordsTXTSpecifier,
} from "./shared";

function useUsernameConfigCheckboxOnChange<S extends LoginIDRulesFormState>(
  setState: LoginIDRulesSetState<S>,
  key: keyof LoginIDUsernameConfig
): (checked: boolean) => void {
  const onChange = useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          prev.loginIDUsernameConfig[key] = checked;
        })
      );
    },
    [key, setState]
  );
  return onChange;
}

export interface UsernameRulesProps<S extends LoginIDRulesFormState> {
  resources: Partial<Record<string, Resource>>;
  loginIDKeyConfigsControl: ControlList<LoginIDKeyConfig>;
  loginIDUsernameConfig: Required<LoginIDUsernameConfig>;
  setState: LoginIDRulesSetState<S>;
  // Set when the per-key settings (create, update, delete) can't be saved:
  // the controls are disabled and this says why.
  keySettingsDisabledReason?: React.ReactNode;
}

export function UsernameRules<S extends LoginIDRulesFormState>(
  props: UsernameRulesProps<S>
): React.ReactElement {
  const {
    loginIDUsernameConfig,
    loginIDKeyConfigsControl,
    resources,
    setState,
  } = props;
  const { keySettingsDisabledReason } = props;
  const keySettingsDisabled = keySettingsDisabledReason != null;
  const { renderToString } = useContext(Context);

  const onChangeBlockReservedUsernames = useUsernameConfigCheckboxOnChange(
    setState,
    "block_reserved_usernames"
  );

  const onChangeExcludeKeywordsEnabled = useUsernameConfigCheckboxOnChange(
    setState,
    "exclude_keywords_enabled"
  );
  const {
    selectedItems: excludedKeywords,
    onChange: onChangeExcludedKeywords,
    onResolveSuggestions: onResolveSuggestionsExcludedKeywords,
    onAdd: onAddExcludedKeywords,
  } = useTagPickerWithNewTags(
    useLinesValue(resources, usernameExcludeKeywordsTXTSpecifier),
    useUpdateLinesValue(setState, usernameExcludeKeywordsTXTSpecifier)
  );

  const onChangeCaseSensitive = useUsernameConfigCheckboxOnChange(
    setState,
    "case_sensitive"
  );

  const onChangeASCIIOnly = useUsernameConfigCheckboxOnChange(
    setState,
    "ascii_only"
  );

  const onChangeCreateDisabled = useOnChangeModifyDisabled(
    setState,
    "username",
    "create_disabled"
  );
  const onChangeUpdateDisabled = useOnChangeModifyDisabled(
    setState,
    "username",
    "update_disabled"
  );
  const onChangeDeleteDisabled = useOnChangeModifyDisabled(
    setState,
    "username",
    "delete_disabled"
  );

  return (
    <SettingsSectionCard
      contentClassName="gap-4"
      title={
        <FormattedMessage id="LoginMethodConfigurationScreen.username.title" />
      }
      description={
        <FormattedMessage id="LoginMethodConfigurationScreen.username.description" />
      }
    >
      <LabeledCheckbox
        label={renderToString(
          "LoginIDConfigurationScreen.username.blockReservedUsername"
        )}
        checked={loginIDUsernameConfig.block_reserved_usernames}
        onCheckedChange={onChangeBlockReservedUsernames}
      />
      <CheckboxWithContentLayout>
        <CheckboxWithTooltip
          label={renderToString(
            "LoginIDConfigurationScreen.username.excludeKeywords"
          )}
          checked={loginIDUsernameConfig.exclude_keywords_enabled}
          onCheckedChange={onChangeExcludeKeywordsEnabled}
          tooltipMessageId="LoginIDConfigurationScreen.username.excludeKeywordsTooltipMessage"
        />
        <CustomTagPicker
          inputProps={{
            "aria-label": renderToString(
              "LoginIDConfigurationScreen.username.excludeKeywords"
            ),
          }}
          disabled={!loginIDUsernameConfig.exclude_keywords_enabled}
          selectedItems={excludedKeywords}
          onChange={onChangeExcludedKeywords}
          onResolveSuggestions={onResolveSuggestionsExcludedKeywords}
          onAdd={onAddExcludedKeywords}
        />
      </CheckboxWithContentLayout>
      <LabeledCheckbox
        label={renderToString(
          "LoginIDConfigurationScreen.username.caseSensitive"
        )}
        checked={loginIDUsernameConfig.case_sensitive}
        onCheckedChange={onChangeCaseSensitive}
      />
      <LabeledCheckbox
        label={renderToString("LoginIDConfigurationScreen.username.asciiOnly")}
        checked={loginIDUsernameConfig.ascii_only}
        onCheckedChange={onChangeASCIIOnly}
      />
      <LabeledCheckbox
        label={renderToString(
          "LoginIDConfigurationScreen.username.create-disabled"
        )}
        checked={
          loginIDKeyConfigsControl.find((a) => a.value.type === "username")
            ?.value.create_disabled ?? false
        }
        disabled={keySettingsDisabled}
        onCheckedChange={onChangeCreateDisabled}
      />
      <LabeledCheckbox
        label={renderToString(
          "LoginIDConfigurationScreen.username.update-disabled"
        )}
        checked={
          loginIDKeyConfigsControl.find((a) => a.value.type === "username")
            ?.value.update_disabled ?? false
        }
        disabled={keySettingsDisabled}
        onCheckedChange={onChangeUpdateDisabled}
      />
      <LabeledCheckbox
        label={renderToString(
          "LoginIDConfigurationScreen.username.delete-disabled"
        )}
        checked={
          loginIDKeyConfigsControl.find((a) => a.value.type === "username")
            ?.value.delete_disabled ?? false
        }
        disabled={keySettingsDisabled}
        onCheckedChange={onChangeDeleteDisabled}
      />
      {keySettingsDisabled ? (
        <Text as="p" size="2" color="gray">
          {keySettingsDisabledReason}
        </Text>
      ) : null}
    </SettingsSectionCard>
  );
}
