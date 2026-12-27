package maze

func Move() {
	execInterop("move")
}

func TurnLeft() {
	execInterop("turn_left")
}

func TurnRight() {
	execInterop("turn_right")
}

func CanMove() bool {
	return execInterop("can_move") == "true"
}
