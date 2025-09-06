package main

func numSubarraysWithSum(nums []int, goal int) (subNum int) {
	var curNum, curAdd int
	l := len(nums)
	i := 0
	// for i := 0; i < l; i++{
	for j := 0; j < l; j++ {
		curNum += nums[j]
		switch {
		case curNum == goal:
			//subNum++
			curAdd++
			// if j == l-1 {
			// 	for ; i < l && nums[i] == 0; i++ {
			// 		subNum += curAdd //mb slice of passed zeros, doubt in effectiveness
			// 	}
			// 	return
			// }
		case curNum > goal:
			for ; i < j; i++ {
				if j-curAdd < i {
					curAdd = j - i
				}
				subNum += curAdd //mb slice of passed zeros, doubt in effectiveness
				if nums[i] == 1 {
					break
				}
			}
			if j > i {
				j--
			} else {
				j = i
			}
			i++
			// leastNeededI = j
			curAdd = 0
			// subNum++
			curNum -= 2
			if curNum < 0 {
				curNum = 0
			}
		case j == l-1:
			return
		}
	}
	if curNum == goal {
		for ; i < l; i++ {
			if l-curAdd < i {
				curAdd = l - i
			}
			subNum += curAdd //mb slice of passed zeros, doubt in effectiveness
			if nums[i] == 1 {
				break
			}
		}
	}

	// }
	return
}
