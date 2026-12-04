func asteroidCollision(asteroids []int) []int {
	stack := []int{}
	for _, a := range asteroids {
		exploded := false
		if a > 0 {
			stack = append(stack, a)
		} else {
			for len(stack) > 0 {
				current := stack[len(stack)-1]
				if current < 0 {
					break
				}
				if -a > current {
					stack = stack[:len(stack)-1]
				} else if -a == current {
					stack = stack[:len(stack)-1]
					exploded = true
					break
				} else {
					exploded = true
					break
				}
			}
			if !exploded {
				stack = append(stack, a)
			}
		}
	}
	return stack
}
