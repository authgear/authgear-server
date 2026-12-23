import React, { useCallback, useMemo, useState } from "react";
import { Button, Heading, SegmentedControl, Text } from "@radix-ui/themes";
import { ExternalLinkIcon } from "@radix-ui/react-icons";
import { FormattedMessage } from "../../intl";
import ScreenHeader from "../../ScreenHeader";
import Link from "../../Link";
import { CopyIconButton } from "../../components/v2/CopyIconButton/CopyIconButton";
import { CodeField } from "../../components/common/CodeField";
import { useSettingsAnchor } from "../../hook/authgear";
import { useSystemConfig } from "../../context/SystemConfigContext";
import styles from "./ConnectAIAgentScreen.module.css";

const SKILLS_INSTALL_COMMAND = "npx skills add authgear/authgear-skills";
const AUTHORIZED_APPS_PATH = "/settings/authorized-apps";
// The Authgear plugin's MCP server always points to Authgear Cloud.
const AUTHGEAR_CLOUD_PORTAL_ORIGIN = "https://portal.authgear.com";
// The server name the plugin registers, and the one the snippets use where
// the plugin is not installed.
const PLUGIN_MCP_SERVER_NAME = "authgear-portal";
// The server name for this portal's MCP server on other deployments. It
// differs from the plugin's so the two can be installed side by side.
const SELF_HOSTED_MCP_SERVER_NAME = "authgear";
const PLUGIN_MARKETPLACE = "authgear/authgear-skills";
const PLUGIN = "authgear@authgear-skills";

// Cursor is left out: it signs in to MCP servers only with dynamic client
// registration or a static client ID, and the portal accepts neither.
type Agent = "claude-code" | "codex" | "vscode" | "other";
const AGENTS: Agent[] = ["claude-code", "codex", "vscode", "other"];

const agentNameIds: Record<Agent, string> = {
  "claude-code": "ConnectAIAgentScreen.agent.claude-code",
  codex: "ConnectAIAgentScreen.agent.codex",
  vscode: "ConnectAIAgentScreen.agent.vscode",
  other: "ConnectAIAgentScreen.agent.other",
};

// "cloud" is Authgear Cloud, where the plugin's MCP server is this portal's.
// "other" is any other deployment.
type Deployment = "cloud" | "other";

function getDeployment(): Deployment {
  const { hostname, origin, search } = window.location;
  // Local development serves neither, so let a query parameter pick which
  // one to preview.
  if (hostname === "localhost") {
    const preview = new URLSearchParams(search).get("deployment");
    if (preview === "cloud" || preview === "other") {
      return preview;
    }
  }
  return origin === AUTHGEAR_CLOUD_PORTAL_ORIGIN ? "cloud" : "other";
}

interface Step {
  messageID: string;
  code?: string;
  noteMessageID?: string;
}

// Agents without the plugin install the skills as a separate step.
const installSkillsStep: Step = {
  messageID: "ConnectAIAgentScreen.step.install-skills",
  code: SKILLS_INSTALL_COMMAND,
};

