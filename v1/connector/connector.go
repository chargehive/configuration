package connector

import (
	"encoding/json"
	"errors"

	"github.com/chargehive/configuration/object"
)

// KindConnector is the identifier for a Connector config
const KindConnector object.Kind = "Connector"

// ProcessingState indicates how a connection should be used while processing
type ProcessingState string

const (
	// ProcessingStateLive process all transactions
	ProcessingStateLive ProcessingState = "live"
	// ProcessingStateCoolDown allow existing auths to be captured and refunds
	ProcessingStateCoolDown ProcessingState = "cool-down"
	// ProcessingStateRefundOnly  Only process refund transactions
	ProcessingStateRefundOnly ProcessingState = "refund-only"
)

// Connector is a configuration file for a single payment processing entity
type Connector struct {
	ProcessingState ProcessingState `json:"processingState,omitempty" yaml:"processingState,omitempty"`
	Library         string          `json:"library" yaml:"library" validate:"omitempty,oneof=epx recaptcha flexpay adyen bluesnap gpayments nuvei inoviopay threedsecureio sandbox sandbanx applepay authorizenet braintree qualpay stripe paysafe worldpay paypal-websitepaymentspro paypal-expresscheckout vindicia maxmind cybersource paysafe-accountupdater bottomline checkout kount clearhaus trust-payments cwams yapstone tokenex-accountupdater tokenex-api-accountupdater tokenex-networktokenization sticky-io googlepay paypal shift4"`
	ConfigurationID string          `json:"configurationID,omitempty" yaml:"configurationID,omitempty" validate:"required_without=Configuration"`
	Configuration   []byte          `json:"configuration,omitempty" yaml:"configuration,omitempty" validate:"required_without=ConfigurationID"`
	ConfigID        string          `json:"configId,omitempty" yaml:"configId,omitempty"`
	ConfigAuth      string          `json:"configAuth,omitempty" yaml:"configAuth,omitempty"`

	// Deprecated: EnablePCIB is ignored. PCIB is always enabled - the gate this flag
	// controlled diverted connectors into the retired processing vault, and every
	// reader was removed in chargehive-assemble#1715.
	//
	// It could not be honoured even in principle: the field is a bool tagged
	// omitempty, so "unset" and "explicitly false" serialise identically and there is
	// no opt-out to preserve.
	//
	// The declaration is retained only so configs that still carry enablePCIB keep
	// validating - utils.Validate decodes with DisallowUnknownFields, so deleting it
	// would fail `chive validate` and `chive apply` on those files. Do not read this
	// field; delete it once stored configs no longer set it.
	EnablePCIB bool `json:"enablePCIB,omitempty" yaml:"enablePCIB,omitempty"`

	SCAConnectorID string `json:"scaConnectorID,omitempty" yaml:"scaConnectorID,omitempty"`
	// MIDAliases are the other merchant ids this connector's account has been known by:
	// earlier, incorrect values of its MID, so tokens and transactions recorded against
	// them still belong to it.
	MIDAliases []string `json:"midAliases,omitempty" yaml:"midAliases,omitempty"`
}

// GetKind returns the Connector kind
func (c Connector) GetKind() object.Kind { return KindConnector }

// GetVersion returns the Connector version
func (c Connector) GetVersion() string { return "v1" }

// NewDefinition returns a new connector definition
func NewDefinition(d *object.Definition) (*Definition, error) {
	if _, ok := d.Spec.(*Connector); ok {
		return &Definition{def: d}, nil
	}
	return nil, errors.New("invalid connector object")
}

// Definition is the connector definition structure
type Definition struct{ def *object.Definition }

// Definition returns the Definition for a connector
func (d *Definition) Definition() *object.Definition { return d.def }

// MarshalJSON returns the JSON value for a connector
func (d *Definition) MarshalJSON() ([]byte, error) { return json.Marshal(d.def) }

// Spec returns the connector specification from within a definition
func (d *Definition) Spec() *Connector { return d.def.Spec.(*Connector) }
