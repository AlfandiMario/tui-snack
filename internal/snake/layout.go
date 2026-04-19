package snake

const (
	cellWidth  = 2
	cellHeight = 1
)

func renderedBoardInnerWidth(logicalWidth int) int {
	return logicalWidth * cellWidth
}

func renderedBoardInnerHeight(logicalHeight int) int {
	return logicalHeight * cellHeight
}

func renderedBoardOuterWidth(logicalWidth int) int {
	return renderedBoardInnerWidth(logicalWidth) + 2
}

func renderedBoardOuterHeight(logicalHeight int) int {
	return renderedBoardInnerHeight(logicalHeight) + 2
}
