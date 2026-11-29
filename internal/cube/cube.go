package cube

type FaceletRep byte

const (
	U FaceletRep = 'U'
	L FaceletRep = 'L'
	D FaceletRep = 'D'
	R FaceletRep = 'R'
	B FaceletRep = 'B'
	F FaceletRep = 'F'
)

type Face = [9]FaceletRep

type Cube struct {
	StateString string
	FaceU       Face
	FaceL       Face
	FaceD       Face
	FaceR       Face
	FaceB       Face
	FaceF       Face
}

func New() *Cube {
	return &Cube{}
}
