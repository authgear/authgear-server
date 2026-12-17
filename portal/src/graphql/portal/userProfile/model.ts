import {
  AccessControlLevelString,
  CustomAttributeType,
  UserProfileAttributesAccessControl,
} from "../../../types";

export type UserProfileRole = "portal_ui" | "bearer" | "end_user";

export const ROLES: UserProfileRole[] = ["portal_ui", "bearer", "end_user"];

export const ROLE_LABEL_ID: Record<UserProfileRole, string> = {
  portal_ui: "UserProfile.role.portal",
  bearer: "UserProfile.role.app",
  end_user: "UserProfile.role.end_user",
};

export const LEVEL_LABEL_ID: Record<AccessControlLevelString, string> = {
  readwrite: "user-profile.access-control-level.readwrite",
  readonly: "user-profile.access-control-level.readonly",
  hidden: "user-profile.access-control-level.hidden",
};

export type ProfileGroupId =
  | "full"
  | "admin-controlled"
  | "internal"
  | "protected"
  | "hidden"
  | "custom";

export interface ProfileGroup {
  id: ProfileGroupId;
  nameId: string;
  descriptionId: string;
  access?: UserProfileAttributesAccessControl;
}

export const ALL_HIDDEN_ACCESS: UserProfileAttributesAccessControl = {
  portal_ui: "hidden",
  bearer: "hidden",
  end_user: "hidden",
};

export const DEFAULT_STANDARD_ACCESS: UserProfileAttributesAccessControl = {
  portal_ui: "readwrite",
  bearer: "readonly",
  end_user: "readwrite",
};

export const DEFAULT_CUSTOM_ACCESS: UserProfileAttributesAccessControl = {
  portal_ui: "readwrite",
  bearer: "readonly",
  end_user: "hidden",
};

export const PROFILE_GROUPS: ProfileGroup[] = [
  {
    id: "full",
    nameId: "UserProfile.group.full.name",
    descriptionId: "UserProfile.group.full.description",
    access: DEFAULT_STANDARD_ACCESS,
  },
  {
    id: "admin-controlled",
    nameId: "UserProfile.group.admin-controlled.name",
    descriptionId: "UserProfile.group.admin-controlled.description",
    access: {
      portal_ui: "readwrite",
      bearer: "readonly",
      end_user: "readonly",
    },
  },
  {
    id: "internal",
    nameId: "UserProfile.group.internal.name",
    descriptionId: "UserProfile.group.internal.description",
    access: DEFAULT_CUSTOM_ACCESS,
  },
  {
    id: "protected",
    nameId: "UserProfile.group.protected.name",
    descriptionId: "UserProfile.group.protected.description",
    access: {
      portal_ui: "readonly",
      bearer: "readonly",
      end_user: "hidden",
    },
  },
  {
    id: "custom",
    nameId: "UserProfile.group.custom.name",
    descriptionId: "UserProfile.group.custom.description",
  },
  {
    id: "hidden",
    nameId: "UserProfile.group.hidden.name",
    descriptionId: "UserProfile.group.hidden.description",
    access: ALL_HIDDEN_ACCESS,
  },
];

export const REQUIRED_POINTERS = new Set([
  "/email",
  "/phone_number",
  "/preferred_username",
]);

export const VALIDATABLE_POINTERS = new Set([
  "/name",
  "/given_name",
  "/family_name",
  "/middle_name",
  "/nickname",
  "/address",
]);

export function sameAccess(
  a: UserProfileAttributesAccessControl,
  b: UserProfileAttributesAccessControl
): boolean {
  return (
    a.portal_ui === b.portal_ui &&
    a.bearer === b.bearer &&
    a.end_user === b.end_user
  );
}

export function isAllHidden(
  access: UserProfileAttributesAccessControl
): boolean {
  return (
    access.portal_ui === "hidden" &&
    access.bearer === "hidden" &&
    access.end_user === "hidden"
  );
}

export const DEFAULT_FILTER_GROUPS: ProfileGroupId[] = PROFILE_GROUPS.filter(
  (group) => group.id !== "hidden"
).map((group) => group.id);

