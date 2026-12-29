package main

func shouldCloseWindow(miniaturize func()) bool {
	miniaturize()
	return false
}