function makeSteps(
  agent: Agent,
  deployment: Deployment,
  mcpURL: string
): Step[] {
  switch (agent) {
    case "claude-code": {
      const install = [
        `/plugin marketplace add ${PLUGIN_MARKETPLACE}`,
        `/plugin install ${PLUGIN}`,
      ].join("\n");
      if (deployment === "cloud") {
        return [
          {
            messageID: "ConnectAIAgentScreen.step.claude-code.install-plugin",
            code: install,
          },
          {
            messageID: "ConnectAIAgentScreen.step.claude-code.sign-in-plugin",
          },
        ];
      }
      return [
        {
          messageID:
            "ConnectAIAgentScreen.step.claude-code.install-plugin-for-skills",
          code: install,
          noteMessageID:
            "ConnectAIAgentScreen.step.claude-code.disable-plugin-server",
        },
        {
          messageID: "ConnectAIAgentScreen.step.add-server",
          code: `claude mcp add --transport http --scope user ${SELF_HOSTED_MCP_SERVER_NAME} ${mcpURL}`,
        },
        {
          messageID: "ConnectAIAgentScreen.step.claude-code.sign-in",
        },
      ];
    }
    case "codex": {
      const install = [
        `codex plugin marketplace add ${PLUGIN_MARKETPLACE}`,
        `codex plugin add ${PLUGIN}`,
      ].join("\n");
      if (deployment === "cloud") {
        return [
          {
            messageID: "ConnectAIAgentScreen.step.codex.install-plugin",
            code: install,
          },
          {
            messageID: "ConnectAIAgentScreen.step.sign-in-command",
            code: `codex mcp login ${PLUGIN_MCP_SERVER_NAME}`,
          },
        ];
      }
      return [
        {
          messageID:
            "ConnectAIAgentScreen.step.codex.install-plugin-for-skills",
          code: install,
          noteMessageID: "ConnectAIAgentScreen.step.codex.skip-plugin-sign-in",
        },
        {
          messageID: "ConnectAIAgentScreen.step.add-server-and-sign-in",
          code: [
            `codex mcp add ${SELF_HOSTED_MCP_SERVER_NAME} --url ${mcpURL}`,
            `codex mcp login ${SELF_HOSTED_MCP_SERVER_NAME}`,
          ].join("\n"),
        },
      ];
    }
    case "vscode":
      return [
        {
          messageID: "ConnectAIAgentScreen.step.vscode.add-server",
          code: JSON.stringify(
            {
              mcpServers: {
                [PLUGIN_MCP_SERVER_NAME]: {
                  type: "http",
                  url: mcpURL,
                  tools: ["*"],
                },
              },
            },
            null,
            2
          ),
        },
        { messageID: "ConnectAIAgentScreen.step.sign-in-when-asked" },
        installSkillsStep,
      ];
    case "other":
      return [
        {
          messageID: "ConnectAIAgentScreen.step.other.add-server",
          code: mcpURL,
          noteMessageID: "ConnectAIAgentScreen.step.other.cimd",
        },
        { messageID: "ConnectAIAgentScreen.step.sign-in-when-asked" },
        installSkillsStep,
      ];
  }
}

const renderCode = (chunks: React.ReactNode) => (
  <code className={styles.inlineCode}>{chunks}</code>
);

function CommandBlock(props: { code: string }): React.ReactElement {
  const { code } = props;
  return (
    <div className={styles.commandBlock}>
      <CodeField className={styles.commandField} codeClassName={styles.command}>
        {code}
      </CodeField>
      <div className={styles.commandCopy}>
        <CopyIconButton textToCopy={code} />
      </div>
    </div>
  );
}

function StepList(props: { steps: Step[] }): React.ReactElement {
  const { steps } = props;
  return (
    <ol className={styles.steps}>
      {steps.map((step, index) => (
        <li key={step.messageID} className={styles.step}>
          <span className={styles.stepNumber} aria-hidden={true}>
            {index + 1}
          </span>
          <div className={styles.stepBody}>
            <Text as="p" size="2">
              <FormattedMessage
                id={step.messageID}
                values={{ code: renderCode }}
              />
            </Text>
            {step.code != null ? <CommandBlock code={step.code} /> : null}
            {step.noteMessageID != null ? (
              <Text as="p" size="2" color="gray">
                <FormattedMessage
                  id={step.noteMessageID}
                  values={{ code: renderCode }}
                />
              </Text>
            ) : null}
          </div>
        </li>
      ))}
    </ol>
  );
}

function CapabilityList(props: {
  titleMessageID: string;
  itemMessageIDs: string[];
}): React.ReactElement {
  const { titleMessageID, itemMessageIDs } = props;
  return (
    <div className={styles.capabilityCard}>
      <Heading as="h3" size="2" weight="medium">
        <FormattedMessage id={titleMessageID} />
      </Heading>
      <ul className={styles.capabilityList}>
        {itemMessageIDs.map((id) => (
          <li key={id}>
            <Text size="2">
              <FormattedMessage id={id} />
            </Text>
          </li>
        ))}
      </ul>
    </div>
  );
}

