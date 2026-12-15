import React, { useCallback, useMemo, useState } from "react";
import { Button, Heading, Tabs, Text } from "@radix-ui/themes";
import { ExternalLinkIcon } from "@radix-ui/react-icons";
import { FormattedMessage } from "../../intl";
import ScreenHeader from "../../ScreenHeader";
import Link from "../../Link";
import ExternalLink from "../../ExternalLink";
import LinkButton from "../../LinkButton";
import { Badge } from "../../components/v2/Badge/Badge";
import { TextField } from "../../components/v2/TextField/TextField";
import { CopyIconButton } from "../../components/v2/CopyIconButton/CopyIconButton";
import { CodeField } from "../../components/common/CodeField";
import { useSettingsAnchor } from "../../hook/authgear";
import { useSystemConfig } from "../../context/SystemConfigContext";
import styles from "./ConnectAIAgentScreen.module.css";

const SKILLS_REPO_URL = "https://github.com/authgear/authgear-skills";
const SKILLS_INSTALL_COMMAND = "npx skills add authgear/authgear-skills";
const AUTHORIZED_APPS_PATH = "/settings/authorized-apps";
// The server name the snippets register the MCP server under.
const MCP_SERVER_NAME = "authgear-portal";

type Agent = "claude-code" | "codex" | "cursor" | "vscode";
const AGENTS: Agent[] = ["claude-code", "codex", "cursor", "vscode"];

const agentNameIds: Record<Agent, string> = {
  "claude-code": "ConnectAIAgentScreen.agent.claude-code",
  codex: "ConnectAIAgentScreen.agent.codex",
  cursor: "ConnectAIAgentScreen.agent.cursor",
  vscode: "ConnectAIAgentScreen.agent.vscode",
};

interface Step {
  messageID: string;
  code?: string;
}

// Agents that can install the Authgear plugin, which bundles the MCP server
// and the skills.
const pluginSteps: Partial<Record<Agent, Step[]>> = {
  "claude-code": [
    {
      messageID: "ConnectAIAgentScreen.plugin.claude-code.add-marketplace",
      code: "/plugin marketplace add authgear/authgear-skills",
    },
    {
      messageID: "ConnectAIAgentScreen.plugin.claude-code.install",
      code: "/plugin install authgear@authgear-skills",
    },
    {
      messageID: "ConnectAIAgentScreen.plugin.claude-code.sign-in",
    },
  ],
  codex: [
    {
      messageID: "ConnectAIAgentScreen.plugin.codex.add-marketplace",
      code: "codex plugin marketplace add authgear/authgear-skills",
    },
    {
      messageID: "ConnectAIAgentScreen.plugin.codex.install",
      code: "codex plugin add authgear@authgear-skills",
    },
    {
      messageID: "ConnectAIAgentScreen.plugin.codex.sign-in",
    },
  ],
};

interface ManualSetup {
  instructionMessageID: string;
  code: string;
  signInMessageID: string;
}

function makeManualSetup(agent: Agent, mcpURL: string): ManualSetup {
  switch (agent) {
    case "claude-code":
      return {
        instructionMessageID: "ConnectAIAgentScreen.manual.claude-code",
        code: `claude mcp add --transport http ${MCP_SERVER_NAME} ${mcpURL}`,
        signInMessageID: "ConnectAIAgentScreen.manual.claude-code.sign-in",
      };
    case "codex":
      return {
        instructionMessageID: "ConnectAIAgentScreen.manual.codex",
        code: [
          `codex mcp add ${MCP_SERVER_NAME} --url ${mcpURL}`,
          `codex mcp login ${MCP_SERVER_NAME}`,
        ].join("\n"),
        signInMessageID: "ConnectAIAgentScreen.manual.sign-in",
      };
    case "cursor":
      return {
        instructionMessageID: "ConnectAIAgentScreen.manual.cursor",
        code: JSON.stringify(
          { mcpServers: { [MCP_SERVER_NAME]: { url: mcpURL } } },
          null,
          2
        ),
        signInMessageID: "ConnectAIAgentScreen.manual.sign-in",
      };
    case "vscode":
      return {
        instructionMessageID: "ConnectAIAgentScreen.manual.vscode",
        code: JSON.stringify(
          {
            mcpServers: {
              [MCP_SERVER_NAME]: { type: "http", url: mcpURL, tools: ["*"] },
            },
          },
          null,
          2
        ),
        signInMessageID: "ConnectAIAgentScreen.manual.sign-in",
      };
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

function PluginSetup(props: {
  steps: Step[];
  onClickManual: () => void;
}): React.ReactElement {
  const { steps, onClickManual } = props;
  return (
    <div className={styles.setup}>
      <div className={styles.recommended}>
        <Badge
          size="1"
          variant="success"
          text={
            <FormattedMessage id="ConnectAIAgentScreen.plugin.recommended" />
          }
        />
        <Text as="p" size="2">
          <FormattedMessage id="ConnectAIAgentScreen.plugin.description" />
        </Text>
      </div>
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
            </div>
          </li>
        ))}
      </ol>
      <Text as="p" size="2" color="gray">
        <FormattedMessage
          id="ConnectAIAgentScreen.plugin.manual-link"
          values={{
            // eslint-disable-next-line react/no-unstable-nested-components
            manualLink: (chunks: React.ReactNode) => (
              <LinkButton onClick={onClickManual}>{chunks}</LinkButton>
            ),
          }}
        />
      </Text>
    </div>
  );
}

