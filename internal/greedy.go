package internal

func GreedyIterative(intervals []Booking) []Booking {
	if len(intervals) == 0 {
		return nil
	}

	result := make([]Booking, 0)
	result = append(result, intervals[0])
	lastEnd := intervals[0].End

	for i := 1; i < len(intervals); i++ {
		if intervals[i].Start >= lastEnd {
			result = append(result, intervals[i])
			lastEnd = intervals[i].End
		}
	}

	return result
}

func GreedyRecursive(intervals []Booking) []Booking {
	if len(intervals) == 0 {
		return nil
	}

	result := make([]Booking, 0)
	result = append(result, intervals[0])
	return greedyRecHelper(intervals, 1, intervals[0].End, result)
}

func greedyRecHelper(intervals []Booking, idx int, lastEnd int, result []Booking) []Booking {
	if idx >= len(intervals) {
		return result
	}

	if intervals[idx].Start >= lastEnd {
		result = append(result, intervals[idx])
		lastEnd = intervals[idx].End
	}

	return greedyRecHelper(intervals, idx+1, lastEnd, result)
}
