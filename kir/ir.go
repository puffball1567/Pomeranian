// Package kir defines the backend-neutral Kinmokusei intermediate
// representation and the first Go/C++ code generators that consume it.
package kir

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"io"
)

const Version uint32 = 2

type Backend string

const (
	BackendGo  Backend = "go"
	BackendCPP Backend = "cpp"
)

type Type string

const (
	// TypeVoid is absence of a function result, never a storable value.
	TypeVoid      Type = "void"
	TypeBool      Type = "bool"
	TypeString    Type = "string"
	TypeF32       Type = "f32"
	TypeF64       Type = "f64"
	TypeC64       Type = "c64"
	TypeC128      Type = "c128"
	TypeI8        Type = "i8"
	TypeI16       Type = "i16"
	TypeI32       Type = "i32"
	TypeI64       Type = "i64"
	TypeU8        Type = "u8"
	TypeU16       Type = "u16"
	TypeU32       Type = "u32"
	TypeU64       Type = "u64"
	TypeConstBool Type = "const-bool"
	TypeConstInt  Type = "const-int"
)

type Module struct {
	// BoxSlots bounds the separate optional-owner pool, not total heap use.
	BoxSlots *uint32 `json:"boxSlots,omitempty"`
	// PointerBits is an explicit C++ target contract; zero leaves it unspecified.
	PointerBits uint16      `json:"pointerBits,omitempty"`
	DataModel   string      `json:"dataModel,omitempty"`
	Version     uint32      `json:"version"`
	Name        string      `json:"name"`
	Entry       string      `json:"entry"`
	Library     bool        `json:"library,omitempty"`
	Exports     []Export    `json:"exports,omitempty"`
	Functions   []Function  `json:"functions"`
	Intrinsics  []Intrinsic `json:"intrinsics,omitempty"`
	// KoichiroChecks carries project-wide requirements across KIR transport.
	KoichiroChecks []string `json:"koichiroChecks,omitempty"`
	// Memory is backend metadata, selected by the build/front end, not user
	// memory management. The empty contract permits no concrete allocation.
	Memory MemoryPolicy `json:"memory,omitempty"`
	// NativeAdapters maps a logical header name to generated C++ declarations.
	// The build driver supplies them; emission writes the text inline.
	NativeAdapters map[string]string `json:"nativeAdapters,omitempty"`
}

// Export binds a source public name to a checked function identity. Library
// visibility is separate from ExportC and does not imply a C ABI contract.
type Export struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type MemoryPolicy string

const MemoryHosted MemoryPolicy = "hosted"

