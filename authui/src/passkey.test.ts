import {
  jest,
  describe,
  it,
  expect,
  beforeAll,
  afterAll,
  beforeEach,
  afterEach,
} from "@jest/globals";
import { Application } from "@hotwired/stimulus";
import axios from "axios";
import {
  AuthflowPasskeyRequestController,
  AuthflowPasskeyCreationController,
  PasskeyAutofillController,
  PasskeyWebViewCheckController,
} from "./passkey";
import { getAuthflowV2PasskeyErrorMessageID } from "./passkeyError";

jest.mock("axios");

const axiosMock = jest.mocked(axios);

// "AQID" is [1, 2, 3] in base64url.
const OPTIONS_JSON = JSON.stringify({
  publicKey: {
    challenge: "AQID",
    timeout: 3600000,
    rpId: "localhost",
    userVerification: "preferred",
    extensions: { uvm: true },
  },
});

interface PendingRequest {
  options: CredentialRequestOptions;
  resolve: (credential: unknown) => void;
  reject: (err: unknown) => void;
  settled: boolean;
  // The number of other requests still pending when this one was made.
  othersPending: number;
}

let application: Application;
let requests: PendingRequest[];
let isConditionalMediationAvailable: jest.Mock<() => Promise<boolean>>;
let submitClicks: number;
let requestSubmitClicks: number;

beforeAll(() => {
  jest.useFakeTimers();
  application = Application.start();
  application.register("passkey-autofill", PasskeyAutofillController);
  application.register(
    "authflow-passkey-request",
    AuthflowPasskeyRequestController
  );
  application.register("passkey-webview-check", PasskeyWebViewCheckController);
  application.register(
    "authflow-passkey-creation",
    AuthflowPasskeyCreationController
  );
});

afterAll(() => {
  application.stop();
  jest.useRealTimers();
});

beforeEach(() => {
  requests = [];
  submitClicks = 0;
  requestSubmitClicks = 0;
  isConditionalMediationAvailable = jest.fn(async () => true);
  Object.defineProperty(window, "PublicKeyCredential", {
    configurable: true,
    value: class {
      static isConditionalMediationAvailable = isConditionalMediationAvailable;
    },
  });
  Object.defineProperty(window.navigator, "credentials", {
    configurable: true,
    value: {
      get: jest.fn(
        async (options: CredentialRequestOptions) =>
          new Promise((resolve, reject) => {
            const request: PendingRequest = {
              options,
              resolve: (credential) => {
                request.settled = true;
                resolve(credential);
              },
              reject: (err) => {
                request.settled = true;
                reject(err);
              },
              settled: false,
              othersPending: requests.filter((r) => !r.settled).length,
            };
            requests.push(request);
            options.signal?.addEventListener("abort", () => {
              request.reject(
                new DOMException("The operation was aborted.", "AbortError")
              );
            });
          })
      ),
    },
  });
  jest.spyOn(console, "error").mockImplementation(() => {});
  jest.spyOn(console, "warn").mockImplementation(() => {});
});

afterEach(async () => {
  document.body.innerHTML = "";
  await flush();
  jest.clearAllTimers();
  jest.restoreAllMocks();
  axiosMock.mockReset();
  delete (window as any).webkit;
  delete (window as any).authgearBridge;
  window.sessionStorage.clear();
});

// Stimulus connects controllers from a MutationObserver,
// and the controller awaits a few promises before calling navigator.credentials.get.
async function flush(): Promise<void> {
  for (let i = 0; i < 10; i++) {
    await Promise.resolve();
  }
}

