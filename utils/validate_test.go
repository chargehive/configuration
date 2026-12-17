package utils

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/chargehive/configuration"
	"github.com/chargehive/configuration/selector"
	"github.com/go-playground/assert/v2"
)

// test for additional unknown fields
func TestChargeLabelVariables(t *testing.T) {
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.label.unsubscribed","operator":"Equal","values":["True"]}]},"spec":{"library":"paysafe","configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiIsInNpbmdsZVVzZVRva2VuVXNlcm5hbWUiOiIifQ=="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	// _ = PrettyPrint(errs)
	assert.Equal(t, errs, map[string]string{})
}

// A charge reference is matched by name, like a label: charge.references.<name>.
func TestChargeReferenceVariables(t *testing.T) {
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.references.orderType","operator":"Equal","values":["renewal"]}]},"spec":{"library":"paysafe","configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiIsInNpbmdsZVVzZVRva2VuVXNlcm5hbWUiOiIifQ=="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	assert.Equal(t, errs, map[string]string{})
}

// TestDeprecatedEnablePCIBStillValidates guards the reason Connector.EnablePCIB is
// still declared. Nothing reads it any more, but Validate decodes with
// DisallowUnknownFields, so deleting the field would fail `chive validate` and
// `chive apply` for every stored config that still sets it. If this starts
// reporting `json: unknown field "enablePCIB"`, the field was removed before those
// configs were cleaned up.
func TestDeprecatedEnablePCIBStillValidates(t *testing.T) {
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[]},"spec":{"library":"paysafe","enablePCIB":true,"configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiIsInNpbmdsZVVzZVRva2VuVXNlcm5hbWUiOiIifQ=="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	assert.Equal(t, errs, map[string]string{})
}

