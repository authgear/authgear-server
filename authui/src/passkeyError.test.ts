import { describe, it, expect } from "@jest/globals";
import {
  getAuthflowV2PasskeyErrorMessageID,
  markDuplicateCreationError,
} from "./passkeyError";

describe("getAuthflowV2PasskeyErrorMessageID", () => {
  const cases: [string, unknown, string | null][] = [
    [
      "iOS 17 Safari cancel",
      new DOMException(
        "The operation couldn’t be completed. (com.apple.AuthenticationServices.AuthorizationError error 1001.)",
        "NotAllowedError"
      ),
      null,
    ],
    [
      "older Safari cancel",
      new DOMException(
        "This request has been cancelled by the user.",
        "NotAllowedError"
      ),
      null,
    ],
    [
      "Chrome cancel or timeout",
      new DOMException(
        "The operation either timed out or was not allowed. See: https://www.w3.org/TR/webauthn-2/#sctn-privacy-considerations-client.",
        "NotAllowedError"
      ),
      null,
    ],
    [
      "Firefox cancel",
      new DOMException("The operation was aborted. ", "AbortError"),
      null,
    ],
    [
      "Safari timeout",
      new DOMException(
        "The operation would yield an incorrect node tree.",
        "HierarchyRequestError"
      ),
      null,
    ],
    [
      "operation failed",
      new DOMException("Operation failed.", "NotAllowedError"),
      "data-invalid-passkey-or-not-supported",
    ],
    [
      "Firefox security key",
      new DOMException(
        "An attempt was made to use an object that is not, or is no longer, usable",
        "InvalidStateError"
      ),
      "data-no-passkey",
    ],
    [
      "Safari duplicate",
      new DOMException(
        "At least one credential matches an entry of the excludeCredentials list in the platform attached authenticator.",
        "InvalidStateError"
      ),
      "data-passkey-duplicate",
    ],
    [
      // The message alone is not enough, see markDuplicateCreationError.
      "iOS 26 Safari InvalidStateError without the creation context",
      new DOMException(
        "The object is in an invalid state.",
        "InvalidStateError"
      ),
      "data-passkey-not-supported",
    ],
    [
      "Chrome duplicate",
      new DOMException(
        "The user attempted to register an authenticator that contains one of the credentials already registered with the relying party.",
        "InvalidStateError"
      ),
      "data-passkey-duplicate",
    ],
    [
      "browser rejects empty allowCredentials",
      new DOMException("allowCredentials must not be empty", "NotAllowedError"),
      "data-passkey-not-supported",
    ],
    [
      "passkey API unavailable",
      new Error("passkey is not available"),
      "data-passkey-not-supported",
    ],
    [
      "NotSupportedError",
      new DOMException("Not supported", "NotSupportedError"),
      "data-passkey-not-supported",
    ],
  ];

  it.each(cases)("%s", (_name, err, expected) => {
    expect(getAuthflowV2PasskeyErrorMessageID(err)).toBe(expected);
  });
});

describe("markDuplicateCreationError", () => {
  const iOS26Error = () =>
    new DOMException("The object is in an invalid state.", "InvalidStateError");
  const withExclude = {
    publicKey: {
      excludeCredentials: [{ type: "public-key", id: new Uint8Array([1]) }],
    },
  } as unknown as CredentialCreationOptions;
  const withoutExclude = {
    publicKey: { excludeCredentials: [] },
  } as unknown as CredentialCreationOptions;

  it("marks iOS 26 Safari duplicate when excludeCredentials was sent", () => {
    const err = markDuplicateCreationError(iOS26Error(), withExclude);
    expect(getAuthflowV2PasskeyErrorMessageID(err)).toBe(
      "data-passkey-duplicate"
    );
  });

  it("does not mark InvalidStateError when excludeCredentials was empty", () => {
    const err = markDuplicateCreationError(iOS26Error(), withoutExclude);
    expect(getAuthflowV2PasskeyErrorMessageID(err)).toBe(
      "data-passkey-not-supported"
    );
  });

  it("does not mark other errors", () => {
    const err = new DOMException("Not supported", "NotSupportedError");
    expect(markDuplicateCreationError(err, withExclude)).toBe(err);
  });

  it("keeps the Firefox security key error", () => {
    const err = new DOMException(
      "An attempt was made to use an object that is not, or is no longer, usable",
      "InvalidStateError"
    );
    expect(markDuplicateCreationError(err, withExclude)).toBe(err);
    expect(getAuthflowV2PasskeyErrorMessageID(err)).toBe("data-no-passkey");
  });
});