export function isDefaultFilterGroups(groups: ProfileGroupId[]): boolean {
  return (
    groups.length === DEFAULT_FILTER_GROUPS.length &&
    DEFAULT_FILTER_GROUPS.every((id) => groups.includes(id))
  );
}

export function isAllFilterGroups(groups: ProfileGroupId[]): boolean {
  return (
    groups.length === PROFILE_GROUPS.length &&
    PROFILE_GROUPS.every((group) => groups.includes(group.id))
  );
}

export function profileGroupFor(
  access: UserProfileAttributesAccessControl
): ProfileGroupId {
  const preset = PROFILE_GROUPS.find(
    (group) => group.access != null && sameAccess(group.access, access)
  );
  return preset?.id ?? "custom";
}

export function defaultAccessFor(
  isCustom: boolean
): UserProfileAttributesAccessControl {
  return isCustom
    ? { ...DEFAULT_CUSTOM_ACCESS }
    : { ...DEFAULT_STANDARD_ACCESS };
}

type Code = "E" | "R" | "H";
const RANK: Record<Code, number> = { E: 0, R: 1, H: 2 };
const TO_CODE: Record<AccessControlLevelString, Code> = {
  readwrite: "E",
  readonly: "R",
  hidden: "H",
};
const FROM_CODE: Record<Code, AccessControlLevelString> = {
  E: "readwrite",
  R: "readonly",
  H: "hidden",
};

export function applyAccess(
  current: UserProfileAttributesAccessControl,
  role: UserProfileRole,
  value: AccessControlLevelString
): UserProfileAttributesAccessControl {
  if (role === "bearer" && value === "readwrite") {
    return current;
  }
  let p = TO_CODE[current.portal_ui];
  let b = TO_CODE[current.bearer];
  let u = TO_CODE[current.end_user];
  const next = TO_CODE[value];

  if (role === "portal_ui") {
    p = next;
    if (RANK[b] < RANK[p]) b = p;
    if (RANK[u] < RANK[p]) u = p;
    if (b === "H") u = "H";
  } else if (role === "bearer") {
    b = next;
    if (RANK[b] < RANK[p]) p = b;
    if (b === "H") u = "H";
  } else {
    u = next;
    if (RANK[u] < RANK[p]) p = u;
    if (u !== "H" && b === "H") {
      b = "R";
      if (RANK[b] < RANK[p]) p = b;
    }
  }

  return {
    portal_ui: FROM_CODE[p],
    bearer: FROM_CODE[b],
    end_user: FROM_CODE[u],
  };
}

export type StandardSectionId = "identity" | "name" | "profile" | "local";

export interface StandardAttributeDescriptor {
  pointer: string;
  fieldName: string;
  nameId: string;
  descriptionId: string;
  section: StandardSectionId;
  claim: string;
  formatId: string;
  endUserLabelId: string;
  kind: "text" | "select" | "date" | "gender" | "picture";
}

export const STANDARD_SECTIONS: { id: StandardSectionId; labelId: string }[] = [
  {
    id: "identity",
    labelId:
      "StandardAttributesConfigurationScreen.section.identity-attributes",
  },
  {
    id: "name",
    labelId: "StandardAttributesConfigurationScreen.section.name-attributes",
  },
  {
    id: "profile",
    labelId: "StandardAttributesConfigurationScreen.section.profile-attributes",
  },
  {
    id: "local",
    labelId:
      "StandardAttributesConfigurationScreen.section.local-preferences-attributes",
  },
];

