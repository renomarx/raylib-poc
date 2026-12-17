package game

type InputType int

const (
	InputForward InputType = iota
	InputBackward
	InputLeft
	InputRight
	InputPunch
	InputJump

	InputQuit
	InputNone
)

type Input struct {
	Typ InputType
}
