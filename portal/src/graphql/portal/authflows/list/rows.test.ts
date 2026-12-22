import { describe, it, expect } from "@jest/globals";
import { AuthenticationFlowsConfig } from "../../../../types";
import { FlowRow, rowsOf } from "./rows";

const generated: AuthenticationFlowsConfig = {
  signup_login_flows: [{ name: "default", steps: [] }],
  signup_flows: [{ name: "default", steps: [] }],
  login_flows: [{ name: "default", steps: [] }],
  account_recovery_flows: [{ name: "default", steps: [] }],
};

const names = (rows: FlowRow[]) =>
  rows.map((r) => `${r.name}${r.generated ? " (generated)" : ""}`);

describe("rowsOf", () => {
  it("lists the generated default of a type with none written", () => {
    expect(names(rowsOf(undefined, generated, "login"))).toEqual([
      "default (generated)",
    ]);
  });

  it("lists nothing for a type with no flows at all", () => {
    expect(rowsOf(undefined, generated, "reauth")).toEqual([]);
  });

  it("puts a custom default in place of the generated one", () => {
    const custom: AuthenticationFlowsConfig = {
      login_flows: [
        { name: "default", steps: [] },
        { name: "staff", steps: [] },
      ],
    };
    expect(names(rowsOf(custom, generated, "login"))).toEqual([
      "default",
      "staff",
    ]);
  });

  it("lists custom flows after the generated default of their type", () => {
    const custom: AuthenticationFlowsConfig = {
      signup_flows: [{ name: "members", steps: [] }],
    };
    expect(names(rowsOf(custom, generated, "signup"))).toEqual([
      "default (generated)",
      "members",
    ]);
  });

  it("puts default first, even when written after other flows", () => {
    const custom: AuthenticationFlowsConfig = {
      login_flows: [
        { name: "staff", steps: [] },
        { name: "default", steps: [] },
      ],
    };
    expect(names(rowsOf(custom, generated, "login"))).toEqual([
      "default",
      "staff",
    ]);
  });

  it("marks the flow named default", () => {
    const rows = rowsOf(
      { login_flows: [{ name: "staff", steps: [] }] },
      generated,
      "login"
    );
    expect(rows.map((r) => [r.name, r.isDefault])).toEqual([
      ["default", true],
      ["staff", false],
    ]);
  });
});

describe("display names", () => {
  it("carries a custom flow's display name", () => {
    const [row] = rowsOf(
      {
        login_flows: [
          { name: "staff", display_name: "Staff login", steps: [] },
        ],
      },
      {},
      "login"
    );
    expect(row.displayName).toBe("Staff login");
  });

  it("marks a written standard default as generated", () => {
    const custom = {
      login_flows: [
        { name: "default", standard: true, steps: [] },
        { name: "staff", steps: [] },
      ],
    } as AuthenticationFlowsConfig;
    const rows = rowsOf(custom, generated, "login");
    expect(rows.map((r) => [r.name, r.generated])).toEqual([
      ["default", true],
      ["staff", false],
    ]);
  });

  it("does not mark a written default without the marker", () => {
    const custom = {
      login_flows: [{ name: "default", standard: false, steps: [] }],
    } as AuthenticationFlowsConfig;
    expect(rowsOf(custom, generated, "login")[0].generated).toBe(false);
  });
});