async function render(): Promise<void> {
  document.body.innerHTML = `
    <div data-controller="passkey-autofill" data-passkey-autofill-options-value='${OPTIONS_JSON}'>
      <input type="hidden" data-passkey-autofill-target="input">
      <button type="button" data-passkey-autofill-target="submit"></button>
    </div>
    <div data-controller="authflow-passkey-request passkey-webview-check" data-authflow-passkey-request-options-value='${OPTIONS_JSON}' data-passkey-webview-check-options-value='${OPTIONS_JSON}'>
      <button type="button" id="use-passkey" data-action="click->authflow-passkey-request#use" data-authflow-passkey-request-target="button"></button>
      <input type="hidden" id="passkey-request-input" data-authflow-passkey-request-target="input" data-passkey-webview-check-target="input">
      <button type="button" id="passkey-request-submit" data-authflow-passkey-request-target="submit" data-passkey-webview-check-target="submit"></button>
    </div>
  `;
  document
    .querySelector("button")
    ?.addEventListener("click", () => (submitClicks += 1));
  document
    .getElementById("passkey-request-submit")
    ?.addEventListener("click", () => (requestSubmitClicks += 1));
  await flush();
}

async function advance(ms: number): Promise<void> {
  jest.advanceTimersByTime(ms);
  await flush();
}

function makeCredential() {
  return {
    id: "credential-id",
    type: "public-key",
    response: {
      authenticatorData: new Uint8Array([1]).buffer,
      clientDataJSON: new Uint8Array([2]).buffer,
      signature: new Uint8Array([3]).buffer,
      userHandle: null,
    },
    getClientExtensionResults: () => ({}),
  };
}

async function showPage(persisted: boolean): Promise<void> {
  window.dispatchEvent(new PageTransitionEvent("pageshow", { persisted }));
  await flush();
}

type BridgeHandler = (
  message: Record<string, any>
) => Promise<Record<string, unknown>>;

// The messages sent through the fake bridge, parsed.
let bridgeMessages: Record<string, any>[];

// Installs a fake WebView bridge on window, in the shape of the platform.
// handler answers each message with the reply, without the id.
function installBridge(platform: "ios" | "android", handler: BridgeHandler) {
  bridgeMessages = [];
  const answer = async (text: string): Promise<string> => {
    const message = JSON.parse(text);
    bridgeMessages.push(message);
    const reply = await handler(message);
    return JSON.stringify({ id: message.id, ...reply });
  };
  if (platform === "ios") {
    (window as any).webkit = {
      messageHandlers: { authgearBridge: { postMessage: answer } },
    };
    return;
  }
  const android: {
    postMessage: (text: string) => void;
    onmessage: ((event: MessageEvent) => void) | null;
  } = {
    postMessage: (text) => {
      void answer(text).then(
        (data) => android.onmessage?.(new MessageEvent("message", { data })),
        () => {}
      );
    },
    onmessage: null,
  };
  (window as any).authgearBridge = android;
}

// Records the message ID of each passkey:error, as AuthflowV2PasskeyErrorController shows it.
function recordPasskeyErrors(): (string | null)[] {
  const messageIDs: (string | null)[] = [];
  const listener = (e: Event) =>
    messageIDs.push(
      getAuthflowV2PasskeyErrorMessageID((e as CustomEvent).detail)
    );
  document.addEventListener("passkey:error", listener);
  afterEachCleanups.push(() =>
    document.removeEventListener("passkey:error", listener)
  );
  return messageIDs;
}

const afterEachCleanups: (() => void)[] = [];
afterEach(() => {
  afterEachCleanups.splice(0).forEach((f) => f());
});

function notAllowed(): DOMException {
  return new DOMException("The operation is not allowed.", "NotAllowedError");
}

