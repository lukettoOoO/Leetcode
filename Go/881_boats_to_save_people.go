func numRescueBoats(people []int, limit int) int {
    slices.Sort(people)

    left := 0
    right := len(people) - 1
    boat := 0

    for left < right {
        if people[left] + people[right] <= limit {
            boat++
            left++
            right--
        } else { // minimum number of boats => we always take the heavier person
            boat++
            right--
        }
    }
    if left == right {
        boat++
    }

    return boat
}