// test for additional unknown fields
func TestAdditionalUnknownFields(t *testing.T) {
	rawJson := []byte(`{"Kind":"Connector","metadata":{"projectId":"change-me","bob":"cat","Name":"change-me","uuid":"","displayName":"","description":"","annotations":null,"labels":null,"disabled":true},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"paypal-websitepaymentspro","configuration":"eyJhcGlVc2VybmFtZSI6IkNIQU5HRS1NRSIsImFwaVBhc3N3b3JkIjoiQ0hBTkdFLU1FIiwiYXBpU2lnbmF0dXJlIjoiQ0hBTkdFLU1FIiwic3VwcG9ydGVkQ3VycmVuY2llcyI6WyJVU0QiXSwiY2FyZGluYWxQcm9jZXNzb3JJRCI6bnVsbCwiY2FyZGluYWxNZXJjaGFudElEIjpudWxsLCJjYXJkaW5hbFRyYW5zYWN0aW9uUHciOm51bGwsImNhcmRpbmFsVHJhbnNhY3Rpb25VUkwiOm51bGwsImNhcmRpbmFsQVBJSWRlbnRpZmllciI6bnVsbCwiY2FyZGluYWxBUElLZXkiOm51bGwsImNhcmRpbmFsT3JnVW5pdElEIjpudWxsLCJlbnZpcm9ubWVudCI6InNhbmRib3gifQ=="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	// _ = PrettyPrint(errs)
	assert.Equal(t, errs["json"], "json: unknown field \"bob\"")
}

// TestTokenType test for preferredToken
func TestTokenType(t *testing.T) {
	rawJson := []byte(`{"Kind":"SchedulerOnDemand","metadata":{"projectId":"change-me","Name":"change-me","uuid":"","displayName":"","description":"","annotations":null,"labels":null,"disabled":true},"specVersion":"v1","selector":{"priority":50,"expressions":[]},"spec":{
    "schedule": {
      "attemptConfig": {
        "poolType": "single",
        "methodSelector": "all",
        "connectorLimit": 1,
        "methodLimit": 1,
        "cascadeDelay": 0,
        "shouldTokenize": true,
        "preferredTokens": [
					"TS_NETWORK_TOKEN"
				],
        "overridePoolConnectorIDs": [
          "adyen-usd-test"
        ]
      },
      "timeDelay": 0,
      "timeDelayOrigin": "initialisation",
      "timeDelaySync": "Earliest",
      "timeSyncHour": 0,
      "timeSyncZone": "CIT"
    }
  }}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	//_ = PrettyPrint(errs)
	assert.Equal(t, len(errs), 0)
}

// test for missing field
func TestMissingFields(t *testing.T) {
	rawJson := []byte(`{"kind":"Connector","metadata":{"displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"paypal-websitepaymentspro","configuration":"eyJhcGlQYXNzd29yZCI6bnVsbCwiYXBpU2lnbmF0dXJlIjoiQ0hBTkdFLU1FIiwic3VwcG9ydGVkQ3VycmVuY2llcyI6WyJVU0QiXSwiY2FyZGluYWxQcm9jZXNzb3JJRCI6IkNIQU5HRS1NRSIsImNhcmRpbmFsTWVyY2hhbnRJRCI6IkNIQU5HRS1NRSIsImNhcmRpbmFsVHJhbnNhY3Rpb25QdyI6IkNIQU5HRS1NRSIsImNhcmRpbmFsVHJhbnNhY3Rpb25VUkwiOiJDSEFOR0UtTUUiLCJjYXJkaW5hbEFQSUlkZW50aWZpZXIiOiJDSEFOR0UtTUUiLCJjYXJkaW5hbEFQSUtleSI6IkNIQU5HRS1NRSIsImNhcmRpbmFsT3JnVW5pdElEIjoiQ0hBTkdFLU1FIiwiZW52aXJvbm1lbnQiOiJzYW5kYm94In0="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	// _ = PrettyPrint(errs)
	assert.Equal(t, 3, len(errs))
	assert.Equal(t, errs["PayPalWebsitePaymentsProCredentials.APIUsername"], "APIUsername is a required field") // missing field
	assert.Equal(t, errs["PayPalWebsitePaymentsProCredentials.APIPassword"], "APIPassword is a required field") // null field
	assert.Equal(t, errs["Definition.MetaData.Name"], "Name is a required field")
}

// test for invalid values in correct fields
func TestValidation(t *testing.T) {
	rawJson := []byte(`{"Kind":"Connector","metadata":{"projectId":"change-me","Name":"change-me","uuid":"","displayName":"","description":"","annotations":null,"labels":null,"disabled":true},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equals","conversion":"","values":["GBP"]}]},"spec":{"library":"paypal-websitepaymentspro","configuration":"eyJhcGlVc2VybmFtZSI6IkNIQU5HRS1NRSIsImFwaVBhc3N3b3JkIjoiQ0hBTkdFLU1FIiwiYXBpU2lnbmF0dXJlIjoiQ0hBTkdFLU1FIiwic3VwcG9ydGVkQ3VycmVuY2llcyI6WyJHQVJZIl0sImNhcmRpbmFsUHJvY2Vzc29ySUQiOiJDSEFOR0UtTUUiLCJjYXJkaW5hbE1lcmNoYW50SUQiOiJDSEFOR0UtTUUiLCJjYXJkaW5hbFRyYW5zYWN0aW9uUHciOiJDSEFOR0UtTUUiLCJjYXJkaW5hbFRyYW5zYWN0aW9uVVJMIjoiQ0hBTkdFLU1FIiwiY2FyZGluYWxBUElJZGVudGlmaWVyIjoiQ0hBTkdFLU1FIiwiY2FyZGluYWxBUElLZXkiOiJDSEFOR0UtTUUiLCJjYXJkaW5hbE9yZ1VuaXRJRCI6IkNIQU5HRS1NRSIsImVudmlyb25tZW50Ijoic2FuZGJveCJ9"}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	// _ = PrettyPrint(errs)
	assert.Equal(t, 2, len(errs))
	assert.Equal(t, errs["PayPalWebsitePaymentsProCredentials.SupportedCurrencies[0]"], "SupportedCurrencies[0] must be one of [AUD BRL CAD CZK DKK EUR HKD HUF INR ILS JPY MYR MXN TWD NZD NOK PHP PLN GBP RUB SGD SEK CHF THB USD]")
	assert.Equal(t, errs["Definition.Selector.Expressions[0].Operator"], "Operator must be one of [Equal NotEqual In NotIn Exists DoesNotExists Gt Lt Like InLike NotLike NotInLike]")
}

func TestLowerCaseName(t *testing.T) {
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"UPPERCASE","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"authorizenet","configuration":"e30="}}`)
	configuration.Initialise()
	errs := Validate(rawJson, "v1")
	// _ = PrettyPrint(errs)
	assert.Equal(t, 1, len(errs))
	assert.Equal(t, errs["Definition.MetaData.Name"], "Name must be a lowercase string")
}

// Tests Emptying string/string* validation (SingleUseTokenPassword *string, singleUseTokenUsername string)
func TestEmptyFields(t *testing.T) {
	configuration.Initialise()

	// "singleUseTokenPassword":"","singleUseTokenUsername":""
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"paysafe","configuration":"eyJhY3F1aXJlciI6ImNoYW5nZS1tZSIsIm1lcmNoYW50VXJsIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiIsInNpbmdsZVVzZVRva2VuVXNlcm5hbWUiOiIifQ=="}}`)
	errs := Validate(rawJson, "v1")
	assert.Equal(t, len(errs), 0)

	// "singleUseTokenUsername":""
	rawJson = []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"paysafe","configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5Vc2VybmFtZSI6IiJ9"}}`)
	errs = Validate(rawJson, "v1")
	assert.Equal(t, 1, len(errs))
	assert.Equal(t, errs["PaySafeCredentials.SingleUseTokenPassword"], "SingleUseTokenPassword is a required field")

	// "singleUseTokenPassword":""
	rawJson = []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"paysafe","configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiJ9"}}`)
	errs = Validate(rawJson, "v1")
	assert.Equal(t, 0, len(errs))
}

// TestGPaymentsEmptyDeprecatedCerts ensures a gpayments connector with merchantToken set
// and the deprecated *string cert fields omitted (nil) validates without panicking.
// Previously this panicked: "Bad field type *string" because required_without passed on a
// nil pointer and the validator then ran gt=0 against the nil *string.
func TestGPaymentsEmptyDeprecatedCerts(t *testing.T) {
	configuration.Initialise()

	// merchantToken set; merchantCertificate / merchantCertificatePassword / CACertificates omitted (nil)
	rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.amount.currency","operator":"Equal","conversion":"","values":["GBP"]}]},"spec":{"library":"gpayments","configuration":"eyJtZXJjaGFudE5hbWUiOiJ0ZXN0LW1lcmNoYW50IiwibWVyY2hhbnRJRCI6Im1pZC0xMjMiLCJtZXJjaGFudFRva2VuIjoidG9rZW4tYWJjIiwiZW52aXJvbm1lbnQiOiJzYW5kYm94In0="}}`)
	errs := Validate(rawJson, "v1")
	assert.Equal(t, len(errs), 0)
}

