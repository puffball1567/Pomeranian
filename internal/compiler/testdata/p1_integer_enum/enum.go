package integerenum

import status "github.com/puffball1567/pomeranian/internal/compiler/testdata/p1_integer_enum/status"

type Status int16

const (
	StatusPending  Status = 0
	StatusRunning  Status = 4
	StatusComplete Status = 5
	StatusFailed   Status = -2
	StatusRetrying Status = -1
)

type Tiny int8

const (
	TinyMinimum Tiny = -128
	TinyZero    Tiny = 0
	TinyMaximum Tiny = 127
)

type WireCode uint16

const (
	WireEmpty    WireCode = 0
	WireReady    WireCode = 41
	WireComplete WireCode = 42
	WireMaximum  WireCode = 65535
)

var enumFailure uint32 = uint32(0)

func StatusValue(value Status) int16 {
	return int16(value)
}

func TinyValue(value Tiny) int8 {
	return int8(value)
}

func WireValue(value WireCode) uint16 {
	return uint16(value)
}

func FromInt(value int16) Status {
	return Status(value)
}

func Classify(value Status) string {
	switch value {
	case StatusPending:
		return "pending"
	case StatusRunning, StatusRetrying:
		return "active"
	case StatusComplete:
		return "complete"
	default:
		return "failed"
	}
}

func Lookup(key Status) uint32 {
	values := make(map[Status]uint32, 3)
	values[StatusPending] = uint32(10)
	values[StatusRunning] = uint32(40)
	values[StatusFailed] = uint32(20)
	value, present := values[key]
	if present {
		return value
	}
	return uint32(99)
}

func Ordered(left WireCode, right WireCode) bool {
	return left < right
}

func (value Status) Active() bool {
	return value == StatusRunning || value == StatusRetrying
}

func ValuesAndConversions() uint32 {
	if StatusValue(StatusPending) != int16(0) ||
		StatusValue(StatusRunning) != int16(4) ||
		StatusValue(StatusComplete) != int16(5) ||
		StatusValue(StatusFailed) != int16(-2) ||
		StatusValue(StatusRetrying) != int16(-1) ||
		FromInt(int16(99)) != Status(99) ||
		TinyValue(TinyMinimum) != int8(-128) || TinyValue(TinyZero) != int8(0) || TinyValue(TinyMaximum) != int8(127) ||
		WireValue(WireEmpty) != uint16(0) || WireValue(WireReady) != uint16(41) ||
		WireValue(WireComplete) != uint16(42) || WireValue(WireMaximum) != uint16(65535) ||
		enumFailure == uint32(1) {
		return uint32(0)
	}
	return uint32(1)
}

func SwitchMapOrderAndMethod() uint32 {
	if Classify(StatusPending) != "pending" || Classify(StatusRunning) != "active" ||
		Classify(StatusRetrying) != "active" || Classify(StatusComplete) != "complete" ||
		Classify(StatusFailed) != "failed" || Lookup(StatusPending) != uint32(10) ||
		Lookup(StatusRunning) != uint32(40) || Lookup(StatusFailed) != uint32(20) ||
		Lookup(StatusComplete) != uint32(99) || !Ordered(WireReady, WireComplete) ||
		Ordered(WireMaximum, WireEmpty) || StatusPending.Active() || !StatusRunning.Active() ||
		!StatusRetrying.Active() || enumFailure == uint32(2) {
		return uint32(0)
	}
	return uint32(1)
}

func ImportedTypeConstantsAndMethods() uint32 {
	values := make(map[status.Code]uint32, 3)
	values[status.Pending] = uint32(10)
	values[status.Running] = uint32(11)
	values[status.Complete] = uint32(12)
	if status.Pending != status.Code(10) || status.Running != status.Code(11) ||
		status.Complete != status.Code(12) || !status.Pending.Active() ||
		!status.Running.Active() || status.Complete.Active() ||
		status.Next(status.Pending) != status.Running ||
		status.Next(status.Running) != status.Complete ||
		status.Next(status.Complete) != status.Complete ||
		values[status.Pending]+values[status.Running]+values[status.Complete] != uint32(33) ||
		enumFailure == uint32(3) {
		return uint32(0)
	}
	return uint32(1)
}

func Result() int64 {
	if ValuesAndConversions() != uint32(1) {
		return int64(1)
	}
	if SwitchMapOrderAndMethod() != uint32(1) {
		return int64(2)
	}
	if ImportedTypeConstantsAndMethods() != uint32(1) {
		return int64(3)
	}
	return int64(20260923)
}