describe("PasskeyAutofillController", () => {
  it("requests with the options on the page and conditional mediation", async () => {
    await render();

    expect(requests).toHaveLength(1);
    const options = requests[0].options;
    expect(options.mediation).toEqual("conditional");
    expect(options.signal).toBeDefined();
    expect(Array.from(options.publicKey?.challenge as Uint8Array)).toEqual([
      1, 2, 3,
    ]);
    expect(options.publicKey?.rpId).toEqual("localhost");
    expect(axiosMock).not.toHaveBeenCalled();
  });

  it("submits the chosen passkey", async () => {
    await render();

    requests[0].resolve(makeCredential());
    await flush();

    const input = document.querySelector("input");
    expect(JSON.parse(input?.value ?? "")).toMatchObject({
      id: "credential-id",
      type: "public-key",
    });
    expect(submitClicks).toEqual(1);

    // The page changes, so there is no retry.
    await advance(60000);
    expect(requests).toHaveLength(1);
  });

  it("retries with the same options after the request fails", async () => {
    await render();

    await advance(10000);
    requests[0].reject(notAllowed());
    await flush();
    expect(requests).toHaveLength(1);

    await advance(1000);
    expect(requests).toHaveLength(2);
    expect(requests[1].options.mediation).toEqual("conditional");
    expect(
      Array.from(requests[1].options.publicKey?.challenge as Uint8Array)
    ).toEqual([1, 2, 3]);
    expect(axiosMock).not.toHaveBeenCalled();
  });

  it("stops retrying after the request fails instantly three times in a row", async () => {
    await render();

    requests[0].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(2);

    requests[1].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(3);

    requests[2].reject(notAllowed());
    await flush();
    await advance(60000);
    expect(requests).toHaveLength(3);
  });

  it("counts instant failures in a row only", async () => {
    await render();

    requests[0].reject(notAllowed());
    await flush();
    await advance(1000);
    requests[1].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(3);

    // A request that was pending for a while resets the count.
    await advance(10000);
    requests[2].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(4);

    requests[3].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(5);
  });

  it("does not retry an error that a retry cannot fix", async () => {
    await render();

    requests[0].reject(
      new DOMException("The RP ID is not valid.", "SecurityError")
    );
    await flush();
    await advance(60000);

    expect(requests).toHaveLength(1);
  });

  it("aborts the request and stops retrying when disconnected", async () => {
    await render();
    const signal = requests[0].options.signal;

    document.body.innerHTML = "";
    await flush();

    expect(signal?.aborted).toEqual(true);
    await advance(60000);
    expect(requests).toHaveLength(1);
  });

  it("does not request when disconnected before the availability check resolves", async () => {
    let resolveAvailable: (available: boolean) => void = () => {};
    isConditionalMediationAvailable.mockImplementation(
      async () =>
        new Promise((resolve) => {
          resolveAvailable = resolve;
        })
    );
    await render();

    document.body.innerHTML = "";
    await flush();
    resolveAvailable(true);
    await advance(60000);

    expect(requests).toHaveLength(0);
  });

  it("does not request when conditional mediation is unavailable", async () => {
    isConditionalMediationAvailable.mockResolvedValue(false);
    await render();
    await advance(60000);

    expect(requests).toHaveLength(0);
  });

  it("gives each request its own abort signal", async () => {
    await render();
    await advance(10000);
    requests[0].reject(notAllowed());
    await flush();
    await advance(1000);
    expect(requests).toHaveLength(2);

    expect(requests[1].options.signal).not.toBe(requests[0].options.signal);

    // The first request ended, so nothing aborts its signal again.
    document.body.innerHTML = "";
    await flush();
    expect(requests[0].options.signal?.aborted).toEqual(false);
    expect(requests[1].options.signal?.aborted).toEqual(true);
  });

  it("aborts nothing when it stops while waiting to retry", async () => {
    await render();
    await advance(10000);
    requests[0].reject(notAllowed());
    await flush();

    document.body.innerHTML = "";
    await flush();
    await advance(60000);

    expect(requests).toHaveLength(1);
    expect(requests[0].options.signal?.aborted).toEqual(false);
  });

  it("starts again when the page is restored from the cache", async () => {
    await render();
    expect(requests).toHaveLength(1);

    await showPage(false);
    expect(requests).toHaveLength(1);

    await showPage(true);
    expect(requests).toHaveLength(2);
    expect(requests[0].options.signal?.aborted).toEqual(true);
    expect(requests[1].options.mediation).toEqual("conditional");
    expect(requests[1].othersPending).toEqual(0);
  });

  it("steps aside while the passkey dialog is open", async () => {
    await render();
    expect(requests).toHaveLength(1);

    document.getElementById("use-passkey")?.click();
    await flush();

    expect(requests).toHaveLength(2);
    expect(requests[0].options.signal?.aborted).toEqual(true);
    expect(requests[1].options.mediation).toBeUndefined();
    expect(requests[1].othersPending).toEqual(0);

    // Cancel the dialog. Autofill does not start again on this page.
    requests[1].reject(notAllowed());
    await flush();
    await advance(60000);
    expect(requests).toHaveLength(2);

    // The button opens its dialog again without cancelling an autofill request.
    document.getElementById("use-passkey")?.click();
    await flush();
    expect(requests).toHaveLength(3);
    expect(requests[2].options.mediation).toBeUndefined();
    expect(requests[2].othersPending).toEqual(0);

    // Autofill is offered again when the page is restored from the cache.
    requests[2].reject(notAllowed());
    await flush();
    await showPage(true);
    expect(requests).toHaveLength(4);
    expect(requests[3].options.mediation).toEqual("conditional");
  });
});