export const STANDARD_ATTRIBUTES: StandardAttributeDescriptor[] = [
  {
    pointer: "/email",
    fieldName: "email",
    nameId: "standard-attribute.email",
    descriptionId: "standard-attribute.description.email",
    section: "identity",
    claim: "email",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.email",
    kind: "text",
  },
  {
    pointer: "/phone_number",
    fieldName: "phone_number",
    nameId: "standard-attribute.phone_number",
    descriptionId: "standard-attribute.description.phone_number",
    section: "identity",
    claim: "phone_number",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.phone_number",
    kind: "text",
  },
  {
    pointer: "/preferred_username",
    fieldName: "preferred_username",
    nameId: "standard-attribute.preferred_username",
    descriptionId: "standard-attribute.description.preferred_username",
    section: "identity",
    claim: "preferred_username",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.preferred_username",
    kind: "text",
  },
  {
    pointer: "/name",
    fieldName: "name",
    nameId: "standard-attribute.name",
    descriptionId: "standard-attribute.description.name",
    section: "name",
    claim: "name",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.name",
    kind: "text",
  },
  {
    pointer: "/given_name",
    fieldName: "given_name",
    nameId: "standard-attribute.given_name",
    descriptionId: "standard-attribute.description.given_name",
    section: "name",
    claim: "given_name",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.given_name",
    kind: "text",
  },
  {
    pointer: "/family_name",
    fieldName: "family_name",
    nameId: "standard-attribute.family_name",
    descriptionId: "standard-attribute.description.family_name",
    section: "name",
    claim: "family_name",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.family_name",
    kind: "text",
  },
  {
    pointer: "/middle_name",
    fieldName: "middle_name",
    nameId: "standard-attribute.middle_name",
    descriptionId: "standard-attribute.description.middle_name",
    section: "name",
    claim: "middle_name",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.middle_name",
    kind: "text",
  },
  {
    pointer: "/nickname",
    fieldName: "nickname",
    nameId: "standard-attribute.nickname",
    descriptionId: "standard-attribute.description.nickname",
    section: "name",
    claim: "nickname",
    formatId: "UserProfile.preview.format.string",
    endUserLabelId: "UserProfile.preview.end-user.label.nickname",
    kind: "text",
  },
  {
    pointer: "/profile",
    fieldName: "profile",
    nameId: "standard-attribute.profile",
    descriptionId: "standard-attribute.description.profile",
    section: "profile",
    claim: "profile",
    formatId: "UserProfile.preview.format.url",
    endUserLabelId: "UserProfile.preview.end-user.label.profile",
    kind: "text",
  },
  {
    pointer: "/picture",
    fieldName: "picture",
    nameId: "standard-attribute.picture",
    descriptionId: "standard-attribute.description.picture",
    section: "profile",
    claim: "picture",
    formatId: "UserProfile.preview.format.url",
    endUserLabelId: "UserProfile.preview.end-user.label.picture",
    kind: "picture",
  },
  {
    pointer: "/website",
    fieldName: "website",
    nameId: "standard-attribute.website",
    descriptionId: "standard-attribute.description.website",
    section: "profile",
    claim: "website",
    formatId: "UserProfile.preview.format.url",
    endUserLabelId: "UserProfile.preview.end-user.label.website",
    kind: "text",
  },
  {
    pointer: "/gender",
    fieldName: "gender",
    nameId: "standard-attribute.gender",
    descriptionId: "standard-attribute.description.gender",
    section: "profile",
    claim: "gender",
    formatId: "UserProfile.preview.format.gender",
    endUserLabelId: "UserProfile.preview.end-user.label.gender",
    kind: "gender",
  },
  {
    pointer: "/birthdate",
    fieldName: "birthdate",
    nameId: "standard-attribute.birthdate",
    descriptionId: "standard-attribute.description.birthdate",
    section: "profile",
    claim: "birthdate",
    formatId: "UserProfile.preview.format.date",
    endUserLabelId: "UserProfile.preview.end-user.label.birthdate",
    kind: "date",
  },
  {
    pointer: "/address",
    fieldName: "address",
    nameId: "standard-attribute.address",
    descriptionId: "standard-attribute.description.address",
    section: "profile",
    claim: "address",
    formatId: "UserProfile.preview.format.json-object",
    endUserLabelId: "UserProfile.preview.end-user.label.address",
    kind: "text",
  },
  {
    pointer: "/zoneinfo",
    fieldName: "zoneinfo",
    nameId: "standard-attribute.zoneinfo",
    descriptionId: "standard-attribute.description.zoneinfo",
    section: "local",
    claim: "zoneinfo",
    formatId: "UserProfile.preview.format.zoneinfo",
    endUserLabelId: "UserProfile.preview.end-user.label.zoneinfo",
    kind: "select",
  },
  {
    pointer: "/locale",
    fieldName: "locale",
    nameId: "standard-attribute.locale",
    descriptionId: "standard-attribute.description.locale",
    section: "local",
    claim: "locale",
    formatId: "UserProfile.preview.format.locale",
    endUserLabelId: "UserProfile.preview.end-user.label.locale",
    kind: "select",
  },
];

