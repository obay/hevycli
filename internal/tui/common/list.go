package common

// ListRoom is how many columns or rows a list gets in a terminal that has size of
// them, with around of them used by other parts of the screen. A terminal with no
// size reports 0, and Bubble Tea does not cut its screen: there the list gets its
// initial size. With 0 columns or fewer a list draws no rows.
func ListRoom(size, around, initial int) int {
	if size <= 0 {
		return initial
	}
	return size - around
}
