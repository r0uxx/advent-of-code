package main

func part1(robotProgram []rune) int {
	programInstruction := 0
	distanceTraveled := 0

	waypointsRunes := []rune("roygbv")
	robotPosition := 1
	for {
		if programInstruction >= len(robotProgram) {
			break
		}

		if robotPosition >= len(waypointsRunes) {
			robotPosition = 0
		}
		if waypointsRunes[robotPosition] == robotProgram[programInstruction] {
			programInstruction++
		}

		distanceTraveled++
		robotPosition++
	}

	return distanceTraveled
}
