package kir

// Exit masks distinguish jumps consumed by a switch/loop from exits escaping
// it. A switch break must not discharge a function's required result return.
type exitMask uint8

const (
	exitNext exitMask = 1 << iota
	exitReturn
	exitBreak
	exitContinue
	exitThrow
)

func blockExits(body []Statement) exitMask {
	exits := exitNext
	for _, s := range body {
		if exits&exitNext == 0 {
			break
		}
		exits = exits&^exitNext | statementExits(s)
	}
	return exits
}

func statementExits(s Statement) exitMask {
	switch s.Op {
	case "throw":
		return exitThrow
	case "try":
		return blockExits(s.Body)&^exitThrow | blockExits(s.Else)
	case "return", "trap":
		return exitReturn
	case "break":
		return exitBreak
	case "continue":
		return exitContinue
	case "block":
		return blockExits(s.Body)
	case "if":
		return blockExits(s.Then) | blockExits(s.Else)
	case "switch":
		return switchExits(s)
	case "while", "for":
		// Conservatively allow zero iterations. Loop-local jumps are consumed.
		return exitNext | (blockExits(s.Body) & (exitReturn | exitThrow))
	default:
		return exitNext
	}
}

func switchExits(s Statement) exitMask {
	var exits, nextCase exitMask
	hasDefault := false
	for i := len(s.Cases) - 1; i >= 0; i-- {
		c := s.Cases[i]
		hasDefault = hasDefault || c.Default
		current := blockExits(c.Body)
		if c.Fallthrough && current&exitNext != 0 {
			current = current&^exitNext | nextCase
		}
		nextCase = current
		exits |= current
	}
	if !hasDefault || exits&exitBreak != 0 {
		exits |= exitNext
	}
	return exits &^ exitBreak
}

// StatementFallsThrough reports the same conservative continuation used by
// validation. Frontends use it to stage for posts without duplicating the
// backend's switch/loop exit-target analysis. It does not validate a statement.
func StatementFallsThrough(s Statement) bool {
	return statementExits(s)&exitNext != 0
}

// All structural traversals include case scopes as well as if/loop bodies.
func statementBodies(s Statement) [][]Statement {
	bodies := [][]Statement{s.Body, s.Then, s.Else, s.Post}
	for _, c := range s.Cases {
		bodies = append(bodies, c.Body)
	}
	return bodies
}
