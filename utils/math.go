package utils

// integer absolute value
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// non-negative modulo
// helps with 'wrapping' around a circular list
func Mod(a, n int) int {
	// -1, 100 should result in 99
	// 1, 100 should still result in 1
	return (a%n + n) % n
}

// greatest common divisor
func GCD(a, b int) int {
	if a >= b {
		if b == 0 {
			return a
		}
		return GCD(b, a%b)
	} else {
		if a == 0 {
			return b
		}
		return GCD(a, b%a)
	}
}

// least common multiple
func LCM(a, b int) int {
	return Abs(a*b) / GCD(a, b)
}
