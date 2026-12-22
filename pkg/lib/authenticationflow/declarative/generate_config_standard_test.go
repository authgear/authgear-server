package declarative

import (
	"bytes"
	"encoding/json"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"sigs.k8s.io/yaml"

	"github.com/authgear/authgear-server/pkg/lib/config"
	_ "github.com/authgear/authgear-server/pkg/lib/oauthrelyingparty/google"
)

const testStandardFlowsEmailPhoneAllOf = `
authentication:
  identities:
  - login_id
  primary_authenticators:
  - password
  - oob_otp_email
  - oob_otp_sms
identity:
  login_id:
    keys:
    - type: email
    - type: phone
verification:
  claims:
    email:
      enabled: true
      required: true
    phone_number:
      enabled: true
      required: true
`

const testStandardFlowsEmailPhoneAllOfGoogle = `
authentication:
  identities:
  - login_id
  - oauth
  primary_authenticators:
  - password
  - oob_otp_email
  - oob_otp_sms
identity:
  login_id:
    keys:
    - type: email
    - type: phone
  oauth:
    providers:
    - alias: google
      type: google
      client_id: client-id
verification:
  claims:
    email:
      enabled: true
      required: true
    phone_number:
      enabled: true
      required: true
`

// /name is hidden from end-users by default, so it must be made fillable.
const testStandardFlowsEmailPassword = `
authentication:
  identities:
  - login_id
  primary_authenticators:
  - password
identity:
  login_id:
    keys:
    - type: email
user_profile:
  standard_attributes:
    access_control:
    - pointer: /name
      access_control:
        end_user: readwrite
        bearer: readonly
        portal_ui: readwrite
`

var testStandardFlowsProfileFields = []*config.AuthenticationFlowFormField{
	{UserProfile: &config.AuthenticationFlowFormFieldUserProfile{Pointer: "/name", Required: true}},
}

