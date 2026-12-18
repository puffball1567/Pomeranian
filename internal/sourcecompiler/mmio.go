package sourcecompiler

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/mmiogate"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"os"
)

func loadMMIO(o Options, module kir.Module) (*mmiogate.Input, error) {
	file, err := os.Open(o.MMIOMap)
	if err != nil {
		return nil, fmt.Errorf("open MMIO map: %w", err)
	}
	defer file.Close()
	mapData, err := io.ReadAll(io.LimitReader(file, SourceLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read MMIO map: %w", err)
	}
	if len(mapData) == 0 || len(mapData) > SourceLimit {
		return nil, fmt.Errorf("MMIO map must be nonempty and at most 1 MiB")
	}
	source, accesses, err := kir.EmitMMIOC(module)
	if err != nil {
		return nil, err
	}
	return &mmiogate.Input{Source: source, Map: mapData, Assumption: o.MMIOAssumption, Accesses: accesses}, nil
}
