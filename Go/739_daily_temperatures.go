func dailyTemperatures(temperatures []int) []int {
    var tempStack []int
    answer := make([]int, len(temperatures))

    for i := 0; i < len(temperatures); i++ {
        for len(tempStack) > 0 && temperatures[i] > temperatures[tempStack[len(tempStack) - 1]] { // if stack is not empty and the value at the index at the top of the stack is smaller than current temperature
            prevIdx := tempStack[len(tempStack) - 1] // get the previous index from the stack
            tempStack = tempStack[:len(tempStack) - 1] // pop from the stack
            answer[prevIdx] = i - prevIdx // find the difference of days
        }
        tempStack = append(tempStack, i) // push index onto stack
}

    return answer
}