type Function struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	// Optional locations are carried by frontend debug builds. Statements
	// share their containing function's source file.
	SourceFile   string `json:"sourceFile,omitempty"`
	SourceName   string `json:"sourceName,omitempty"`
	SourceLine   uint32 `json:"sourceLine,omitempty"`
	SourceColumn uint32 `json:"sourceColumn,omitempty"`
	// Target restricts a function to an explicitly selected backend. Empty is
	// portable; emitters reject functions targeted at another backend.
	Target         Target          `json:"target,omitempty"`
	Feature        TargetFeature   `json:"feature,omitempty"`
	TypeParameters []TypeParameter `json:"typeParameters,omitempty"`
	Parameters     []Value         `json:"parameters,omitempty"`
	Result         Type            `json:"result"`
	Body           []Statement     `json:"body"`
	ExportC        bool            `json:"exportC,omitempty"`
	ExportSymbol   string          `json:"exportSymbol,omitempty"`
	ForeignCPP     *ForeignCPP     `json:"foreignCPP,omitempty"`
	// Throws is the checked escaping source-error effect. Foreign exception
	// contracts remain separate and are not inferred from this flag.
	Throws bool `json:"throws,omitempty"`
	// RequireKoichiro is an unresolved obligation after JSON transport. Only a
	// fresh verifier run can attach the process-local, binding-specific proof.
	RequireKoichiro bool `json:"requireKoichiro,omitempty"`
	// CPPCountedBy supplies the names of the native pointer/count parameters.
	CPPCountedBy     *CPPCountedBy        `json:"cppCountedBy,omitempty"`
	CPPUnique        string               `json:"cppUnique,omitempty"`
	CPPReturnsInto   string               `json:"cppReturnsInto,omitempty"`
	CPPNonnull       string               `json:"cppNonnull,omitempty"`
	CPPNullable      bool                 `json:"cppNullable,omitempty"`
	CPPList          *CPPListContract     `json:"cppList,omitempty"`
	CPPLocks         *CPPLockContract     `json:"cppLocks,omitempty"`
	CPPJump          *CPPJumpContract     `json:"cppJump,omitempty"`
	CPPRealloc       *CPPReallocContract  `json:"cppRealloc,omitempty"`
	CPPDistinct      *CPPDistinctContract `json:"cppDistinct,omitempty"`
	CPPRefcounted    *CPPRefcountContract `json:"cppRefcounted,omitempty"`
	CPPUnsafeRelease string               `json:"cppUnsafeRelease,omitempty"`
	// SourceKoichiro requests verification of the generated C++ translation unit.
	SourceKoichiro bool `json:"sourceKoichiro,omitempty"`
	// KoichiroChecks requests additional file-wide checks on generated C++.
	KoichiroChecks []string `json:"koichiroChecks,omitempty"`
	// The source function contracts survive renaming and JSON transport.
	KoichiroReview           string                          `json:"koichiroReview,omitempty"`
	KoichiroBoxRAII          bool                            `json:"koichiroBoxRAII,omitempty"`
	KoichiroMoves            []string                        `json:"koichiroMoves,omitempty"`
	KoichiroFrees            []string                        `json:"koichiroFrees,omitempty"`
	KoichiroOwnershipOverlay bool                            `json:"koichiroOwnershipOverlay,omitempty"`
	KoichiroContractPackage  *koichirochecks.ContractPackage `json:"koichiroContractPackage,omitempty"`
	KoichiroOwnsResult       bool                            `json:"koichiroOwnsResult,omitempty"`
	MustUseResult            bool                            `json:"mustUseResult,omitempty"`
	NoSourceThrow            bool                            `json:"noSourceThrow,omitempty"`
	ParameterMinimums        map[string]string               `json:"parameterMinimums,omitempty"`
	ParameterOrders          map[string]ParameterOrder       `json:"parameterOrders,omitempty"`
	ReferenceEffects         map[string]ReferenceEffect      `json:"referenceEffects,omitempty"`
	koichiroBorrow           *cppBorrowProof
}

// ParameterOrder constrains the named parameter to be below Upper, or equal
// when Strict is false. Both names refer to parameters of the same function.
type ParameterOrder struct {
	Upper  string `json:"upper"`
	Strict bool   `json:"strict,omitempty"`
}

// Target identifies a backend selected by a Kinmokusei target annotation.
type Target string

const (
	TargetCommon Target = ""
	TargetGo     Target = "go"
	TargetCPP    Target = "cpp"
	TargetNim    Target = "nim"
)

// TargetFeature identifies the target-specific language feature selected by a
// frontend annotation. The feature is metadata; the backend still validates
// that the selected function can be lowered.
type TargetFeature string

const (
	FeatureNone      TargetFeature = ""
	FeatureGenerics  TargetFeature = "generics"
	FeatureTemplates TargetFeature = "template"
)

type TypeParameter struct {
	Name       string `json:"name"`
	Constraint string `json:"constraint"`
}

type Value struct {
	// CPPAlias retains the native passing mode of a private parameter.
	CPPAlias  string        `json:"cppAlias,omitempty"`
	Name      string        `json:"name"`
	Type      Type          `json:"type"`
	Ownership OwnershipMode `json:"ownership,omitempty"`
	// NoConsume keeps an inferred owner parameter borrowed, while still allowing
	// mutation to select an exclusive borrow. The body must retain the owner.
	NoConsume bool `json:"noConsume,omitempty"`
}