const CAN_DO_IDS = [
  "ConnectAIAgentScreen.can.list-projects",
  "ConnectAIAgentScreen.can.read-config",
  "ConnectAIAgentScreen.can.update-config",
  "ConnectAIAgentScreen.can.audit-log",
];

const CANNOT_DO_IDS = [
  "ConnectAIAgentScreen.cannot.secrets",
  "ConnectAIAgentScreen.cannot.features",
  "ConnectAIAgentScreen.cannot.resources",
  "ConnectAIAgentScreen.cannot.others",
];

const EXAMPLE_PROMPT_IDS = [
  "ConnectAIAgentScreen.examples.list-projects",
  "ConnectAIAgentScreen.examples.passkeys",
  "ConnectAIAgentScreen.examples.redirect-uri",
];

const SKILLS = [
  {
    name: "authgear-integration",
    descriptionMessageID: "ConnectAIAgentScreen.skills.authgear-integration",
  },
  {
    name: "authgear-build-custom-ui",
    descriptionMessageID:
      "ConnectAIAgentScreen.skills.authgear-build-custom-ui",
  },
];

function SetupSection(props: {
  agent: Agent;
  onAgentChange: (agent: Agent) => void;
  deployment: Deployment;
  mcpURL: string;
}): React.ReactElement {
  const { agent, onAgentChange, deployment, mcpURL } = props;
  const onValueChange = useCallback(
    (value: string) => onAgentChange(value as Agent),
    [onAgentChange]
  );
  const steps = useMemo(
    () => makeSteps(agent, deployment, mcpURL),
    [agent, deployment, mcpURL]
  );
  const usesPlugin = agent === "claude-code" || agent === "codex";

  return (
    <section className={styles.card}>
      <div className={styles.cardHeader}>
        <Heading as="h2" size="4" weight="medium">
          <FormattedMessage id="ConnectAIAgentScreen.connect.title" />
        </Heading>
        <Text as="p" size="2" color="gray">
          <FormattedMessage id="ConnectAIAgentScreen.connect.description" />
        </Text>
      </div>
      <SegmentedControl.Root
        size="2"
        value={agent}
        onValueChange={onValueChange}
        className={styles.agentPicker}
      >
        {AGENTS.map((a) => (
          <SegmentedControl.Item key={a} value={a}>
            <FormattedMessage id={agentNameIds[a]} />
          </SegmentedControl.Item>
        ))}
      </SegmentedControl.Root>
      {usesPlugin ? (
        <Text as="p" size="2" color="gray">
          <FormattedMessage
            id={
              deployment === "cloud"
                ? "ConnectAIAgentScreen.plugin.description"
                : "ConnectAIAgentScreen.plugin.description.other-deployment"
            }
          />
        </Text>
      ) : null}
      <StepList steps={steps} />
    </section>
  );
}

function SkillList(): React.ReactElement {
  return (
    <div className={styles.skillList}>
      {SKILLS.map((skill) => (
        <div key={skill.name} className={styles.skill}>
          <code className={styles.skillName}>{skill.name}</code>
          <Text as="p" size="2" color="gray">
            <FormattedMessage id={skill.descriptionMessageID} />
          </Text>
        </div>
      ))}
    </div>
  );
}

