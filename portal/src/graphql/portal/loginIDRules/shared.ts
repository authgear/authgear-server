import { useCallback, useMemo } from "react";
import { produce } from "immer";
import {
  LoginIDEmailConfig,
  LoginIDKeyConfig,
  LoginIDKeyType,
  LoginIDUsernameConfig,
  PhoneInputConfig,
} from "../../../types";
import {
  DEFAULT_TEMPLATE_LOCALE,
  RESOURCE_EMAIL_DOMAIN_BLOCKLIST,
  RESOURCE_EMAIL_DOMAIN_ALLOWLIST,
  RESOURCE_USERNAME_EXCLUDED_KEYWORDS_TXT,
} from "../../../resources";
import {
  Resource,
  ResourceSpecifier,
  specifierId,
  expandSpecifier,
} from "../../../util/resource";
import { ResourcesFormState } from "../../../hook/useResourceForm";

export interface ControlOf<T> {
  isChecked: boolean;
  isDisabled: boolean;
  value: T;
}

export type ControlList<T> = ControlOf<T>[];

// The part of a form state that the rule bodies read and write.
export interface LoginIDRulesFormState extends ResourcesFormState {
  loginIDKeyConfigsControl: ControlList<LoginIDKeyConfig>;
  loginIDEmailConfig: Required<LoginIDEmailConfig>;
  loginIDUsernameConfig: Required<LoginIDUsernameConfig>;
}

export interface PhoneRulesFormState extends LoginIDRulesFormState {
  phoneInputConfig: Required<PhoneInputConfig>;
}

export type LoginIDRulesSetState<S extends LoginIDRulesFormState> = (
  fn: (state: S) => S
) => void;

function splitByNewline(text: string): string[] {
  return text
    .split(/\r?\n/)
    .map((x) => x.trim())
    .filter(Boolean);
}

function joinByNewline(list: string[]): string {
  return list.join("\n");
}

// email domain lists are not language specific
// so the locale in ResourceSpecifier is not important
export const emailDomainBlocklistSpecifier: ResourceSpecifier = {
  def: RESOURCE_EMAIL_DOMAIN_BLOCKLIST,
  locale: DEFAULT_TEMPLATE_LOCALE,
  extension: null,
};

export const emailDomainAllowlistSpecifier: ResourceSpecifier = {
  def: RESOURCE_EMAIL_DOMAIN_ALLOWLIST,
  locale: DEFAULT_TEMPLATE_LOCALE,
  extension: null,
};

export const usernameExcludeKeywordsTXTSpecifier: ResourceSpecifier = {
  def: RESOURCE_USERNAME_EXCLUDED_KEYWORDS_TXT,
  locale: DEFAULT_TEMPLATE_LOCALE,
  extension: null,
};

export const loginIDRuleSpecifiers: ResourceSpecifier[] = [
  emailDomainBlocklistSpecifier,
  emailDomainAllowlistSpecifier,
  usernameExcludeKeywordsTXTSpecifier,
];

export function useLinesValue(
  resources: Partial<Record<string, Resource>>,
  specifier: ResourceSpecifier
): string[] {
  return useMemo(() => {
    const value = resources[specifierId(specifier)]?.nullableValue;
    if (value == null) {
      return [];
    }
    return splitByNewline(value);
  }, [resources, specifier]);
}

export function useUpdateLinesValue<S extends LoginIDRulesFormState>(
  setState: LoginIDRulesSetState<S>,
  specifier: ResourceSpecifier
): (value: string[]) => void {
  return useCallback(
    (value: string[]) => {
      setState((prev) => {
        const updatedResources = { ...prev.resources };
        const newResource: Resource = {
          specifier,
          path: expandSpecifier(specifier),
          nullableValue: joinByNewline(value),
        };
        updatedResources[specifierId(newResource.specifier)] = newResource;
        return {
          ...prev,
          resources: updatedResources,
        };
      });
    },
    [setState, specifier]
  );
}

export function useOnChangeModifyDisabled<S extends LoginIDRulesFormState>(
  setState: LoginIDRulesSetState<S>,
  typ: LoginIDKeyType,
  fieldKey: "create_disabled" | "update_disabled" | "delete_disabled"
): (checked: boolean) => void {
  return useCallback(
    (checked: boolean) => {
      setState((prev) =>
        produce(prev, (prev) => {
          const c = prev.loginIDKeyConfigsControl.find(
            (a) => a.value.type === typ
          );
          if (c != null) {
            c.value[fieldKey] = checked;
          }
        })
      );
    },
    [setState, typ, fieldKey]
  );
}