// OwnershipMode records the compiler-selected parameter passing contract.
// Source programs normally omit it: InferOwnership derives the safe default
// before KIR is serialized. The modes are kept in KIR so backend lowering is
// deterministic and auditable without exposing manual memory management to
// Kinmokusei users.
type OwnershipMode string

const (
	OwnershipAuto      OwnershipMode = ""
	OwnershipValue     OwnershipMode = "value"
	OwnershipBorrow    OwnershipMode = "borrow"
	OwnershipBorrowMut OwnershipMode = "borrow-mut"
	OwnershipConsume   OwnershipMode = "consume"
)

type Statement struct {
	SourceLine   uint32 `json:"sourceLine,omitempty"`
	SourceColumn uint32 `json:"sourceColumn,omitempty"`
	// MaintainsInvariant requests a Koichiro preservation check on an assignment.
	MaintainsInvariant   bool     `json:"maintainsInvariant,omitempty"`
	KoichiroCopy         bool     `json:"koichiroCopy,omitempty"`
	KoichiroMem          bool     `json:"koichiroMem,omitempty"`
	KoichiroAllocator    bool     `json:"koichiroAllocator,omitempty"`
	KoichiroMove         bool     `json:"koichiroMove,omitempty"`
	KoichiroAdopts       bool     `json:"koichiroAdopts,omitempty"`
	KoichiroGotoFinally  bool     `json:"koichiroGotoFinally,omitempty"`
	KoichiroGotoNoreturn bool     `json:"koichiroGotoNoreturn,omitempty"`
	KoichiroVariant      bool     `json:"koichiroVariant,omitempty"`
	KoichiroEscapes      bool     `json:"koichiroEscapes,omitempty"`
	KoichiroArena        bool     `json:"koichiroArena,omitempty"`
	KoichiroArenaAlloc   bool     `json:"koichiroArenaAlloc,omitempty"`
	KoichiroGotoBackward bool     `json:"koichiroGotoBackward,omitempty"`
	KoichiroCalls        []string `json:"koichiroCalls,omitempty"`
	// ReadOnly prevents mutation/rebinding through this local binding, not
	// transfer into a new owner. It is valid only on declarations.
	ReadOnly bool `json:"readOnly,omitempty"`
	// Destructor binds a deferred call to the immediately preceding local's
	// final state. Ordinary defer arguments remain eager snapshots.
	Destructor bool `json:"destructor,omitempty"`
	// CPPAlias distinguishes local T&, T&& and a single-pointee T*.
	// Pointer bindings expose only the dereferenced lvalue to KIR expressions.
	CPPAlias      string       `json:"cppAlias,omitempty"`
	Path          []ValueStep  `json:"path,omitempty"`     // mixed value-field/index write path
	Fields        []string     `json:"fields,omitempty"`   // record write path, outermost first
	Indices       []Expression `json:"indices,omitempty"`  // multi-level array write, outermost first
	Index         *Expression  `json:"index,omitempty"`    // checked array write index
	Operator      string       `json:"operator,omitempty"` // array-update binary operator
	Op            string       `json:"op"`
	Name          string       `json:"name,omitempty"`
	Type          Type         `json:"type,omitempty"`
	Value         *Expression  `json:"value,omitempty"`
	Condition     *Expression  `json:"condition,omitempty"`
	LoopBodyStart uint8        `json:"loopBodyStart,omitempty"` // first logical body statement after lowered loop control
	Post          []Statement  `json:"post,omitempty"`          // for updates, in order, after fallthrough or continue
	Then          []Statement  `json:"then,omitempty"`
	Else          []Statement  `json:"else,omitempty"`
	Body          []Statement  `json:"body,omitempty"`  // lexical block or loop body
	Cases         []SwitchCase `json:"cases,omitempty"` // value-switch case scopes
}

// ValueStep selects exactly one field or fixed-array index. Paths retain source
// index evaluation order independently from the eventual checked address.
type ValueStep struct {
	Field string      `json:"field,omitempty"`
	Index *Expression `json:"index,omitempty"`
}

