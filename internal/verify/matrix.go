package verify

import "muskingum-rt/internal/routing"

var matrixHold = make([]routing.RouteResult, 2)

func storeMatrixResult(index int, result routing.RouteResult) bool {
	if index >= len(matrixHold) {
		return false
	}
	matrixHold[index] = result
	return true
}

func snapshotMatrix(n int) []routing.RouteResult {
	if n > len(matrixHold) {
		n = len(matrixHold)
	}
	out := make([]routing.RouteResult, n)
	copy(out, matrixHold[:n])
	return out
}