describe("AuthflowPasskeyRequestController", () => {
  it("disables the button while the request is pending", async () => {
    await render();
    const button = document.getElementById("use-passkey") as HTMLButtonElement;
    expect(button.disabled).toEqual(false);

    button.click();
    await flush();
    expect(requests).toHaveLength(2);
    expect(button.disabled).toEqual(true);

    // More taps do not start more requests.
    button.click();
    button.click();
    await flush();
    expect(requests).toHaveLength(2);

    // Cancel the dialog.
    requests[1].reject(notAllowed());
    await flush();
    expect(button.disabled).toEqual(false);

    button.click();
    await flush();
    expect(requests.filter((r) => r.options.mediation == null)).toHaveLength(2);
  });

  it("keeps the button disabled after a passkey is chosen", async () => {
    await render();
    const button = document.getElementById("use-passkey") as HTMLButtonElement;

    button.click();
    await flush();
    requests[1].resolve(makeCredential());
    await flush();

    expect(button.disabled).toEqual(true);
  });

  it("enables the button when the page is restored from the cache", async () => {
    await render();
    const button = document.getElementById("use-passkey") as HTMLButtonElement;

    button.click();
    await flush();
    requests[1].resolve(makeCredential());
    await flush();
    expect(button.disabled).toEqual(true);

    await showPage(false);
    expect(button.disabled).toEqual(true);

    await showPage(true);
    expect(button.disabled).toEqual(false);

    button.click();
    await flush();
    expect(button.disabled).toEqual(true);
    expect(requests.filter((r) => r.options.mediation == null)).toHaveLength(2);
  });
});

describe("passkey buttons when passkey is not supported", () => {
  beforeEach(() => {
    delete (window as any).PublicKeyCredential;
  });

  it("shows that passkey is not supported when the request button is tapped", async () => {
    const errors = recordPasskeyErrors();
    await render();
    const button = document.getElementById("use-passkey") as HTMLButtonElement;
    expect(button.disabled).toEqual(false);

    button.click();
    await flush();
    expect(errors).toEqual(["data-passkey-not-supported"]);
    expect(requests).toHaveLength(0);
    expect(button.disabled).toEqual(false);
  });

  it("shows that passkey is not supported when the creation button is tapped", async () => {
    const errors = recordPasskeyErrors();
    document.body.innerHTML = `
      <div data-controller="authflow-passkey-creation" data-authflow-passkey-creation-options-value="{}">
        <button type="button" id="create-passkey" data-action="click->authflow-passkey-creation#create" data-authflow-passkey-creation-target="button" disabled></button>
        <input type="hidden" data-authflow-passkey-creation-target="input">
        <button type="button" data-authflow-passkey-creation-target="submit"></button>
      </div>
    `;
    await flush();
    const button = document.getElementById(
      "create-passkey"
    ) as HTMLButtonElement;
    expect(button.disabled).toEqual(false);

    button.click();
    await flush();
    expect(errors).toEqual(["data-passkey-not-supported"]);
  });
});

