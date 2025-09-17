package main

import "fmt"

func main() {
	someSortedSlice := []int{1,2,3,4,5,6,7,8}
	fmt.Printf("Наду id любого числа в слайсе: %v \n", someSortedSlice)
	
	var search int
	fmt.Print("Введите число: ")
	fmt.Scan(&search)
	
	result := binSearch(someSortedSlice, search)
	if result != -1 {
		fmt.Printf("Число найдено! Индекс: %d", result)
	} else {
		fmt.Println("Такого числа нет в слайсе!")
	}
}

func binSearch(numSlice []int, search int) (idx int) {
	start := 0
	end := len(numSlice) - 1

	for start <= end {
		middle := start + (end - start) / 2
		if numSlice[middle] == search { 
			return middle 
		} else if numSlice[middle] < search {
			start = middle + 1
		} else {
			end = middle - 1
		}
	}

	return -1
}
