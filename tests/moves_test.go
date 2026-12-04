package tests

import (
	"algb/internal/cube"
	"testing"
)

const solved = "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"

func solvedCube(t *testing.T) *cube.Cube {
	t.Helper()
	c := cube.New()
	if err := c.SetState(solved); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSingleMoves(t *testing.T) {
	// Known facelet strings for each clockwise quarter turn of a solved cube.
	want := map[string]string{
		"U": "UUUUUUUUU" + "BBBRRRRRR" + "RRRFFFFFF" + "DDDDDDDDD" + "FFFLLLLLL" + "LLLBBBBBB",
		"R": "UUFUUFUUF" + "RRRRRRRRR" + "FFDFFDFFD" + "DDBDDBDDB" + "LLLLLLLLL" + "UBBUBBUBB",
		"F": "UUUUUULLL" + "URRURRURR" + "FFFFFFFFF" + "RRRDDDDDD" + "LLDLLDLLD" + "BBBBBBBBB",
		"D": "UUUUUUUUU" + "RRRRRRFFF" + "FFFFFFLLL" + "DDDDDDDDD" + "LLLLLLBBB" + "BBBBBBRRR",
		"L": "BUUBUUBUU" + "RRRRRRRRR" + "UFFUFFUFF" + "FDDFDDFDD" + "LLLLLLLLL" + "BBDBBDBBD",
		"B": "RRRUUUUUU" + "RRDRRDRRD" + "FFFFFFFFF" + "DDDDDDLLL" + "ULLULLULL" + "BBBBBBBBB",
	}
	for name, exp := range want {
		c := solvedCube(t)
		if err := cube.ExecuteAlgorithm(c, name); err != nil {
			t.Fatal(err)
		}
		if c.StateString != exp {
			t.Errorf("%s:\n got  %s\n want %s", name, c.StateString, exp)
		}
	}
}

func TestFacesStayInSync(t *testing.T) {
	c := solvedCube(t)
	if err := cube.ExecuteAlgorithm(c, "R U R' U' F2 D L' B"); err != nil {
		t.Fatal(err)
	}
	var check cube.Cube
	if err := check.SetState(c.StateString); err != nil {
		t.Fatal(err)
	}
	if check != *c {
		t.Errorf("faces out of sync with StateString")
	}
}

func TestIdentities(t *testing.T) {
	identities := []string{
		"U U U U", "R R R R", "F F F F", "D D D D", "L L L L", "B B B B",
		"R2 R2", "F2 F2", "R R'", "U' U", "L2 L2",
		"R U R' U' R U R' U' R U R' U' R U R' U' R U R' U' R U R' U'", // (R U R' U')^6
	}
	for _, s := range identities {
		c := solvedCube(t)
		if err := cube.ExecuteAlgorithm(c, s); err != nil {
			t.Fatal(err)
		}
		if c.StateString != solved {
			t.Errorf("%q did not return to solved: %s", s, c.StateString)
		}
	}
}

func TestInverse(t *testing.T) {
	alg := cube.MustParseAlgorithm("R U2 F' D L B2 U' R")
	c := solvedCube(t)
	if err := cube.ExecuteAlgorithm(c, alg); err != nil {
		t.Fatal(err)
	}
	if c.StateString == solved {
		t.Fatal("algorithm should have scrambled the cube")
	}
	if err := cube.ExecuteAlgorithm(c, alg.Inverse()); err != nil {
		t.Fatal(err)
	}
	if c.StateString != solved {
		t.Errorf("alg followed by its inverse should be solved, got %s", c.StateString)
	}
}

func TestOppositeFacesCommute(t *testing.T) {
	a, b := solvedCube(t), solvedCube(t)
	_ = cube.ExecuteAlgorithm(a, "R L'")
	_ = cube.ExecuteAlgorithm(b, "L' R")
	if a.StateString != b.StateString {
		t.Error("R and L' should commute")
	}
}

func TestParseAlgorithm(t *testing.T) {
	got, err := cube.ParseAlgorithm("  R U  R' U' F2 B2' ")
	if err != nil {
		t.Fatal(err)
	}
	want := cube.Algorithm{
		cube.MoveR, cube.MoveU, cube.MoveRPrime,
		cube.MoveUPrime, cube.MoveF2, cube.MoveB2,
	}
	if got.String() != want.String() {
		t.Errorf("got %v, want %v", got, want)
	}

	for _, bad := range []string{"X", "R3", "R''", "r", "U2U", "M"} {
		if _, err := cube.ParseAlgorithm(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestInvalidStringLeavesCubeUnchanged(t *testing.T) {
	c := solvedCube(t)
	if err := cube.ExecuteAlgorithm(c, "R U Q"); err == nil {
		t.Fatal("expected error")
	}
	if c.StateString != solved {
		t.Error("cube should be untouched after a parse error")
	}
}

func TestDoMoveErrors(t *testing.T) {
	if err := cube.New().DoMove(cube.MoveR); err == nil {
		t.Error("expected error on cube with no state")
	}
	if err := solvedCube(t).DoMove(cube.Move(200)); err == nil {
		t.Error("expected error on invalid move")
	}
}

func TestMoveStringRoundTrip(t *testing.T) {
	count := 0
	for m := cube.Move(0); m.Valid(); m++ {
		count++
		got, err := cube.ParseAlgorithm(m.String())
		if err != nil || len(got) != 1 || got[0] != m {
			t.Errorf("round trip failed for %v", m)
		}
		if m.Inverse().Inverse() != m {
			t.Errorf("double inverse failed for %v", m)
		}
	}
	if count != 18 {
		t.Errorf("expected 18 moves, got %d", count)
	}
}
