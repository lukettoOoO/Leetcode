func carFleet(target int, position []int, speed []int) int {
    m := make(map[int]int)
    for i := 0; i < len(position); i++ {
        m[position[i]] = speed[i]
    }

    keys := make([]int, 0, len(m))
    for k, _ := range m {
        keys = append(keys, k)
    }
    sort.Ints(keys)
    stack := make([]float64, 0, len(m))
    time := 0.0
    for i := len(keys) - 1; i >= 0; i-- {
        pos := keys[i]
        speed := m[pos]
        time = (float64(target) - float64(pos)) / float64(speed)
        if len(stack) == 0 || time > stack[len(stack) - 1] {
            stack = append(stack, time)
        } 
    }

    return len(stack)
}
