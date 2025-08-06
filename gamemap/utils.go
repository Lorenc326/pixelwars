package gamemap

func isAdjacent(x1, y1, x2, y2 int) bool {
	dx := abs(x1 - x2)
	dy := abs(y1 - y2)
	return dx <= 1 && dy <= 1 && (dx != 0 || dy != 0)
}

func isValid(x, y, max int) bool {
	return x >= 0 && x < max && y >= 0 && y < max
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
