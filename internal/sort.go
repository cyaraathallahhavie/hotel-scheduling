package internal

func SortIterative(intervals []Booking) {
	n := len(intervals)
	if n <= 1 {
		return
	}

	temp := make([]Booking, n)

	for width := 1; width < n; width *= 2 {
		for left := 0; left < n; left += 2 * width {
			mid := left + width
			if mid >= n {
				// Tidak ada pasangan subarray kanan; bagian kiri sudah terurut.
				break
			}
			right := left + 2*width
			if right > n {
				right = n
			}
			merge(intervals, temp, left, mid, right)
		}
	}
}

func SortRecursive(intervals []Booking) {
	n := len(intervals)
	if n <= 1 {
		return
	}

	temp := make([]Booking, n)
	mergeSortRecursive(intervals, temp, 0, n)
}

func mergeSortRecursive(arr, temp []Booking, left, right int) {
	if right-left <= 1 {
		return
	}

	mid := left + (right-left)/2
	mergeSortRecursive(arr, temp, left, mid)
	mergeSortRecursive(arr, temp, mid, right)
	merge(arr, temp, left, mid, right)
}

func merge(arr, temp []Booking, left, mid, right int) {
	i := left
	j := mid
	k := left

	for i < mid && j < right {
		if comesBeforeOrEqual(arr[i], arr[j]) {
			temp[k] = arr[i]
			i++
		} else {
			temp[k] = arr[j]
			j++
		}
		k++
	}

	for i < mid {
		temp[k] = arr[i]
		i++
		k++
	}

	for j < right {
		temp[k] = arr[j]
		j++
		k++
	}

	copy(arr[left:right], temp[left:right])
}

func comesBeforeOrEqual(a, b Booking) bool {
	if a.End != b.End {
		return a.End < b.End
	}
	if a.Start != b.Start {
		return a.Start < b.Start
	}
	return a.ID <= b.ID
}
