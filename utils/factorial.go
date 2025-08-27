package utils

func factorial(n int) int {
	result := 1
	for i := 1; i < n; i++ {
		result = result * i
	}
	return result
}

func powerOfTwo(n int) int {
	result := 1
	for i := 1; i < n; i++ {
		result = result * 2
	}
	return result
}

func F(n int) int {
	fact := factorial(n)
	pow2 := powerOfTwo(n)

	result := fact / pow2

	if fact%pow2 != 0 {
		result = result + 1
	}
	
	return result
}