function WhatYouGetSection(): React.ReactElement {
  return (
    <section className={styles.card}>
      <Heading as="h2" size="4" weight="medium">
        <FormattedMessage id="ConnectAIAgentScreen.what-you-get.title" />
      </Heading>
      <div className={styles.subsection}>
        <div className={styles.cardHeader}>
          <Heading as="h3" size="3" weight="medium">
            <FormattedMessage id="ConnectAIAgentScreen.what-you-get.mcp.title" />
          </Heading>
          <Text as="p" size="2" color="gray">
            <FormattedMessage id="ConnectAIAgentScreen.what-you-get.mcp.description" />
          </Text>
        </div>
        <div className={styles.capabilities}>
          <CapabilityList
            titleMessageID="ConnectAIAgentScreen.can.title"
            itemMessageIDs={CAN_DO_IDS}
          />
          <CapabilityList
            titleMessageID="ConnectAIAgentScreen.cannot.title"
            itemMessageIDs={CANNOT_DO_IDS}
          />
        </div>
        <div className={styles.examples}>
          <Heading as="h4" size="2" weight="medium">
            <FormattedMessage id="ConnectAIAgentScreen.examples.title" />
          </Heading>
          {EXAMPLE_PROMPT_IDS.map((id) => (
            <Text key={id} as="p" size="2" className={styles.example}>
              <FormattedMessage id={id} />
            </Text>
          ))}
        </div>
      </div>
      <div className={styles.subsection}>
        <div className={styles.cardHeader}>
          <Heading as="h3" size="3" weight="medium">
            <FormattedMessage id="ConnectAIAgentScreen.what-you-get.skills.title" />
          </Heading>
          <Text as="p" size="2" color="gray">
            <FormattedMessage id="ConnectAIAgentScreen.what-you-get.skills.description" />
          </Text>
        </div>
        <SkillList />
      </div>
    </section>
  );
}

// Shown when this portal has no MCP server: the skills are all there is.
function SkillsOnlySection(): React.ReactElement {
  return (
    <section className={styles.card}>
      <div className={styles.cardHeader}>
        <Heading as="h2" size="4" weight="medium">
          <FormattedMessage id="ConnectAIAgentScreen.skills.title" />
        </Heading>
        <Text as="p" size="2" color="gray">
          <FormattedMessage id="ConnectAIAgentScreen.skills.description" />
        </Text>
      </div>
      <CommandBlock code={SKILLS_INSTALL_COMMAND} />
      <SkillList />
    </section>
  );
}

function ConnectedAgentsSection(): React.ReactElement {
  const { href, onClick } = useSettingsAnchor(AUTHORIZED_APPS_PATH);
  return (
    <section className={styles.card}>
      <Heading as="h2" size="4" weight="medium">
        <FormattedMessage id="ConnectAIAgentScreen.connected-agents.title" />
      </Heading>
      <Text as="p" size="2" color="gray">
        <FormattedMessage id="ConnectAIAgentScreen.connected-agents.description" />
      </Text>
      <div>
        <Button asChild={true} variant="outline" color="gray" size="2">
          <a href={href} onClick={onClick}>
            <FormattedMessage id="ConnectAIAgentScreen.connected-agents.manage" />
            <ExternalLinkIcon aria-hidden={true} />
          </a>
        </Button>
      </div>
    </section>
  );
}

const ConnectAIAgentScreen: React.VFC = function ConnectAIAgentScreen() {
  const { mcpEnabled } = useSystemConfig();
  // The MCP server is served by this portal, at <portal origin>/api/mcp.
  const mcpURL = window.location.origin + "/api/mcp";
  const deployment = getDeployment();
  const [agent, setAgent] = useState<Agent>("claude-code");

  return (
    <main className={styles.root}>
      <ScreenHeader showHamburger={false} />
      <div className={styles.content}>
        <div className={styles.body}>
          <div className={styles.intro}>
            <Text as="p" size="2">
              <Link to="/projects">
                <FormattedMessage id="ConnectAIAgentScreen.back-to-projects" />
              </Link>
            </Text>
            <Heading as="h1" size="6" weight="bold">
              <FormattedMessage id="ConnectAIAgentScreen.title" />
            </Heading>
            <Text as="p" size="3" color="gray">
              <FormattedMessage
                id={
                  mcpEnabled
                    ? "ConnectAIAgentScreen.description"
                    : "ConnectAIAgentScreen.description.skills-only"
                }
              />
            </Text>
          </div>
          {mcpEnabled ? (
            <>
              <SetupSection
                agent={agent}
                onAgentChange={setAgent}
                deployment={deployment}
                mcpURL={mcpURL}
              />
              <WhatYouGetSection />
              <ConnectedAgentsSection />
            </>
          ) : (
            <SkillsOnlySection />
          )}
        </div>
      </div>
    </main>
  );
};

export default ConnectAIAgentScreen;
