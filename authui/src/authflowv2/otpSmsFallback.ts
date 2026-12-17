import { Controller } from "@hotwired/stimulus";

const SMS_FALLBACK_DELAY_MS = 3000;
const OPEN_PADDING_PX = 24;

// WhatsApp OTP can offer SMS after a short wait. SMS never arms the reverse notice.
export class OtpSmsFallbackController extends Controller {
  timeoutId = 0;

  connect() {
    this.element.setAttribute("aria-hidden", "true");
    this.measureOpenHeight();
    this.timeoutId = window.setTimeout(() => {
      this.element.classList.add("is-visible");
      this.element.removeAttribute("aria-hidden");
    }, SMS_FALLBACK_DELAY_MS);
  }

  // max-height has to cover the real open size. A taller cap finishes early
  // and the card pops open instead of easing for the full 720ms.
  measureOpenHeight() {
    const notice = this.element.querySelector(".otp-sms-fallback__notice");
    if (!(notice instanceof HTMLElement)) {
      return;
    }
    if (!(this.element instanceof HTMLElement)) {
      return;
    }
    const open = notice.offsetHeight + OPEN_PADDING_PX;
    this.element.style.setProperty("--otp-sms-fallback-open", `${open}px`);
  }

  disconnect() {
    window.clearTimeout(this.timeoutId);
  }
}
