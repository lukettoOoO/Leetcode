func largestRectangleArea(heights []int) int {
    stack := make([]int, 0, len(heights))
    area := 0
    maxArea := 0
    i := 0
    for i = 0; i < len(heights); i++ {
        if len(stack) == 0 {
            stack = append(stack, i)
        } else {
            if heights[i] > heights[stack[len(stack) - 1]] {
                stack = append(stack, i)
            } else {
                for len(stack) > 0  && heights[i] < heights[stack[len(stack) - 1]] {
                    popIdx := stack[len(stack) - 1]
                    stack = stack[:len(stack) - 1] // pop
                    // area is calculated here
                    if len(stack) == 0 {
                        area = heights[popIdx] * i
                    } else {
                        area = heights[popIdx] * (i - stack[len(stack) - 1] - 1)
                    }
                    if area > maxArea {
                        maxArea = area
                    }
                }
                stack = append(stack, i)
            }
        }
    }
    for len(stack) > 0 {
        popIdx := stack[len(stack) - 1]
        stack = stack[:len(stack) - 1] // pop
        // area is calculated here
        if len(stack) == 0 {
            area = heights[popIdx] * i
        } else {
            area = heights[popIdx] * (i - stack[len(stack) - 1] - 1)
        }
        if area > maxArea {
            maxArea = area
        }
    }

    return maxArea
}
