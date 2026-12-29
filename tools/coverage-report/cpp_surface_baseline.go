package main

type cppSurfaceBaseline struct {
	Version     int                 `json:"catalogVersion"`
	Total       int                 `json:"total"`
	Fingerprint string              `json:"goalFingerprint"`
	Summary     []cppSurfaceSummary `json:"summary"`
}

// Version 2 replaces only the enum spelling placeholder. Keep the preceding
// counts explicit so implementation progress cannot appear as a denominator reset.
func cppSurfaceVersion1Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 1, Total: 55, Fingerprint: "ef3ee44ea0f9d8e758e66765743517a916e638fe3169987ce1426d765ec81332", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 21, Unsupported: 10},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 3 adds the operator-definition spelling and its first usable scope;
// row IDs, acceptance goals and layer denominators are retained.
func cppSurfaceVersion2Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 2, Total: 55, Fingerprint: "c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 22, Unsupported: 9},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 4 specifies namespace declarations and their first usable scope.
// Preserve the preceding IDs, goals and layer denominators.
func cppSurfaceVersion3Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 3, Total: 55, Fingerprint: "3e90a8294cf995ddc242cd24192a027e5eaabbfccfefa7f45e25875a4ef0c9c4", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 23, Unsupported: 8},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 5 records the first independently usable atomic operations.
func cppSurfaceVersion4Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 4, Total: 55, Fingerprint: "9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 24, Unsupported: 7},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 6 records fixed-address MMIO while retaining the existing goal.
func cppSurfaceVersion5Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 5, Total: 55, Fingerprint: "4c6517ab971f5de665d53d00b15e98617cbf7b92c6c2bb94f83765bc94387aad", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 25, Unsupported: 6},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 7 records the first checked source union while retaining its goal.
func cppSurfaceVersion6Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 6, Total: 55, Fingerprint: "f2e2dc4fa5a9b3fa4ad82ade80b638de70941df4945049b01bf329dca183f64c", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 26, Unsupported: 5},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 8 corrects the union classification and records the tagged API.
func cppSurfaceVersion7Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 7, Total: 55, Fingerprint: "6f2d13f50da418ff2de274587b058e1934f046e300a6e60bd06e37a77ed54ba6", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 27, Unsupported: 4},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 9 documents the postfix fixed-array spelling on the same inventory.
func cppSurfaceVersion8Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 8, Total: 56, Fingerprint: "fc016e310590e9ee8ff12fdf2ef3d2ac584eb6956b5267ceffe8a27862aca0c1", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 27, Unsupported: 4},
		{Layer: "high-level", Partial: 19},
	}}
}

// Version 10 updates the checker name and opt-in spelling.
func cppSurfaceVersion9Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 9, Total: 56, Fingerprint: "16474316116d9740662b7be407365e690b69c1e617bf6a478efe90c242f125bf", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 27, Unsupported: 4},
		{Layer: "high-level", Partial: 19},
	}}
}

// Version 11 adds local reference and scalar pointer spellings to existing rows.
func cppSurfaceVersion10Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 10, Total: 56, Fingerprint: "cd59731abb43848332297f598b0f0790a5bdd2d56cf5fac907fbd2d9cd9a62a6", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 27, Unsupported: 4},
		{Layer: "high-level", Partial: 19},
	}}
}

func cppSurfaceVersion11Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 11, Total: 56, Fingerprint: "42af2b2a463b8d8c1ebb603501db6ffc62c19745fbe44d32c91b0fd2f77edd4e", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 29, Unsupported: 2},
		{Layer: "high-level", Partial: 19},
	}}
}

func cppSurfaceVersion12Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 12, Total: 56, Fingerprint: "1e2292d44d8cf69026899c87f74f75a15c8a75d8d96483e68cad60aa57b40ce8", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 30, Unsupported: 1},
		{Layer: "high-level", Partial: 19},
	}}
}

func cppSurfaceVersion13Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 13, Total: 56, Fingerprint: "be9eb7d8dda5f7805a26a5eb804240a3a1e10ab6184db35aad0863484ba308d4", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 31},
		{Layer: "high-level", Partial: 19},
	}}
}
