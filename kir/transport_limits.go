package kir

// FrontendKIRDefaultMiB and FrontendKIRMaxMiB bound the serialized handoff
// from the source frontend. They do not bound the compiler's working memory.
const (
	FrontendKIRDefaultMiB = 64
	FrontendKIRMaxMiB     = 256
)

// ValidFrontendKIRLimit accepts zero as the default.
func ValidFrontendKIRLimit(mib int) bool { return mib >= 0 && mib <= FrontendKIRMaxMiB }
