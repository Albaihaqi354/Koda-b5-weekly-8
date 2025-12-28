package process

import "fmt"

func ProcessNumber(numbers []int) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Terjadi Panic", r)
		}
	}()

	if numbers == nil {
		fmt.Println("No Data Provided")
	}

	if len(numbers) == 0 {
		panic("Empty list Provided")
	}

	for _, n := range numbers {
		fmt.Printf("Hasil Perkalian 2 x %d = %d\n", n, n*2)
	}
	return nil
}