// SwitchCase tests Values in order. Fallthrough enters the next body without
// evaluating its values; Default is selected only when no ordinary case matches.
type SwitchCase struct {
	Values      []Expression `json:"values,omitempty"`
	Default     bool         `json:"default,omitempty"`
	Fallthrough bool         `json:"fallthrough,omitempty"`
	Body        []Statement  `json:"body,omitempty"`
}

type Expression struct {
	// SnapshotArguments completes independent value arguments, in order, before
	// borrowing stable nonconsuming receiver roots (or one fresh receiver).
	// Validation checks every root and the complete call shape.
	SnapshotArguments bool `json:"snapshotArguments,omitempty"`
	// GoFixedWidth preserves Go's oversized shifts and signed minimum
	// divided by -1 when lowering the retained Go frontend.
	GoFixedWidth   bool         `json:"goFixedWidth,omitempty"`
	Fields         []string     `json:"fields,omitempty"` // record-new argument names in evaluation order
	Op             string       `json:"op"`
	Type           Type         `json:"type"`
	Name           string       `json:"name,omitempty"`
	Value          string       `json:"value,omitempty"`
	Operator       string       `json:"operator,omitempty"`
	Target         string       `json:"target,omitempty"`
	Intrinsic      string       `json:"intrinsic,omitempty"`
	TypeArguments  []Type       `json:"typeArguments,omitempty"`
	Arguments      []Expression `json:"arguments,omitempty"`
	cppCallTargets []string
}

func ParameterType(name string) Type { return Type("parameter:" + name) }

// OwnedScalarType is a non-null, move-only owner of one fixed-width scalar.
// Nested owners and generic payloads are not part of this first concrete type.
func OwnedScalarType(element Type) Type { return Type("owned:" + string(element)) }

// Intrinsic records the selected lowering of one compiler-known operation.
// Recording it in KIR makes backend fallbacks externally auditable.
type Intrinsic struct {
	Name string            `json:"name"`
	Go   IntrinsicLowering `json:"go"`
	CPP  IntrinsicLowering `json:"cpp"`
}

type IntrinsicLowering struct {
	Mode   string `json:"mode"`
	Target string `json:"target,omitempty"`
}

type Summary struct {
	Version         uint32 `json:"version"`
	Digest          string `json:"digest"`
	FunctionCount   int    `json:"functionCount"`
	StatementCount  int    `json:"statementCount"`
	IntrinsicCount  int    `json:"intrinsicCount"`
	Entry           string `json:"entry"`
	TrustedCPPCount int    `json:"trustedCPPCount,omitempty"`
}

func Encode(module Module) ([]byte, Summary, error) {
	module = InferOwnership(module)
	if err := Validate(module); err != nil {
		return nil, Summary{}, err
	}
	encoded, err := json.MarshalIndent(internWireTypes(module), "", "  ")
	if err != nil {
		return nil, Summary{}, fmt.Errorf("encode KIR: %w", err)
	}
	encoded = append(encoded, '\n')
	digest := sha256.Sum256(encoded)
	statements := 0
	trustedCPP := 0
	for _, function := range module.Functions {
		statements += countStatements(function.Body)
		if function.ForeignCPP != nil {
			trustedCPP++
		}
	}
	return encoded, Summary{
		Version: Version, Digest: "sha256:" + hex.EncodeToString(digest[:]),
		FunctionCount: len(module.Functions), StatementCount: statements,
		IntrinsicCount: len(module.Intrinsics), Entry: module.Entry, TrustedCPPCount: trustedCPP,
	}, nil
}

func Decode(encoded []byte) (Module, error) {
	var module Module
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&module); err != nil {
		return Module{}, fmt.Errorf("decode KIR: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return Module{}, fmt.Errorf("decode KIR: expected a single JSON document")
	}
	if err := Validate(module); err != nil {
		return Module{}, err
	}
	return module, nil
}

func countStatements(statements []Statement) int {
	count := len(statements)
	for _, statement := range statements {
		count += countStatements(statement.Then)
		count += countStatements(statement.Else)
		count += countStatements(statement.Body)
		count += countStatements(statement.Post)
		for _, c := range statement.Cases {
			count += countStatements(c.Body)
		}
	}
	return count
}