function ManualSetupView(props: {
  agent: Agent;
  mcpURL: string;
  onClickPlugin?: () => void;
}): React.ReactElement {
  const { agent, mcpURL, onClickPlugin } = props;
  const setup = useMemo(() => makeManualSetup(agent, mcpURL), [agent, mcpURL]);
  return (
    <div className={styles.setup}>
      <TextField
        size="2"
        label={<FormattedMessage id="ConnectAIAgentScreen.manual.url.label" />}
        value={mcpURL}
        readOnly={true}
        suffixPlain={true}
        suffix={<CopyIconButton textToCopy={mcpURL} />}
      />
      <div className={styles.manualSnippet}>
        <Text as="p" size="2">
          <FormattedMessage
            id={setup.instructionMessageID}
            values={{ code: renderCode }}
          />
        </Text>
        <CommandBlock code={setup.code} />
        <Text as="p" size="2" color="gray">
          <FormattedMessage
            id={setup.signInMessageID}
            values={{ code: renderCode }}
          />
        </Text>
      </div>
      {onClickPlugin != null ? (
        <Text as="p" size="2" color="gray">
          <LinkButton onClick={onClickPlugin}>
            <FormattedMessage id="ConnectAIAgentScreen.manual.plugin-link" />
          </LinkButton>
        </Text>
      ) : null}
    </div>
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

function ConnectSection(props: { mcpURL: string }): React.ReactElement {
  const { mcpURL } = props;
  const [agent, setAgent] = useState<Agent>("claude-code");
  const [manual, setManual] = useState(false);

  const onAgentChange = useCallback((value: string) => {
    setAgent(value as Agent);
    setManual(false);
  }, []);
  const onClickManual = useCallback(() => setManual(true), []);
  const onClickPlugin = useCallback(() => setManual(false), []);

  const steps = pluginSteps[agent];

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
      <Tabs.Root value={agent} onValueChange={onAgentChange}>
        <Tabs.List>
          {AGENTS.map((a) => (
            <Tabs.Trigger key={a} value={a}>
              <FormattedMessage id={agentNameIds[a]} />
            </Tabs.Trigger>
          ))}
        </Tabs.List>
      </Tabs.Root>
      {steps != null && !manual ? (
        <PluginSetup steps={steps} onClickManual={onClickManual} />
      ) : (
        <ManualSetupView
          agent={agent}
          mcpURL={mcpURL}
          onClickPlugin={steps != null ? onClickPlugin : undefined}
        />
      )}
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
        <Heading as="h3" size="2" weight="medium">
          <FormattedMessage id="ConnectAIAgentScreen.examples.title" />
        </Heading>
        {EXAMPLE_PROMPT_IDS.map((id) => (
          <Text key={id} as="p" size="2" className={styles.example}>
            <FormattedMessage id={id} />
          </Text>
        ))}
      </div>
    </section>
  );
}

function SkillsSection(props: { mcpEnabled: boolean }): React.ReactElement {
  const { mcpEnabled } = props;
  return (
    <section className={styles.card}>
      <div className={styles.cardHeader}>
        <Heading as="h2" size="4" weight="medium">
          <FormattedMessage id="ConnectAIAgentScreen.skills.title" />
        </Heading>
        <Text as="p" size="2" color="gray">
          <FormattedMessage id="ConnectAIAgentScreen.skills.description" />
          {mcpEnabled ? (
            <>
              {" "}
              <FormattedMessage id="ConnectAIAgentScreen.skills.plugin-includes" />
            </>
          ) : null}
        </Text>
      </div>
      <CommandBlock code={SKILLS_INSTALL_COMMAND} />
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
      <Text as="p" size="2">
        <ExternalLink href={SKILLS_REPO_URL}>
          <FormattedMessage id="ConnectAIAgentScreen.skills.repo-link" />
        </ExternalLink>
      </Text>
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
          {mcpEnabled ? <ConnectSection mcpURL={mcpURL} /> : null}
          <SkillsSection mcpEnabled={mcpEnabled} />
          {mcpEnabled ? <ConnectedAgentsSection /> : null}
        </div>
      </div>
    </main>
  );
};

export default ConnectAIAgentScreen;