func TestGenerateStandardFlows(t *testing.T) {
	Convey("GenerateStandardFlows", t, func() {
		generate := func(cfgStr string, opts GenerateOptions) *config.AuthenticationFlowConfig {
			jsonData, err := yaml.YAMLToJSON([]byte(cfgStr))
			So(err, ShouldBeNil)

			var appConfig config.AppConfig
			decoder := json.NewDecoder(bytes.NewReader(jsonData))
			err = decoder.Decode(&appConfig)
			So(err, ShouldBeNil)

			config.PopulateDefaultValues(&appConfig)

			return GenerateStandardFlows(&appConfig, opts)
		}

		assertSignupAndPromote := func(flows *config.AuthenticationFlowConfig, expected string) {
			expectedJSON, err := yaml.YAMLToJSON([]byte(expected))
			So(err, ShouldBeNil)

			So(flows.SignupFlows, ShouldHaveLength, 1)
			signupJSON, err := json.Marshal(flows.SignupFlows[0])
			So(err, ShouldBeNil)
			So(string(signupJSON), ShouldEqualJSON, string(expectedJSON))

			So(flows.PromoteFlows, ShouldHaveLength, 1)
			promoteJSON, err := json.Marshal(flows.PromoteFlows[0])
			So(err, ShouldBeNil)
			So(string(promoteJSON), ShouldEqualJSON, string(expectedJSON))
		}

		Convey("all_of email and phone with required verification", func() {
			flows := generate(testStandardFlowsEmailPhoneAllOf, GenerateOptions{
				SignupLoginIDs: SignupLoginIDsAllOf,
			})
			assertSignupAndPromote(flows, `
name: default
standard: true
steps:
- name: signup_identify
  type: identify
  one_of:
  - identification: email
    steps:
    - type: verify
      target_step: signup_identify
    - name: signup_identify_phone
      type: identify
      one_of:
      - identification: phone
    - type: verify
      target_step: signup_identify_phone
    - name: authenticate_primary_phone
      type: create_authenticator
      one_of:
      - authentication: primary_oob_otp_sms
        target_step: signup_identify_phone
    - name: authenticate_primary_email
      type: create_authenticator
      one_of:
      - authentication: primary_password
      - authentication: primary_oob_otp_email
        target_step: signup_identify
`)
		})

		Convey("all_of with an OAuth provider identifies phone but not email after OAuth", func() {
			flows := generate(testStandardFlowsEmailPhoneAllOfGoogle, GenerateOptions{
				SignupLoginIDs: SignupLoginIDsAllOf,
			})
			assertSignupAndPromote(flows, `
name: default
standard: true
steps:
- name: signup_identify
  type: identify
  one_of:
  - identification: email
    steps:
    - type: verify
      target_step: signup_identify
    - name: signup_identify_phone
      type: identify
      one_of:
      - identification: phone
    - type: verify
      target_step: signup_identify_phone
    - name: authenticate_primary_phone
      type: create_authenticator
      one_of:
      - authentication: primary_oob_otp_sms
        target_step: signup_identify_phone
    - name: authenticate_primary_email
      type: create_authenticator
      one_of:
      - authentication: primary_password
      - authentication: primary_oob_otp_email
        target_step: signup_identify
  - identification: oauth
    steps:
    - name: signup_identify_phone
      type: identify
      one_of:
      - identification: phone
    - type: verify
      target_step: signup_identify_phone
    - name: authenticate_primary_phone
      type: create_authenticator
      one_of:
      - authentication: primary_oob_otp_sms
        target_step: signup_identify_phone
`)
		})

		Convey("form fields add a fill_form step after identify", func() {
			flows := generate(testStandardFlowsEmailPassword, GenerateOptions{
				SignupFormFields: testStandardFlowsProfileFields,
			})
			assertSignupAndPromote(flows, `
name: default
standard: true
steps:
- name: signup_identify
  type: identify
  one_of:
  - identification: email
    steps:
    - type: verify
      target_step: signup_identify
    - name: authenticate_primary_email
      type: create_authenticator
      one_of:
      - authentication: primary_password
- type: fill_form
  form:
    name: signup_profile
    fields:
    - user_profile:
        pointer: /name
        required: true
`)
		})

		Convey("fill_form comes before prompt_create_passkey", func() {
			flows := generate(`
authentication:
  identities:
  - login_id
  - passkey
  primary_authenticators:
  - password
  - passkey
identity:
  login_id:
    keys:
    - type: username
`, GenerateOptions{SignupFormFields: testStandardFlowsProfileFields})
			steps := flows.SignupFlows[0].Steps
			So(steps, ShouldHaveLength, 3)
			So(steps[0].Type, ShouldEqual, config.AuthenticationFlowSignupFlowStepTypeIdentify)
			So(steps[1].Type, ShouldEqual, config.AuthenticationFlowSignupFlowStepTypeFillForm)
			So(steps[2].Type, ShouldEqual, config.AuthenticationFlowSignupFlowStepTypePromptCreatePasskey)
		})

		Convey("every flow is a default standard flow", func() {
			flows := generate(testStandardFlowsEmailPhoneAllOfGoogle, GenerateOptions{
				SignupLoginIDs:   SignupLoginIDsAllOf,
				SignupFormFields: testStandardFlowsProfileFields,
			})

			So(flows.SignupFlows, ShouldHaveLength, 1)
			So(flows.PromoteFlows, ShouldHaveLength, 1)
			So(flows.LoginFlows, ShouldHaveLength, 1)
			So(flows.SignupLoginFlows, ShouldHaveLength, 1)
			So(flows.ReauthFlows, ShouldHaveLength, 1)
			So(flows.AccountRecoveryFlows, ShouldHaveLength, 1)

			check := func(name string, standard bool) {
				So(name, ShouldEqual, nameGeneratedFlow)
				So(standard, ShouldBeTrue)
			}
			check(flows.SignupFlows[0].Name, flows.SignupFlows[0].Standard)
			check(flows.PromoteFlows[0].Name, flows.PromoteFlows[0].Standard)
			check(flows.LoginFlows[0].Name, flows.LoginFlows[0].Standard)
			check(flows.SignupLoginFlows[0].Name, flows.SignupLoginFlows[0].Standard)
			check(flows.ReauthFlows[0].Name, flows.ReauthFlows[0].Standard)
			check(flows.AccountRecoveryFlows[0].Name, flows.AccountRecoveryFlows[0].Standard)
		})

		Convey("account recovery flow is left out when nothing is recoverable", func() {
			flows := generate(`
authentication:
  identities:
  - login_id
  primary_authenticators:
  - password
identity:
  login_id:
    keys:
    - type: username
`, GenerateOptions{})
			So(flows.AccountRecoveryFlows, ShouldBeEmpty)
		})
	})
}