// Test for invalid predicates
func TestInvalidPredicates(t *testing.T) {

	var tests = []struct {
		operator selector.PredicateOperator
		values   []string
		valid    bool
	}{
		{selector.PredicateOperatorEqual, []string{}, false},
		{selector.PredicateOperatorEqual, []string{"one"}, true},
		{selector.PredicateOperatorEqual, []string{"one", "two"}, false},

		{selector.PredicateOperatorNotEqual, []string{}, false},
		{selector.PredicateOperatorNotEqual, []string{"one"}, true},
		{selector.PredicateOperatorNotEqual, []string{"one", "two"}, false},

		{selector.PredicateOperatorIn, []string{}, false},
		{selector.PredicateOperatorIn, []string{"one"}, false},
		{selector.PredicateOperatorIn, []string{"one", "two"}, true},

		{selector.PredicateOperatorNotIn, []string{}, false},
		{selector.PredicateOperatorNotIn, []string{"one"}, false},
		{selector.PredicateOperatorNotIn, []string{"one", "two"}, true},

		{selector.PredicateOperatorInLike, []string{}, false},
		{selector.PredicateOperatorInLike, []string{"one"}, false},
		{selector.PredicateOperatorInLike, []string{"one", "two"}, true},

		{selector.PredicateOperatorNotInLike, []string{}, false},
		{selector.PredicateOperatorNotInLike, []string{"one"}, false},
		{selector.PredicateOperatorNotInLike, []string{"one", "two"}, true},
	}

	configuration.Initialise()

	for _, v := range tests {

		values, _ := json.Marshal(v.values)
		rawJson := []byte(`{"kind":"Connector","metadata":{"projectId":"change-me","name":"change-me","displayName":"","description":"","annotations":null,"labels":null,"disabled":false},"specVersion":"v1","selector":{"priority":50,"expressions":[{"key":"charge.label.unsubscribed","operator":"` + string(v.operator) + `","values":` + string(values) + `}]},"spec":{"library":"paysafe","configuration":"eyJtZXJjaGFudFVybCI6ImNoYW5nZS1tZSIsImFjcXVpcmVyIjoiY2hhbmdlLW1lIiwiYWNjb3VudElEIjoiY2hhbmdlLW1lIiwiYXBpVXNlcm5hbWUiOiJjaGFuZ2UtbWUiLCJhcGlQYXNzd29yZCI6ImNoYW5nZS1tZSIsImVudmlyb25tZW50IjoiTU9DSyIsImNvdW50cnkiOiIiLCJjdXJyZW5jeSI6IlVTRCIsInVzZVZhdWx0IjpmYWxzZSwic2luZ2xlVXNlVG9rZW5QYXNzd29yZCI6IiIsInNpbmdsZVVzZVRva2VuVXNlcm5hbWUiOiIifQ=="}}`)

		errs := Validate(rawJson, "v1")
		if v.valid {
			assert.Equal(t, 0, len(errs))
		} else {
			fmt.Println(errs)
			assert.Equal(t, 1, len(errs))
		}
	}
}

