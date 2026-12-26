package main

func move() {
	execInterop("move")
}

func turnLeft() {
	execInterop("turn_left")
}

func turnRight() {
	execInterop("turn_right")
}

func canMove() bool {
	return execInterop("can_move") == "true"
}
