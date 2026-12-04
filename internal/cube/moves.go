package cube

import (
	"fmt"
	"strings"
)

type Move uint8

const (
	MoveU Move = iota
	MoveU2
	MoveUPrime
	MoveR
	MoveR2
	MoveRPrime
	MoveF
	MoveF2
	MoveFPrime
	MoveD
	MoveD2
	MoveDPrime
	MoveL
	MoveL2
	MoveLPrime
	MoveB
	MoveB2
	MoveBPrime

	moveCount = int(MoveBPrime) + 1
)

var moveNames = [moveCount]string{
	"U", "U2", "U'",
	"R", "R2", "R'",
	"F", "F2", "F'",
	"D", "D2", "D'",
	"L", "L2", "L'",
	"B", "B2", "B'",
}

var moveByName = func() map[string]Move {
	m := make(map[string]Move, moveCount)
	for i, name := range moveNames {
		m[name] = Move(i)
	}
	return m
}()

func (m Move) Valid() bool { return int(m) < moveCount }

func (m Move) String() string {
	if !m.Valid() {
		return fmt.Sprintf("Move(%d)", uint8(m))
	}
	return moveNames[m]
}

func (m Move) Inverse() Move {
	switch m % 3 {
	case 0: // clockwise -> prime
		return m + 2
	case 2: // prime -> clockwise
		return m - 2
	default: // double is its own inverse
		return m
	}
}

func (m Move) quarterTurns() int {
	switch m % 3 {
	case 0:
		return 1
	case 1:
		return 2
	default:
		return 3
	}
}

type Algorithm []Move

func (a Algorithm) String() string {
	parts := make([]string, len(a))
	for i, m := range a {
		parts[i] = m.String()
	}
	return strings.Join(parts, " ")
}

func (a Algorithm) Inverse() Algorithm {
	inv := make(Algorithm, len(a))
	for i, m := range a {
		inv[len(a)-1-i] = m.Inverse()
	}
	return inv
}

func ParseAlgorithm(s string) (Algorithm, error) {
	fields := strings.Fields(s)
	alg := make(Algorithm, 0, len(fields))
	for i, tok := range fields {
		name := tok
		if strings.HasSuffix(name, "2'") {
			name = strings.TrimSuffix(name, "'")
		}
		mv, ok := moveByName[name]
		if !ok {
			return nil, fmt.Errorf("invalid move %q at position %d", tok, i)
		}
		alg = append(alg, mv)
	}
	return alg, nil
}

// MustParseAlgorithm To use mostly in testing or for constants where we want to exit rather than to return an error
func MustParseAlgorithm(s string) Algorithm {
	a, err := ParseAlgorithm(s)
	if err != nil {
		panic(err)
	}
	return a
}

type cycle [4]int

func faceCycles(base int) [2]cycle {
	return [2]cycle{
		{base + 0, base + 2, base + 8, base + 6}, // corners
		{base + 1, base + 5, base + 7, base + 3}, // edges
	}
}

var quarterTurnCycles = func() [6][]cycle {
	side := [6][3]cycle{
		// U
		{{18, 36, 45, 9}, {19, 37, 46, 10}, {20, 38, 47, 11}},
		// R
		{{20, 2, 51, 29}, {23, 5, 48, 32}, {26, 8, 45, 35}},
		// F
		{{6, 9, 29, 44}, {7, 12, 28, 41}, {8, 15, 27, 38}},
		// D
		{{24, 15, 51, 42}, {25, 16, 52, 43}, {26, 17, 53, 44}},
		// L
		{{0, 18, 27, 53}, {3, 21, 30, 50}, {6, 24, 33, 47}},
		// B
		{{2, 36, 33, 17}, {1, 39, 34, 14}, {0, 42, 35, 11}},
	}
	var out [6][]cycle
	for f := range out {
		fc := faceCycles(f * 9)
		out[f] = append(append([]cycle{}, side[f][:]...), fc[0], fc[1])
	}
	return out
}()

var moveTable = func() [moveCount][54]int {
	var t [moveCount][54]int
	for m := range moveCount {
		face := m / 3
		turns := Move(m).quarterTurns()

		var perm [54]int
		for i := range perm {
			perm[i] = i
		}
		for ; turns > 0; turns-- {
			next := perm
			for _, c := range quarterTurnCycles[face] {
				next[c[1]] = perm[c[0]]
				next[c[2]] = perm[c[1]]
				next[c[3]] = perm[c[2]]
				next[c[0]] = perm[c[3]]
			}
			perm = next
		}
		t[m] = perm
	}
	return t
}()

func (c *Cube) facelets() [54]FaceletRep {
	var f [54]FaceletRep
	for i, face := range [6]*Face{&c.FaceU, &c.FaceR, &c.FaceF, &c.FaceD, &c.FaceL, &c.FaceB} {
		copy(f[i*9:], face[:])
	}
	return f
}

func (c *Cube) setFacelets(f [54]FaceletRep) {
	c.FaceU = Face(f[0:9])
	c.FaceR = Face(f[9:18])
	c.FaceF = Face(f[18:27])
	c.FaceD = Face(f[27:36])
	c.FaceL = Face(f[36:45])
	c.FaceB = Face(f[45:54])

	buf := make([]byte, 54)
	for i, v := range f {
		buf[i] = byte(v)
	}
	c.StateString = string(buf)
}

func (c *Cube) DoMove(m Move) error {
	if !m.Valid() {
		return fmt.Errorf("invalid move %d", uint8(m))
	}
	if c.FaceU[4] == 0 {
		return fmt.Errorf("cube state is not set")
	}

	old := c.facelets()
	var next [54]FaceletRep
	for i, src := range moveTable[m] {
		next[i] = old[src]
	}
	c.setFacelets(next)
	return nil
}

func ExecuteAlgorithm[A string | Algorithm](c *Cube, a A) error {
	var alg Algorithm
	switch v := any(a).(type) {
	case string:
		parsed, err := ParseAlgorithm(v)
		if err != nil {
			return err
		}
		alg = parsed
	case Algorithm:
		alg = v
	}

	for i, m := range alg {
		if err := c.DoMove(m); err != nil {
			return fmt.Errorf("move %d (%v): %w", i, m, err)
		}
	}
	return nil
}