export const STANDARD_ATTRIBUTE_BY_POINTER: Record<
  string,
  StandardAttributeDescriptor
> = Object.fromEntries(STANDARD_ATTRIBUTES.map((item) => [item.pointer, item]));

export interface EndUserCategory {
  id: string;
  labelId: string;
  pointers: string[];
  summaryPointer: string;
}

export const END_USER_CATEGORIES: EndUserCategory[] = [
  {
    id: "email",
    labelId: "UserProfile.preview.end-user.label.email",
    pointers: ["/email"],
    summaryPointer: "/email",
  },
  {
    id: "preferred_username",
    labelId: "UserProfile.preview.end-user.label.preferred_username",
    pointers: ["/preferred_username"],
    summaryPointer: "/preferred_username",
  },
  {
    id: "phone_number",
    labelId: "UserProfile.preview.end-user.label.phone_number",
    pointers: ["/phone_number"],
    summaryPointer: "/phone_number",
  },
  {
    id: "name",
    labelId: "UserProfile.preview.end-user.category.name",
    pointers: [
      "/name",
      "/given_name",
      "/family_name",
      "/middle_name",
      "/nickname",
    ],
    summaryPointer: "/name",
  },
  {
    id: "gender",
    labelId: "UserProfile.preview.end-user.label.gender",
    pointers: ["/gender"],
    summaryPointer: "/gender",
  },
  {
    id: "birthdate",
    labelId: "UserProfile.preview.end-user.label.birthdate",
    pointers: ["/birthdate"],
    summaryPointer: "/birthdate",
  },
  {
    id: "address",
    labelId: "UserProfile.preview.end-user.label.address",
    pointers: ["/address"],
    summaryPointer: "/address",
  },
  {
    id: "zoneinfo",
    labelId: "UserProfile.preview.end-user.label.zoneinfo",
    pointers: ["/zoneinfo"],
    summaryPointer: "/zoneinfo",
  },
  {
    id: "locale",
    labelId: "UserProfile.preview.end-user.label.locale",
    pointers: ["/locale"],
    summaryPointer: "/locale",
  },
  {
    id: "profile",
    labelId: "UserProfile.preview.end-user.label.profile",
    pointers: ["/profile"],
    summaryPointer: "/profile",
  },
  {
    id: "website",
    labelId: "UserProfile.preview.end-user.label.website",
    pointers: ["/website"],
    summaryPointer: "/website",
  },
];

export const SAMPLE_USER_ID = "8f3c1a2e-6b40-4d1a-9c77-0a51e2b84f19";

export const SAMPLE_STANDARD_VALUES: Record<string, string> = {
  "/email": "jane.doe@example.com",
  "/phone_number": "+852 9123 4567",
  "/preferred_username": "jane",
  "/name": "Jane Doe",
  "/given_name": "Jane",
  "/family_name": "Doe",
  "/middle_name": "",
  "/nickname": "",
  "/profile": "",
  "/picture": "",
  "/website": "",
  "/gender": "",
  "/birthdate": "",
  "/address": "",
  "/zoneinfo": "",
  "/locale": "",
};

export const CUSTOM_CLAIM_FORMAT_ID: Record<CustomAttributeType, string> = {
  string: "UserProfile.preview.format.string",
  enum: "UserProfile.preview.format.string",
  number: "UserProfile.preview.format.number",
  integer: "UserProfile.preview.format.integer",
  url: "UserProfile.preview.format.url",
  email: "UserProfile.preview.format.email",
  phone_number: "UserProfile.preview.format.phone-number",
  country_code: "UserProfile.preview.format.country-code",
  boolean: "UserProfile.preview.format.boolean",
};

export const USERINFO_DOCS =
  "https://docs.authgear.com/integration/user-profiles/user-profile";
export const SETTINGS_DOCS =
  "https://docs.authgear.com/customization/built-in-ui/user-settings";