describe("PasskeyAutofillController with the WebView bridge", () => {
  for (const platform of ["ios", "android"] as const) {
    it(`does not offer autofill on ${platform}`, async () => {
      installBridge(platform, async () => ({ status: "unsupported" }));
      await render();
      await advance(60000);
      expect(requests).toHaveLength(0);

      await showPage(true);
      await advance(60000);
      expect(requests).toHaveLength(0);
    });
  }
});

describe("PasskeyWebViewCheckController", () => {
  const ALL_CAPABILITIES = [
    "credentials.get",
    "credentials.get:publicKey",
    "credentials.get:immediate",
  ];
  const BRIDGE_CREDENTIAL = {
    id: "bridge-credential-id",
    rawId: "bridge-credential-id",
    type: "public-key",
    authenticatorAttachment: "platform",
    response: {
      clientDataJSON: "Y2xpZW50",
      authenticatorData: "YXV0aA",
      signature: "c2ln",
      userHandle: "dXNlcg",
    },
    clientExtensionResults: {},
  };

  // Answers bridge.capabilities with capabilities, and credentials.get with credentialsGet.
  function installCheckBridge(
    platform: "ios" | "android",
    credentialsGet: BridgeHandler,
    capabilities: unknown = ALL_CAPABILITIES
  ) {
    installBridge(platform, async (message) => {
      if (message.type === "bridge.capabilities") {
        return { status: "ok", capabilities };
      }
      if (message.type === "credentials.get") {
        return credentialsGet(message);
      }
      return { status: "unsupported" };
    });
  }

  function credentialsGetMessages() {
    return bridgeMessages.filter((m) => m.type === "credentials.get");
  }

  function requestInputValue(): string {
    return (
      document.getElementById("passkey-request-input") as HTMLInputElement
    ).value;
  }

  for (const platform of ["ios", "android"] as const) {
    describe(platform, () => {
      it("asks for a passkey of this device with the options on the page", async () => {
        installCheckBridge(platform, async () => ({ status: "no_credential" }));
        await render();

        expect(bridgeMessages.map((m) => m.type)).toEqual([
          "bridge.capabilities",
          "credentials.get",
        ]);
        const message = credentialsGetMessages()[0];
        expect(message.mediation).toEqual("immediate");
        // The challenge is still the base64url string.
        expect(message.publicKey).toEqual(JSON.parse(OPTIONS_JSON).publicKey);
      });

      it("submits the passkey", async () => {
        installCheckBridge(platform, async () => ({
          status: "ok",
          credential: BRIDGE_CREDENTIAL,
        }));
        await render();
        // The Android bridge takes a few more promises to reply.
        await flush();

        expect(JSON.parse(requestInputValue())).toEqual(BRIDGE_CREDENTIAL);
        expect(requestSubmitClicks).toEqual(1);
      });
    });
  }

  it("does not ask without every capability it needs", async () => {
    for (const missing of ALL_CAPABILITIES) {
      window.sessionStorage.clear();
      installCheckBridge(
        "ios",
        async () => ({ status: "ok", credential: BRIDGE_CREDENTIAL }),
        ALL_CAPABILITIES.filter((c) => c !== missing)
      );
      await render();

      expect(bridgeMessages.map((m) => m.type)).toEqual([
        "bridge.capabilities",
      ]);
      expect(requestSubmitClicks).toEqual(0);
      document.body.innerHTML = "";
      await flush();
    }
  });

  it("does not ask when bridge.capabilities is rejected", async () => {
    bridgeMessages = [];
    (window as any).webkit = {
      messageHandlers: {
        authgearBridge: {
          postMessage: async (text: string) => {
            bridgeMessages.push(JSON.parse(text));
            throw new Error("origin is not allowed");
          },
        },
      },
    };
    await render();

    expect(bridgeMessages.map((m) => m.type)).toEqual(["bridge.capabilities"]);
    expect(requestSubmitClicks).toEqual(0);
  });

  it("does not submit a credential that is not a passkey", async () => {
    installCheckBridge("ios", async () => ({
      status: "ok",
      credential: { ...BRIDGE_CREDENTIAL, type: "password" },
    }));
    await render();

    expect(credentialsGetMessages()).toHaveLength(1);
    expect(requestSubmitClicks).toEqual(0);
    expect(requestInputValue()).toEqual("");
  });

  it("does nothing visible without a passkey", async () => {
    const replies: (() => Promise<Record<string, unknown>>)[] = [
      async () => ({ status: "no_credential" }),
      async () => ({ status: "cancelled" }),
      async () => ({ status: "unsupported" }),
      async () => ({ status: "error", message: "failed" }),
      async () => {
        throw new Error("transport failed");
      },
    ];
    for (const reply of replies) {
      window.sessionStorage.clear();
      installCheckBridge("ios", reply);
      await render();

      expect(credentialsGetMessages()).toHaveLength(1);
      expect(requestSubmitClicks).toEqual(0);
      expect(requestInputValue()).toEqual("");
      document.body.innerHTML = "";
      await flush();
    }
  });

  it("asks once per WebView", async () => {
    installCheckBridge("ios", async () => ({ status: "no_credential" }));
    await render();
    expect(credentialsGetMessages()).toHaveLength(1);

    document.body.innerHTML = "";
    await flush();
    await render();
    await showPage(true);
    await advance(60000);

    expect(bridgeMessages).toHaveLength(2);
    expect(credentialsGetMessages()).toHaveLength(1);
  });

  it("asks on the next page when the page was gone before asking", async () => {
    let resolveCapabilities: () => void = () => {};
    let first = true;
    installBridge("ios", async (message) => {
      if (message.type === "bridge.capabilities") {
        if (first) {
          first = false;
          await new Promise<void>((resolve) => {
            resolveCapabilities = resolve;
          });
        }
        return { status: "ok", capabilities: ALL_CAPABILITIES };
      }
      return { status: "no_credential" };
    });
    await render();

    document.body.innerHTML = "";
    await flush();
    resolveCapabilities();
    await flush();
    expect(credentialsGetMessages()).toHaveLength(0);

    await render();
    expect(credentialsGetMessages()).toHaveLength(1);
  });

  it("ignores the reply after the page changed", async () => {
    let resolveReply: (reply: Record<string, unknown>) => void = () => {};
    installCheckBridge(
      "ios",
      async () =>
        new Promise((resolve) => {
          resolveReply = resolve;
        })
    );
    await render();
    const input = document.getElementById(
      "passkey-request-input"
    ) as HTMLInputElement;
    expect(credentialsGetMessages()).toHaveLength(1);

    document.body.innerHTML = "";
    await flush();
    resolveReply({ status: "ok", credential: BRIDGE_CREDENTIAL });
    await flush();

    expect(input.value).toEqual("");
    expect(requestSubmitClicks).toEqual(0);
  });

  it("leaves the passkey button as it is", async () => {
    installCheckBridge("ios", async () => ({ status: "no_credential" }));
    await render();
    expect(requests).toHaveLength(0);

    document.getElementById("use-passkey")?.click();
    await flush();

    expect(requests).toHaveLength(1);
    expect(requests[0].options.mediation).toBeUndefined();
    expect(
      Array.from(requests[0].options.publicKey?.challenge as Uint8Array)
    ).toEqual([1, 2, 3]);
  });

  it("does nothing without the bridge", async () => {
    await render();

    expect(window.sessionStorage.length).toEqual(0);
    expect(requestSubmitClicks).toEqual(0);
  });
});
