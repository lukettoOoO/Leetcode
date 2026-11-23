func hasOpening(stack *[]byte, closing byte) bool {
    if len(*stack) == 0 {
        return false
    }
    opening := (*stack)[len(*stack)-1]
    if closing - 2 == opening {
        *stack = (*stack)[:len(*stack)-1]
        return true
    } else if closing - 1 == opening {
        *stack = (*stack)[:len(*stack)-1]
        return true
    }
    return false
}

func isValid(s string) bool {
    stack := make([]byte, 0)

    for i := 0; i < len(s); i++ {
        if s[i] == '(' || s[i] == '[' || s[i] == '{' {
            stack = append(stack, s[i])
        } else if hasOpening(&stack, s[i]) {
            continue
        } else {
            return false
        }
    }

    if len(stack) != 0 {
        return false
    }

    return true
}
