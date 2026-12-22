import { produce } from "immer";
import { PortalAPIAppConfig } from "../../../../types";
import { renameFlow } from "../edit/save";
import { FlowAction, applyFlowAction } from "./actions";
import { GroupAction, applyGroupAction } from "./groups";
import { removeFlowUses } from "./usage";

// An edit made in the flow list: to a flow, or to a flow group.
export type ListEdit =
  | { kind: "flow"; action: FlowAction }
  | { kind: "group"; action: GroupAction };

// Applied to authgear.yaml as written, so defaults (rate limits) are not
// written back with it.
export function applyListEdit(
  raw: PortalAPIAppConfig,
  edit: ListEdit
): PortalAPIAppConfig {
  if (edit.kind === "group") {
    return applyGroupAction(raw, edit.action);
  }
  const { action } = edit;
  if (action.kind === "rename") {
    return renameFlow(
      raw,
      action.type,
      action.name,
      action.newName,
      action.displayName
    );
  }
  const next = produce(raw, (d) => {
    d.authentication_flow = applyFlowAction(raw.authentication_flow, action);
  });
  // Groups and applications let go of a deleted flow.
  if (action.kind === "delete") {
    return removeFlowUses(next, action.type, action.name);
  }
  return next;
}

// Each edit applies to the config the earlier ones left.
export function applyListEdits(
  raw: PortalAPIAppConfig,
  edits: readonly ListEdit[]
): PortalAPIAppConfig {
  return edits.reduce(applyListEdit, raw);
}