func PrettyPrint(v interface{}) (err error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		fmt.Println(string(b))
	}
	return
}

func TestFraudPolicyCheckTimes(t *testing.T) {
	configuration.Initialise()
	policy := func(spec string) []byte {
		return []byte(`{"kind":"PolicyFraud","metadata":{"projectId":"change-me","name":"change-me"},"specVersion":"v1","selector":{},"spec":{"connectorIDs":["fraud-kount"],"checkType":"all",` + spec + `}}`)
	}
	tests := []struct {
		name  string
		spec  string
		valid bool
	}{
		{"check time", `"checkTime":"preauth-every"`, true},
		{"check time on demand", `"checkTime":"ondemand"`, true},
		{"set out in full", `"transactionType":"auth","position":"pre","attempts":"first","cit":"scan","mit":"inform"`, true},
		{"after a capture", `"transactionType":"capture","position":"post","mit":"inform"`, true},
		{"scan after a capture", `"transactionType":"capture","position":"post-success","cit":"scan"`, true},
		{"on demand", `"transactionType":"on-demand","cit":"scan","mit":"scan"`, true},
		{"neither", `"declineOn":[]`, false},
		{"check time with a transaction type", `"checkTime":"preauth-every","position":"pre","transactionType":"auth","cit":"scan"`, false},
		{"new check time value", `"checkTime":"postauth"`, false},
		{"no transaction type", `"position":"pre","cit":"scan"`, false},
		{"no position", `"transactionType":"auth","cit":"scan"`, false},
		{"on demand with attempts", `"transactionType":"on-demand","attempts":"first","cit":"scan"`, false},
		{"on demand declining", `"transactionType":"on-demand","cit":"scan","declineOn":["deny"]`, false},
		{"on demand with empty declineOn", `"transactionType":"on-demand","cit":"scan","declineOn":[]`, true},
		{"on demand with a position", `"transactionType":"on-demand","position":"pre","cit":"scan"`, false},
		{"on demand unhyphenated", `"transactionType":"ondemand","cit":"scan"`, false},
		{"nothing for either initiator", `"transactionType":"auth","position":"pre","cit":"none"`, false},
		{"trigger fields without a position", `"checkTime":"preauth-every","cit":"inform"`, false},
		{"unknown mode", `"transactionType":"auth","position":"pre","cit":"decide"`, false},
		{"unknown transaction type", `"transactionType":"sale","position":"pre","cit":"scan"`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := Validate(policy(tt.spec), "v1")
			if (len(errs) == 0) != tt.valid {
				t.Errorf("valid = %v, want %v: %v", len(errs) == 0, tt.valid, errs)
			}
		})
	}
}
