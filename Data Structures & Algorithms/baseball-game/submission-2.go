//import "strconv"

func calPoints(operations []string) int {
	stack := []int{}
	for _, op := range operations {
		if op == "+" {
			num1, num2 := stack[len(stack)-1], stack[len(stack)-2]
			stack = append(stack, num1 + num2)
		} else if op == "D" {
			num := stack[len(stack)-1]
			stack = append(stack, num * 2)
		} else if op == "C" {
			stack = stack[:len(stack)-1]
		} else {
			num, _ := strconv.Atoi(op)
			stack = append(stack, num)
		}
	}
	sum := 0
	for _, num := range stack {
		sum += num
	}
	return sum
}
