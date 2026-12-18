package cppbindings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"io"
)

// DiscoveryPlan selects declarations, not inferred ownership or safety facts.
type DiscoveryPlan struct {
	Version   int                  `json:"version"`
	Library   string               `json:"library"`
	Header    string               `json:"header"`
	Functions []DiscoverySelection `json:"functions"`
}
type DiscoverySelection struct {
	ResultPassing  string              `json:"resultPassing,omitempty"`
	ResultLifetime string              `json:"resultLifetime,omitempty"`
	Kind           string              `json:"kind,omitempty"`
	Name           string              `json:"name"`
	Symbol         string              `json:"symbol"`
	Effects        string              `json:"effects,omitempty"`
	TrustReason    string              `json:"trustReason"`
	NoEscape       bool                `json:"noEscape,omitempty"`
	Signature      *DiscoverySignature `json:"signature,omitempty"`
	scalarOnly     bool
}
type DiscoverySignature struct {
	Parameters        []kir.Type `json:"parameters"`
	Result            kir.Type   `json:"result"`
	ParameterPassing  []string   `json:"parameterPassing,omitempty"`
	Receiver          string     `json:"receiver,omitempty"`
	ReceiverQualifier string     `json:"receiverQualifier,omitempty"`
}

func DecodeDiscoveryPlan(input io.Reader) (DiscoveryPlan, error) {
	b, err := io.ReadAll(io.LimitReader(input, MaxBytes+1))
	if err != nil {
		return DiscoveryPlan{}, err
	}
	if len(b) > MaxBytes {
		return DiscoveryPlan{}, fmt.Errorf("discovery plan exceeds 1 MiB")
	}
	if err = uniqueJSONKeys(b); err != nil {
		return DiscoveryPlan{}, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var p DiscoveryPlan
	if err = d.Decode(&p); err != nil {
		return p, err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return p, fmt.Errorf("discovery plan requires one JSON document")
	}
	return p, validateDiscoveryPlan(p)
}

func validateDiscoveryPlan(p DiscoveryPlan) error {
	if p.Version != 1 || !libraryName(p.Library) || len(p.Functions) == 0 || len(p.Functions) > MaxFunctions {
		return fmt.Errorf("discovery requires version 1, a library and 1..256 selections")
	}
	var defs []definition
	for _, s := range p.Functions {
		if err := validateDiscoveryReferenceResult(s); err != nil {
			return err
		}
		if s.Kind != "" && s.Kind != "enum-member" {
			return fmt.Errorf("unsupported discovery selection kind: %s", s.Name)
		}
		if s.Kind == "enum-member" && (s.NoEscape || s.Signature != nil || s.Effects != "" && s.Effects != "pure") {
			return fmt.Errorf("enum-member selection requires no signature/borrow and pure effects: %s", s.Name)
		}
		if s.Signature != nil && s.Signature.Receiver != "" && s.Signature.Receiver != "const" && s.Signature.Receiver != "mutable" {
			return fmt.Errorf("invalid discovery receiver: %s", s.Name)
		}
		if s.Signature != nil && s.Signature.ReceiverQualifier != "" && s.Signature.ReceiverQualifier != "&" && s.Signature.ReceiverQualifier != "&&" {
			return fmt.Errorf("invalid discovery receiver qualifier: %s", s.Name)
		}
		if s.Signature != nil && (s.Signature.Result == "" || len(s.Signature.Parameters) > 64 || len(s.Signature.ParameterPassing) != 0 && len(s.Signature.ParameterPassing) != len(s.Signature.Parameters)) {
			return fmt.Errorf("invalid discovery signature: %s", s.Name)
		}
		contract := discoveryContract(p, s)
		contract.Symbol = discoveryPlanValidationSymbol(s.Symbol)
		defs = append(defs, definition{Name: s.Name, Result: kir.TypeI64, Contract: contract})
	}
	b, err := json.Marshal(document{Version: 1, Libraries: []library{{Name: p.Library, Functions: defs}}})
	if err != nil {
		return err
	}
	_, err = Decode(bytes.NewReader(b))
	return err
}

func discoveryContract(p DiscoveryPlan, s DiscoverySelection) *kir.ForeignCPP {
	effects := s.Effects
	if effects == "" {
		effects = "stateful"
	}
	return &kir.ForeignCPP{Header: p.Header, Symbol: s.Symbol, Effects: effects, NoThrow: true, Safety: "trusted", TrustReason: s.TrustReason}
}
