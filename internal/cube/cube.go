package cube

import "errors"

type FaceletRep byte

const (
	U FaceletRep = 'U'
	R FaceletRep = 'R'
	F FaceletRep = 'F'
	D FaceletRep = 'D'
	L FaceletRep = 'L'
	B FaceletRep = 'B'
)

type Face = [9]FaceletRep

type Cube struct {
	StateString string
	FaceU       Face
	FaceR       Face
	FaceF       Face
	FaceD       Face
	FaceL       Face
	FaceB       Face
}

func New() *Cube {
	return &Cube{}
}

func (cube *Cube) SetState(s string) error {
	// Need more state validation later
	if len(s) != 54 {
		return errors.New("invalid state string")
	}

	cube.StateString = s
	cube.FaceU, _ = StringToFace(s[0:9])
	cube.FaceR, _ = StringToFace(s[9:18])
	cube.FaceF, _ = StringToFace(s[18:27])
	cube.FaceD, _ = StringToFace(s[27:36])
	cube.FaceL, _ = StringToFace(s[36:45])
	cube.FaceB, _ = StringToFace(s[45:54])

	return nil
}

func StringToFace(s string) (Face, error) {
	var f Face

	if len(s) != 9 {
		return f, errors.New("face length must be 9")
	}

	for i := range 9 {
		f[i] = FaceletRep(s[i])
	}

	return f, nil
}
