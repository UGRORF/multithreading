package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(0)

	if len(result) != 0 {
		t.Errorf("Ожидался пустой слайс, а получен слайс длины %d", len(result))
	}

	result = generateRandomElements(-10)
	if len(result) != 0 {
		t.Errorf("Ожидался пустой слайс, а получен слайс длины %d", len(result))
	}

	size := 100
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Ожидался слайс длины %d, а получен слайс длины %d", size, len(result))
	}
}

func TestMaximum(t *testing.T) {
	dataTest := []int{}
	maxElement := maximum(dataTest)
	if maxElement != 0 {
		t.Errorf("Ожидалось 0, а получено %d", maxElement)
	}

	dataTest = []int{23}
	maxElement = maximum(dataTest)
	if maxElement != 23 {
		t.Errorf("Ожидалось 23, а получено %d", maxElement)
	}

	dataTest = []int{10, 10, 10, 10, 10}
	maxElement = maximum(dataTest)
	if maxElement != 10 {
		t.Errorf("Ожидалось 10, а получено %d", maxElement)
	}

	dataTest = []int{23, 1, 22, 44, 7}
	maxElement = maximum(dataTest)
	if maxElement != 44 {
		t.Errorf("Ожидалось 44, а получено %d", maxElement)
	}

	dataTest = []int{-23, -1, -22, -44, -7}
	maxElement = maximum(dataTest)
	if maxElement != -1 {
		t.Errorf("Ожидалось -1, а получено %d", maxElement)
	}

	dataTest = []int{-23, 1, -22, -44, 7}
	maxElement = maximum(dataTest)
	if maxElement != 7 {
		t.Errorf("Ожидалось 7, а получено %d", maxElement)
	}
}

func TestMaxChunks(t *testing.T) {
	dataTest := generateRandomElements(100)
	maxElementByMaximum := maximum(dataTest)
	maxElementByMaxChunks := maxChunks(dataTest)
	if maxElementByMaximum != maxElementByMaxChunks {
		t.Errorf("Ожидалось, что результат выполнения будет совпадать с однопоточной версией и равен %d", maxElementByMaximum)
	}
}
